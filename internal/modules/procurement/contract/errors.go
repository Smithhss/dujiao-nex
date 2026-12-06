package contract

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrNotFound           = errors.New("procurement order not found")
	ErrExists             = errors.New("procurement order already exists")
	ErrStatusInvalid      = errors.New("procurement order status invalid")
	ErrOrderNotFound      = errors.New("order not found")
	ErrConnectionNotFound = errors.New("site connection not found")

	// ErrUpstreamAuthFailed 上游鉴权失败（401/403）：调用方不得自动重试。
	ErrUpstreamAuthFailed = errors.New("upstream auth failed")

	// ErrUpstreamCredentialPaused 上游凭证被暂停：调用方不得自动重试。
	ErrUpstreamCredentialPaused = errors.New("upstream credential paused")
)

// maxUpstreamErrorMessageLength 限制进入日志/订单错误信息的消息长度。
const maxUpstreamErrorMessageLength = 200

// UpstreamError 是上游非 200 响应的结构化错误，由 infrastructure 层翻译后
// 传入 application 层，避免 application 直接依赖 internal/upstream。
type UpstreamError struct {
	Status           int
	Code             string
	Message          string
	RetryAfter       time.Duration
	Auth             bool
	CredentialPaused bool
}

func (e *UpstreamError) Error() string {
	message := truncateUpstreamMessage(e.Message)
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

func (e *UpstreamError) Unwrap() error {
	if e.Auth {
		return ErrUpstreamAuthFailed
	}
	if e.CredentialPaused {
		return ErrUpstreamCredentialPaused
	}
	return nil
}

func truncateUpstreamMessage(value string) string {
	trimmed := strings.TrimSpace(value)
	runes := []rune(trimmed)
	if len(runes) <= maxUpstreamErrorMessageLength {
		return trimmed
	}
	return string(runes[:maxUpstreamErrorMessageLength]) + "..."
}
