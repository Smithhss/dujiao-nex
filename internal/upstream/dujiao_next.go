package upstream

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"

	"github.com/dujiao-next/internal/logger"

	"github.com/google/uuid"
)

// ErrUpstreamAuthFailed 上游鉴权失败（401/403）。
// 上游协议要求：这类错误必须暂停自动调用并告警，禁止自动重试。
var ErrUpstreamAuthFailed = errors.New("upstream auth failed")

// IsUpstreamAuthError 判断错误是否属于上游鉴权失败（401/403）。
func IsUpstreamAuthError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrUpstreamAuthFailed) {
		return true
	}
	var ue *upstreamHTTPError
	if errors.As(err, &ue) {
		return ue.Status == http.StatusUnauthorized || ue.Status == http.StatusForbidden
	}
	return false
}

// upstreamHTTPError 上游返回非 200 时的结构化错误
// maxUpstreamErrorMessageLength 限制进入日志/订单错误信息的消息长度。
const maxUpstreamErrorMessageLength = 200

// upstreamHTTPError 保存上游非 200 响应的状态与结构化错误字段。
// 注意：**不保存原始响应体**，避免卡密等敏感内容经错误信息落库或进日志（上游文档 §8）。
type upstreamHTTPError struct {
	Status  int
	Code    string
	Message string
}

func (e *upstreamHTTPError) Error() string {
	message := sanitizeUpstreamMessage(e.Message)
	switch {
	case e.Code != "" && message != "":
		return fmt.Sprintf("upstream responded with status %d (%s): %s", e.Status, e.Code, message)
	case e.Code != "":
		return fmt.Sprintf("upstream responded with status %d (%s)", e.Status, e.Code)
	case message != "":
		return fmt.Sprintf("upstream responded with status %d: %s", e.Status, message)
	default:
		return fmt.Sprintf("upstream responded with status %d: unexpected response", e.Status)
	}
}

// sanitizeUpstreamMessage 去空白并按字符截断，避免超长或异常内容进入日志/订单错误信息。
func sanitizeUpstreamMessage(value string) string {
	trimmed := strings.TrimSpace(value)
	runes := []rune(trimmed)
	if len(runes) <= maxUpstreamErrorMessageLength {
		return trimmed
	}
	return string(runes[:maxUpstreamErrorMessageLength]) + "..."
}

// extractUpstreamErrorCode 从错误链中提取 upstreamHTTPError.Code
func extractUpstreamErrorCode(err error) string {
	var ue *upstreamHTTPError
	if errors.As(err, &ue) {
		return ue.Code
	}
	return ""
}

// 上游文档 §6.1 规定 page_size 最大 50；v1 兼容实现实际允许 100。
const (
	maxProductPageSize   = 50
	maxProductPageSizeV1 = 100
)

// maxUpstreamOrderQuantity 上游文档 §7 规定单次下单数量上限 100。
const maxUpstreamOrderQuantity = 100

// maxUpstreamImageBytes 限制单张上游图片落盘大小，避免异常响应写满磁盘。
const maxUpstreamImageBytes int64 = 10 << 20

// upstreamUserAgent 避免 Cloudflare 将 Go 默认 UA 识别为自动化请求并返回 1010。
const upstreamUserAgent = "dujiao-next-a-station/1.0"

// DujiaoNextAdapter Dujiao-Next 协议适配器
type DujiaoNextAdapter struct {
	baseURL    string
	apiKey     string
	apiSecret  string
	uploadsDir string
	client     *http.Client
	// useV1 使用 OpenAPI 1.0 旧签名：MD5(body) 且不带 nonce。
	useV1 bool
	// limiter 按凭证（baseURL+apiKey 指纹）在包级注册表共享——
	// 适配器每次调用都会新建，限速状态不能放在实例上。
	limiter *connectionLimiter
}

// NewDujiaoNextAdapter 创建 Dujiao-Next 适配器
func NewDujiaoNextAdapter(conn *siteconnectiondomain.Connection, uploadsDir string) *DujiaoNextAdapter {
	baseURL := strings.TrimRight(conn.BaseURL, "/")
	return &DujiaoNextAdapter{
		baseURL:    baseURL,
		apiKey:     conn.ApiKey,
		apiSecret:  conn.ApiSecret,
		uploadsDir: uploadsDir,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		useV1:   conn.Protocol == constants.ConnectionProtocolDujiaoNextV1,
		limiter: limiterFor(baseURL, conn.ApiKey),
	}
}

// Ping 连接测试
func (a *DujiaoNextAdapter) Ping(ctx context.Context) (*PingResult, error) {
	var result struct {
		OK bool `json:"ok"`
		PingResult
	}
	if err := a.doRequest(ctx, http.MethodPost, "/api/v1/upstream/ping", nil, &result); err != nil {
		return nil, err
	}
	if !result.OK {
		return nil, fmt.Errorf("ping failed")
	}
	return &result.PingResult, nil
}

// ListCategories 拉取上游分类列表
func (a *DujiaoNextAdapter) ListCategories(ctx context.Context) (*CategoryListResult, error) {
	var result struct {
		OK         bool               `json:"ok"`
		Categories []UpstreamCategory `json:"categories"`
	}
	if err := a.doRequest(ctx, http.MethodGet, "/api/v1/upstream/categories", nil, &result); err != nil {
		// 旧版上游不支持分类 API，返回空列表
		var ue *upstreamHTTPError
		if errors.As(err, &ue) && ue.Status == http.StatusNotFound {
			return &CategoryListResult{Supported: false, Categories: []UpstreamCategory{}}, nil
		}
		return nil, err
	}
	return &CategoryListResult{Supported: true, Categories: result.Categories}, nil
}

// ListProducts 拉取上游商品列表
func (a *DujiaoNextAdapter) ListProducts(ctx context.Context, opts ListProductsOpts) (*ProductListResult, error) {
	// 钳制到上游文档允许的范围：page ≥ 1、page_size ≤ 50（缺省 50）。
	page := opts.Page
	if page <= 0 {
		page = 1
	}
	pageSize := opts.PageSize
	pageSizeLimit := maxProductPageSize
	if a.useV1 {
		pageSizeLimit = maxProductPageSizeV1
	}
	if pageSize <= 0 || pageSize > pageSizeLimit {
		pageSize = pageSizeLimit
	}
	path := fmt.Sprintf("/api/v1/upstream/products?page=%d&page_size=%d", page, pageSize)
	if opts.UpdatedAfter != nil {
		path += "&updated_after=" + opts.UpdatedAfter.Format(time.RFC3339)
	}
	if opts.IncludeInactive {
		path += "&include_inactive=true"
	}
	var result ProductListResult
	if err := a.doRequest(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetProduct 获取单个商品详情
// 上游已删除（软删）→ 返回 ErrUpstreamProductDeleted
// 旧版上游对下架商品也返回 404 product_unavailable → 返回 ErrUpstreamProductUnavailable
// 新版上游下架商品改为 200 + is_active=false，调用方应根据 IsActive 字段判断
func (a *DujiaoNextAdapter) GetProduct(ctx context.Context, productID uint) (*UpstreamProduct, error) {
	path := fmt.Sprintf("/api/v1/upstream/products/%d", productID)
	var result struct {
		OK      bool            `json:"ok"`
		Product UpstreamProduct `json:"product"`
	}
	if err := a.doRequest(ctx, http.MethodGet, path, nil, &result); err != nil {
		// 解析上游返回的 error_code 归一化为哨兵错误
		switch extractUpstreamErrorCode(err) {
		case "product_deleted", "product_not_found":
			return nil, ErrUpstreamProductDeleted
		case "product_unavailable":
			return nil, ErrUpstreamProductUnavailable
		}
		return nil, err
	}
	return &result.Product, nil
}

// CreateOrder 发起采购单
func (a *DujiaoNextAdapter) CreateOrder(ctx context.Context, req CreateUpstreamOrderReq) (*CreateUpstreamOrderResp, error) {
	// 上游文档 §7：quantity 为正整数且 ≤100，本地先拦截。
	if req.Quantity < 1 || req.Quantity > maxUpstreamOrderQuantity {
		return nil, fmt.Errorf("quantity %d out of upstream limit (1..%d)", req.Quantity, maxUpstreamOrderQuantity)
	}
	// 上游文档 §7：余额下单只支持 wallet，显式传值便于上游按钱包扣款。
	if strings.TrimSpace(req.PaymentMode) == "" {
		req.PaymentMode = "wallet"
	}
	var result CreateUpstreamOrderResp
	if err := a.doRequest(ctx, http.MethodPost, "/api/v1/upstream/orders", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetOrder 查询上游订单状态
func (a *DujiaoNextAdapter) GetOrder(ctx context.Context, orderID uint) (*UpstreamOrderDetail, error) {
	path := fmt.Sprintf("/api/v1/upstream/orders/%d", orderID)
	var result UpstreamOrderDetail
	if err := a.doRequest(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CancelOrder 取消采购单
func (a *DujiaoNextAdapter) CancelOrder(ctx context.Context, orderID uint) error {
	path := fmt.Sprintf("/api/v1/upstream/orders/%d/cancel", orderID)
	var result struct {
		OK bool `json:"ok"`
	}
	if err := a.doRequest(ctx, http.MethodPost, path, nil, &result); err != nil {
		return err
	}
	if !result.OK {
		return fmt.Errorf("cancel order failed")
	}
	return nil
}

// resolveImageURL 只允许服务器代下上游自身域名下的图片，防止上游内容把下载器
// 变成访问内网、云元数据或其他本地服务的 SSRF 跳板。外部图片会由导入层保留原 URL。
func resolveImageURL(baseURL string, raw string) (string, error) {
	base, err := url.Parse(baseURL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return "", fmt.Errorf("invalid upstream base URL")
	}
	fullURL := raw
	if strings.HasPrefix(raw, "/") {
		fullURL = strings.TrimRight(baseURL, "/") + raw
	}

	parsed, err := url.Parse(fullURL)
	if err != nil {
		return "", fmt.Errorf("invalid image URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("image URL scheme is not allowed")
	}
	if parsed.User != nil {
		return "", fmt.Errorf("image URL credentials are not allowed")
	}
	if !sameUpstreamHost(parsed, base) {
		return "", fmt.Errorf("image URL host is not allowed")
	}
	return parsed.String(), nil
}

func sameUpstreamHost(candidate, base *url.URL) bool {
	if !strings.EqualFold(candidate.Hostname(), base.Hostname()) {
		return false
	}
	return effectivePort(candidate) == effectivePort(base)
}

func effectivePort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	if u.Scheme == "https" {
		return "443"
	}
	return "80"
}

func safeImageExtension(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	path := rawURL
	if err == nil {
		path = parsed.Path
	}
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".avif", ".bmp":
		return ext
	default:
		return ".jpg"
	}
}

// DownloadImage 下载图片到本地
func (a *DujiaoNextAdapter) DownloadImage(ctx context.Context, imageURL string) (string, error) {
	fullURL, err := resolveImageURL(a.baseURL, imageURL)
	if err != nil {
		return "", fmt.Errorf("download image: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return "", fmt.Errorf("create download request: %w", err)
	}
	req.Header.Set("User-Agent", upstreamUserAgent)

	// 下载沿用连接超时，但单独限制重定向目标：默认 client 会跟随
	// 任意 3xx，攻击者可用上游域名跳转到内网或元数据地址。
	imageClient := *a.client
	imageClient.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return fmt.Errorf("download image: too many redirects")
		}
		if _, err := resolveImageURL(a.baseURL, next.URL.String()); err != nil {
			return fmt.Errorf("download image: redirect blocked: %w", err)
		}
		return nil
	}
	resp, err := imageClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("download image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download image: status %d", resp.StatusCode)
	}
	if resp.ContentLength > maxUpstreamImageBytes {
		return "", fmt.Errorf("download image: response too large")
	}
	contentType := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Type")))
	if contentType != "" && !strings.HasPrefix(contentType, "image/") && contentType != "application/octet-stream" {
		return "", fmt.Errorf("download image: response is not an image")
	}

	// 确定文件扩展名
	ext := safeImageExtension(fullURL)

	filename := uuid.New().String() + ext
	dir := filepath.Join(a.uploadsDir, "upstream")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("create uploads dir: %w", err)
	}

	filePath := filepath.Join(dir, filename)
	f, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}

	written, copyErr := io.Copy(f, io.LimitReader(resp.Body, maxUpstreamImageBytes+1))
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(filePath)
		return "", fmt.Errorf("write file: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(filePath)
		return "", fmt.Errorf("close file: %w", closeErr)
	}
	if written > maxUpstreamImageBytes {
		_ = os.Remove(filePath)
		return "", fmt.Errorf("download image: response too large")
	}

	if err := ctx.Err(); err != nil {
		_ = os.Remove(filePath)
		return "", fmt.Errorf("download image: %w", err)
	}
	if written == 0 {
		_ = os.Remove(filePath)
		return "", fmt.Errorf("download image: empty response")
	}

	// 返回相对路径
	return "/uploads/upstream/" + filename, nil
}

// doRequest 发送签名请求
func (a *DujiaoNextAdapter) doRequest(ctx context.Context, method, path string, body interface{}, result interface{}) error {
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
	}

	// 签名用的 path 不含 query string
	signPath := path
	if idx := strings.Index(path, "?"); idx > 0 {
		signPath = path[:idx]
	}

	// 本地限速（上游文档 §11）：等待受 ctx 约束，超时返回可重试的 ErrUpstreamThrottled。
	if a.limiter != nil {
		releaseLimiter, _, limitErr := a.limiter.acquire(ctx, classifyUpstreamRequest(method, signPath))
		if limitErr != nil {
			return limitErr
		}
		defer releaseLimiter()
	}

	timestamp := time.Now().Unix()
	nonce := uuid.NewString()
	signature := ""
	if a.useV1 {
		signature = Sign(a.apiSecret, strings.ToUpper(method), signPath, timestamp, bodyBytes)
	} else {
		signature = SignV2(a.apiSecret, method, signPath, timestamp, nonce, bodyBytes)
	}

	url := a.baseURL + path
	var bodyReader io.Reader
	if bodyBytes != nil {
		bodyReader = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set(HeaderApiKey, a.apiKey)
	req.Header.Set(HeaderTimestamp, fmt.Sprintf("%d", timestamp))
	if !a.useV1 {
		req.Header.Set(HeaderNonce, nonce)
	}
	req.Header.Set(HeaderSignature, signature)
	req.Header.Set("User-Agent", upstreamUserAgent)
	if bodyBytes != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := a.client.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		// 尝试解析结构化错误响应
		var errPayload struct {
			ErrorCode    string `json:"error_code"`
			ErrorMessage string `json:"error_message"`
		}
		_ = json.Unmarshal(respBody, &errPayload)

		upstreamErr := &upstreamHTTPError{
			Status:  resp.StatusCode,
			Code:    errPayload.ErrorCode,
			Message: errPayload.ErrorMessage,
		}

		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			// 鉴权失败：只记录定位字段，不打印响应体（避免敏感内容进日志），
			// 并让上层据此判定"不可重试"。
			logger.Errorw("upstream_auth_failed",
				"method", method,
				"path", path,
				"status", resp.StatusCode,
				"code", errPayload.ErrorCode,
			)
			return fmt.Errorf("%w: %v", ErrUpstreamAuthFailed, upstreamErr)
		}

		// 不记录原始响应体：可能含敏感内容（上游文档 §8）；只保留可定位的 status/code/message。
		logger.Warnw("upstream_request_error",
			"method", method, "path", path,
			"status", resp.StatusCode,
			"code", errPayload.ErrorCode,
			"message", sanitizeUpstreamMessage(errPayload.ErrorMessage))
		return upstreamErr
	}

	if result != nil {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("unmarshal response: %w", err)
		}
	}

	return nil
}
