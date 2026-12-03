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
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"

	"github.com/dujiao-next/internal/logger"

	"github.com/google/uuid"
)

// ErrUpstreamAuthFailed 上游鉴权失败（401/403）。
// 上游协议要求：这类错误必须暂停自动调用并告警，禁止自动重试。
var ErrUpstreamAuthFailed = errors.New("upstream auth failed")

const (
	// maxRequestAttempts 单次上游请求的最大尝试次数（含首次）。
	maxRequestAttempts = 3
	// retryWaitMax 单次重试的最长等待，防止上游返回异常大的 Retry-After 卡住调用方。
	retryWaitMax = 30 * time.Second
)

var requestLimitingDisabled atomic.Bool

// SetRequestPacing 关闭或恢复客户端限速，返回还原函数。
// 仅用于测试：批量巡检/导入用例会发出数百次请求，不能按生产配额逐次等待。
func SetRequestPacing(burst int, interval time.Duration) (restore func()) {
	previous := requestLimitingDisabled.Load()
	requestLimitingDisabled.Store(burst <= 0 || interval <= 0)
	return func() {
		requestLimitingDisabled.Store(previous)
	}
}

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
		// 鉴权失败必须保留为错误，交由采购层暂停来源并告警，不能降级成普通业务失败。
		if IsUpstreamAuthError(err) {
			return nil, err
		}
		// 上游明确拒绝（非 200 且带错误码，如 insufficient_balance）按业务失败返回，
		// 由调用方按错误码决定是否切换来源或重试；网络/超时等无错误码的错误仍按错误返回。
		var ue *upstreamHTTPError
		if errors.As(err, &ue) && ue.Code != "" {
			return &CreateUpstreamOrderResp{OK: false, ErrorCode: ue.Code, ErrorMessage: ue.Message}, nil
		}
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
		var ue *upstreamHTTPError
		if errors.As(err, &ue) && ue.Code == "cancel_not_allowed" {
			return fmt.Errorf("%w: %s", ErrUpstreamCancelNotAllowed, ue.Message)
		}
		return err
	}
	if !result.OK {
		return fmt.Errorf("cancel order failed")
	}
	return nil
}

// maxUpstreamImageBytes 单张上游图片的下载上限，防止异常响应写满磁盘。
const maxUpstreamImageBytes = 10 << 20

var allowedUpstreamImageExts = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}

// DownloadImage 下载图片到本地。
// 只下载与上游站点同主机的图片（含重定向），防止上游返回内网/元数据地址把内部响应落到公开的 /uploads；
// 其它主机的图片由调用方保留原始 URL。
func (a *DujiaoNextAdapter) DownloadImage(ctx context.Context, imageURL string) (string, error) {
	// 相对路径转绝对 URL
	fullURL := imageURL
	if strings.HasPrefix(imageURL, "/") {
		fullURL = a.baseURL + imageURL
	}
	base, err := url.Parse(a.baseURL)
	if err != nil {
		return "", fmt.Errorf("parse base url: %w", err)
	}
	target, err := url.Parse(fullURL)
	if err != nil || !strings.EqualFold(target.Host, base.Host) {
		return "", fmt.Errorf("download image: host not allowed: %s", fullURL)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return "", fmt.Errorf("create download request: %w", err)
	}
	req.Header.Set("User-Agent", upstreamUserAgent)

	client := *a.client
	client.CheckRedirect = func(next *http.Request, _ []*http.Request) error {
		if !strings.EqualFold(next.URL.Host, base.Host) {
			return fmt.Errorf("download image: redirect host not allowed: %s", next.URL.Host)
		}
		return nil
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("download image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download image: status %d", resp.StatusCode)
	}

	ext := strings.ToLower(path.Ext(target.Path))
	if !allowedUpstreamImageExts[ext] {
		ext = ".jpg"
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
	written, err := io.Copy(f, io.LimitReader(resp.Body, maxUpstreamImageBytes+1))
	closeErr := f.Close()
	if err == nil && written > maxUpstreamImageBytes {
		err = fmt.Errorf("image exceeds %d bytes", maxUpstreamImageBytes)
	}
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(filePath)
		return "", fmt.Errorf("write file: %w", err)
	}

	// 返回相对路径
	return "/uploads/upstream/" + filename, nil
}

// doRequest 发送签名请求。被限流（429）时按 Retry-After 或退避等待后重试，
// 并对同一远端的所有请求做客户端节流，避免批量导入把上游打满后只导入一部分。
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

	requestClass := classifyUpstreamRequest(method, signPath)
	for attempt := 1; ; attempt++ {
		releaseLimiter := func() {}
		if a.limiter != nil && !requestLimitingDisabled.Load() {
			var limitErr error
			releaseLimiter, _, limitErr = a.limiter.acquire(ctx, requestClass)
			if limitErr != nil {
				return limitErr
			}
		}

		// 每次实际请求都生成新的 timestamp/nonce；重试不能复用已发送的签名。
		timestamp := time.Now().Unix()
		nonce := uuid.NewString()
		signature := SignV2(a.apiSecret, method, signPath, timestamp, nonce, bodyBytes)

		var bodyReader io.Reader
		if bodyBytes != nil {
			bodyReader = bytes.NewReader(bodyBytes)
		}
		req, err := http.NewRequestWithContext(ctx, method, a.baseURL+path, bodyReader)
		if err != nil {
			releaseLimiter()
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
			releaseLimiter()
			return fmt.Errorf("send request: %w", err)
		}
		respBody, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		releaseLimiter()
		if readErr != nil {
			return fmt.Errorf("read response: %w", readErr)
		}

		if resp.StatusCode == http.StatusOK {
			if result != nil {
				if err := json.Unmarshal(respBody, result); err != nil {
					return fmt.Errorf("unmarshal response: %w", err)
				}
			}
			return nil
		}

		upstreamErr := newUpstreamHTTPError(resp.StatusCode, respBody)
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			// 鉴权失败：只记录定位字段，不打印响应体（避免敏感内容进日志），
			// 并让上层据此判定"不可重试"。
			logger.Errorw("upstream_auth_failed",
				"method", method,
				"path", path,
				"status", resp.StatusCode,
				"code", upstreamErr.Code,
			)
			return fmt.Errorf("%w: %v", ErrUpstreamAuthFailed, upstreamErr)
		}

		// 不记录原始响应体：可能含敏感内容（上游文档 §8）；只保留可定位的 status/code/message。
		logger.Warnw("upstream_request_error",
			"method", method, "path", path,
			"status", resp.StatusCode, "attempt", attempt,
			"code", upstreamErr.Code,
			"message", sanitizeUpstreamMessage(upstreamErr.Message))

		if attempt < maxRequestAttempts && shouldRetryUpstream(resp.StatusCode, method) {
			wait := upstreamRetryWait(resp, attempt)
			// 剩余期限不够等待时，这次重试注定等不到，直接返回上游错误。
			if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) <= wait {
				return upstreamErr
			}
			if waitErr := sleepCtx(ctx, wait); waitErr != nil {
				return upstreamErr
			}
			continue
		}

		return upstreamErr
	}
}

func newUpstreamHTTPError(status int, respBody []byte) *upstreamHTTPError {
	var errPayload struct {
		ErrorCode    string `json:"error_code"`
		ErrorMessage string `json:"error_message"`
	}
	_ = json.Unmarshal(respBody, &errPayload)
	return &upstreamHTTPError{
		Status:  status,
		Code:    errPayload.ErrorCode,
		Message: errPayload.ErrorMessage,
	}
}

// shouldRetryUpstream 429 表示请求被限流拒绝、上游没有处理，任何方法重试都安全；
// 网关类 5xx 只对幂等请求重试，避免重复创建采购单。
func shouldRetryUpstream(status int, method string) bool {
	if status == http.StatusTooManyRequests {
		return true
	}
	if method == http.MethodGet || method == http.MethodHead {
		switch status {
		case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true
		}
	}
	return false
}

func upstreamRetryWait(resp *http.Response, attempt int) time.Duration {
	wait := time.Duration(attempt) * time.Second
	if header := strings.TrimSpace(resp.Header.Get("Retry-After")); header != "" {
		if seconds, err := strconv.Atoi(header); err == nil && seconds >= 0 {
			wait = time.Duration(seconds) * time.Second
		}
	}
	if wait > retryWaitMax {
		wait = retryWaitMax
	}
	return wait
}

func sleepCtx(ctx context.Context, wait time.Duration) error {
	if wait <= 0 {
		return nil
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
