package upstream

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"

	"github.com/dujiao-next/internal/logger"

	"github.com/google/uuid"
)

// ErrUpstreamAuthFailed 上游鉴权失败（401/403）。
// 上游协议要求：这类错误必须暂停自动调用并告警，禁止自动重试。
var ErrUpstreamAuthFailed = errors.New("upstream auth failed")

// IsUpstreamAuthError 判断错误是否属于上游鉴权失败。
// 401 全部属于鉴权失败；403 只有 authentication_failed（或无 error_code 的旧版响应）
// 属于鉴权失败，wallet_order_not_enabled / member_level_required / credential_paused
// 等业务错误不能触发停用整个连接。
func IsUpstreamAuthError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrUpstreamAuthFailed) {
		return true
	}
	var ue *UpstreamHTTPError
	if errors.As(err, &ue) {
		return isUpstreamAuthStatus(ue.Status, ue.Code)
	}
	return false
}

func isUpstreamAuthStatus(status int, code string) bool {
	if status == http.StatusUnauthorized {
		return true
	}
	if status != http.StatusForbidden {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "", "authentication_failed":
		return true
	default:
		return false
	}
}

// UpstreamHTTPError 上游返回非 200 时的结构化错误
// maxUpstreamErrorMessageLength 限制进入日志/订单错误信息的消息长度。
const maxUpstreamErrorMessageLength = 200

// UpstreamHTTPError 保存上游非 200 响应的状态与结构化错误字段。
// 注意：**不保存原始响应体**，避免卡密等敏感内容经错误信息落库或进日志（上游文档 §8）。
type UpstreamHTTPError struct {
	Status     int
	Code       string
	Message    string
	RetryAfter time.Duration
}

func (e *UpstreamHTTPError) Error() string {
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

func (e *UpstreamHTTPError) Unwrap() error {
	if isUpstreamAuthStatus(e.Status, e.Code) {
		return ErrUpstreamAuthFailed
	}
	return nil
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

// extractUpstreamErrorCode 从错误链中提取 UpstreamHTTPError.Code
func extractUpstreamErrorCode(err error) string {
	var ue *UpstreamHTTPError
	if errors.As(err, &ue) {
		return ue.Code
	}
	return ""
}

// maxProductPageSize 上游文档 §6.1 规定 page_size 最大 50，超出会被上游拒绝。
const maxProductPageSize = 50

// maxUpstreamOrderQuantity 上游文档 §7 规定单次下单数量上限 100。
const maxUpstreamOrderQuantity = 100

// upstreamUserAgent 避免 Cloudflare 将 Go 默认 UA 识别为自动化请求并返回 1010。
const upstreamUserAgent = "dujiao-next-a-station/1.0"

// DujiaoNextAdapter Dujiao-Next 协议适配器
type DujiaoNextAdapter struct {
	baseURL    string
	apiKey     string
	apiSecret  string
	uploadsDir string
	client     *http.Client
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
		var ue *UpstreamHTTPError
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
	if pageSize <= 0 || pageSize > maxProductPageSize {
		pageSize = maxProductPageSize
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

// DownloadImage 下载图片到本地
func (a *DujiaoNextAdapter) DownloadImage(ctx context.Context, imageURL string) (string, error) {
	// 相对路径转绝对 URL
	fullURL := imageURL
	if strings.HasPrefix(imageURL, "/") {
		fullURL = a.baseURL + imageURL
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return "", fmt.Errorf("create download request: %w", err)
	}
	req.Header.Set("User-Agent", upstreamUserAgent)

	resp, err := a.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("download image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download image: status %d", resp.StatusCode)
	}

	// 确定文件扩展名
	ext := filepath.Ext(imageURL)
	if ext == "" || len(ext) > 6 {
		ext = ".jpg"
	}
	// 去除 query string
	if idx := strings.Index(ext, "?"); idx > 0 {
		ext = ext[:idx]
	}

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
	defer f.Close()

	if _, err := io.Copy(f, resp.Body); err != nil {
		return "", fmt.Errorf("write file: %w", err)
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
	signature := SignV2(a.apiSecret, method, signPath, timestamp, nonce, bodyBytes)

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
	req.Header.Set(HeaderNonce, nonce)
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

		upstreamErr := &UpstreamHTTPError{
			Status:  resp.StatusCode,
			Code:    errPayload.ErrorCode,
			Message: errPayload.ErrorMessage,
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
			upstreamErr.RetryAfter = parseRetryAfter(resp.Header.Get("Retry-After"))
		}

		if isUpstreamAuthStatus(resp.StatusCode, errPayload.ErrorCode) {
			// 鉴权失败：只记录定位字段，不打印响应体（避免敏感内容进日志），
			// 并让上层据此判定"不可重试"。
			logger.Errorw("upstream_auth_failed",
				"method", method,
				"path", path,
				"status", resp.StatusCode,
				"code", errPayload.ErrorCode,
			)
			return upstreamErr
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

// parseRetryAfter 解析 Retry-After 的秒数或 HTTP 日期格式。
func parseRetryAfter(value string) time.Duration {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(value); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second
	}
	if at, err := http.ParseTime(value); err == nil {
		if delay := time.Until(at); delay > 0 {
			return delay
		}
	}
	return 0
}
