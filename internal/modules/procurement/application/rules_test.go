package application

import (
	"github.com/dujiao-next/internal/constants"
	"testing"
	"time"

	"github.com/dujiao-next/internal/shared/jsonmap"
)

// ── Unit tests for pure functions ──

func TestParseRetryIntervals(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []time.Duration
	}{
		{
			name:     "empty string returns defaults",
			input:    "",
			expected: []time.Duration{30 * time.Second, 60 * time.Second, 300 * time.Second},
		},
		{
			name:     "valid array",
			input:    "[10,20,30]",
			expected: []time.Duration{10 * time.Second, 20 * time.Second, 30 * time.Second},
		},
		{
			name:     "with spaces",
			input:    "[ 10 , 20 , 30 ]",
			expected: []time.Duration{10 * time.Second, 20 * time.Second, 30 * time.Second},
		},
		{
			name:     "invalid entries skipped",
			input:    "[10,abc,30]",
			expected: []time.Duration{10 * time.Second, 30 * time.Second},
		},
		{
			name:     "all invalid returns defaults",
			input:    "[abc,def]",
			expected: []time.Duration{30 * time.Second, 60 * time.Second, 300 * time.Second},
		},
		{
			name:     "negative values skipped",
			input:    "[10,-5,30]",
			expected: []time.Duration{10 * time.Second, 30 * time.Second},
		},
		{
			name:     "zero values skipped",
			input:    "[0,10]",
			expected: []time.Duration{10 * time.Second},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseRetryIntervals(tt.input)
			if len(result) != len(tt.expected) {
				t.Fatalf("expected %d intervals, got %d: %v", len(tt.expected), len(result), result)
			}
			for i, d := range result {
				if d != tt.expected[i] {
					t.Errorf("interval[%d]: expected %v, got %v", i, tt.expected[i], d)
				}
			}
		})
	}
}

func TestBuildUpstreamRefundRecords_SortsByCreatedAtAscAndRenumbersID(t *testing.T) {
	records := []jsonmap.JSON{
		{
			"id":         99,
			"type":       "wallet",
			"amount":     "20.00",
			"created_at": "2026-04-12T10:00:00Z",
		},
		{
			"id":         100,
			"type":       "wallet",
			"amount":     "10.00",
			"created_at": "2026-04-12T09:00:00Z",
		},
	}

	got := buildUpstreamRefundRecords(records)
	if len(got) != 2 {
		t.Fatalf("expected 2 records, got %d", len(got))
	}
	if amount, _ := got[0]["amount"].(string); amount != "10.00" {
		t.Fatalf("expected first amount 10.00, got %#v", got[0]["amount"])
	}
	if amount, _ := got[1]["amount"].(string); amount != "20.00" {
		t.Fatalf("expected second amount 20.00, got %#v", got[1]["amount"])
	}
	if id, ok := got[0]["id"].(int); !ok || id != 1 {
		t.Fatalf("expected first id 1, got %#v", got[0]["id"])
	}
	if id, ok := got[1]["id"].(int); !ok || id != 2 {
		t.Fatalf("expected second id 2, got %#v", got[1]["id"])
	}
}

func TestIsRetryableErrorCode(t *testing.T) {
	nonRetryable := []string{
		"insufficient_balance",
		"payment_failed",
		"product_unavailable",
		"sku_unavailable",
		"invalid_request",
		"unauthorized",
		"forbidden",
		"duplicate_order",
		"out_of_stock",
		"product_out_of_stock",
	}
	for _, code := range nonRetryable {
		if isRetryableErrorCode(code) {
			t.Errorf("expected %q to be non-retryable", code)
		}
	}

	retryable := []string{
		"server_error",
		"timeout",
		"network_error",
		"unknown_error",
		"",
	}
	for _, code := range retryable {
		if !isRetryableErrorCode(code) {
			t.Errorf("expected %q to be retryable", code)
		}
	}

	// 测试带空格的情况
	if isRetryableErrorCode("  unauthorized  ") {
		t.Error("expected trimmed 'unauthorized' to be non-retryable")
	}
}

func TestIsUpstreamTransitionAllowed(t *testing.T) {
	for _, tc := range []struct {
		current, upstream string
		want              bool
	}{
		{constants.ProcurementStatusAccepted, "delivered", true},
		{constants.ProcurementStatusPartiallyRefunded, "delivered", true},
		{constants.ProcurementStatusFulfilled, "delivered", false},
		{constants.ProcurementStatusRefunded, "delivered", false},
		{constants.ProcurementStatusCanceled, "delivered", false},
		{constants.ProcurementStatusFulfilled, "canceled", false},
		{constants.ProcurementStatusAccepted, "canceled", true},
		{constants.ProcurementStatusAccepted, "partially_refunded", true},
		{constants.ProcurementStatusFulfilled, "refunded", true},
	} {
		if got := isUpstreamTransitionAllowed(tc.current, tc.upstream); got != tc.want {
			t.Errorf("(%s -> %s) = %v, want %v", tc.current, tc.upstream, got, tc.want)
		}
	}
}

// TestIsRetryableErrorCodeAuthFailures 验证鉴权/时间/重放类错误一律不自动重试，
// 只有限流与服务端临时故障才允许退避重试。
func TestIsRetryableErrorCodeAuthFailures(t *testing.T) {
	nonRetryable := []string{
		"missing_auth_headers", "missing_nonce", "invalid_timestamp", "timestamp_expired",
		"invalid_nonce", "invalid_signature", "invalid_api_key", "user_disabled",
		"authentication_failed",
		"replay_detected", "idempotency_conflict",
		"insufficient_balance", "insufficient_stock", "callback_not_supported",
		"bad_request", "order_not_found",
		"invalid_request", "payment_mode_not_supported", "product_not_supported",
		"product_not_found", "wallet_order_not_enabled", "member_level_required", "api_paused",
	}
	for _, code := range nonRetryable {
		if isRetryableErrorCode(code) {
			t.Fatalf("%s 不应自动重试", code)
		}
	}

	retryable := []string{"rate_limited", "service_unavailable", "internal_error"}
	for _, code := range retryable {
		if !isRetryableErrorCode(code) {
			t.Fatalf("%s 应允许按指数退避重试", code)
		}
	}
}

func TestSelectFulfillmentCandidatePrefersPriorityAndStock(t *testing.T) {
	candidates := []fulfillmentCandidate{
		{ConnectionID: 1, Priority: 10, UpstreamStock: 0},
		{ConnectionID: 2, Priority: 20, UpstreamStock: 5},
	}
	got, found := selectFulfillmentCandidate(candidates, 1)
	if !found || got.ConnectionID != 2 {
		t.Fatalf("expected backup with stock, got %+v found=%v", got, found)
	}

	candidates = []fulfillmentCandidate{
		{ConnectionID: 1, Priority: 10, UpstreamStock: 5},
		{ConnectionID: 2, Priority: 20, UpstreamStock: 5},
	}
	got, found = selectFulfillmentCandidate(candidates, 1)
	if !found || got.ConnectionID != 1 {
		t.Fatalf("expected primary when both have stock, got %+v found=%v", got, found)
	}
}

func TestIsFailoverErrorCodeExcludesAmbiguousFailures(t *testing.T) {
	for _, code := range []string{
		"insufficient_balance",
		"authentication_failed",
		"product_unavailable",
		"out_of_stock",
		"product_out_of_stock",
	} {
		if !isFailoverErrorCode(code) {
			t.Fatalf("expected %s to allow failover", code)
		}
	}
	for _, code := range []string{"timeout", "rate_limited", "service_unavailable", "internal_error"} {
		if isFailoverErrorCode(code) {
			t.Fatalf("expected %s to remain on the current source", code)
		}
	}
}
