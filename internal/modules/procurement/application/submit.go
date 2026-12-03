package application

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/logger"
	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
)

// maxUpstreamOrderQuantity 上游文档 §7：单次下单数量上限 100。
const maxUpstreamOrderQuantity = 100

// SubmitToUpstream Worker 调用：向上游站点提交采购单
func (s *Service) SubmitToUpstream(procurementOrderID uint) error {
	procOrder, err := s.procRepo.GetByID(procurementOrderID)
	if err != nil {
		return fmt.Errorf("load procurement order: %w", err)
	}
	if procOrder == nil {
		return procurementcontract.ErrNotFound
	}

	// 校验状态
	if procOrder.Status != "pending" && procOrder.Status != "failed" {
		return procurementcontract.ErrStatusInvalid
	}

	// 加载本地订单获取 SKU 信息
	localOrder, err := s.orderRepo.GetByID(procOrder.LocalOrderID)
	if err != nil {
		s.markProcurementError(procOrder, fmt.Sprintf("load local order failed: %v", err))
		return fmt.Errorf("load local order: %w", err)
	}
	if localOrder == nil {
		s.rejectProcurement(procOrder, fmt.Sprintf("local order %d not found", procOrder.LocalOrderID))
		return nil // 永久性错误，不重试
	}
	// 本地订单已退款/取消等不再需要采购（如巡检补投的历史积压单），不能再去上游扣款
	if localOrder.Status != constants.OrderStatusPaid && localOrder.Status != constants.OrderStatusFulfilling {
		s.rejectProcurement(procOrder, fmt.Sprintf("local order %d status %s no longer needs procurement", localOrder.ID, localOrder.Status))
		return nil // 永久性错误，不重试
	}
	if len(localOrder.Items) == 0 {
		s.rejectProcurement(procOrder, fmt.Sprintf("local order %d has no items", localOrder.ID))
		return nil // 永久性错误，不重试
	}
	item := localOrder.Items[0]

	// 上游文档 §7：quantity 为正整数且 ≤100，超限属永久性错误，直接拒绝且不重试。
	if item.Quantity < 1 || item.Quantity > maxUpstreamOrderQuantity {
		s.rejectProcurement(procOrder,
			fmt.Sprintf("quantity %d out of upstream limit (1..%d)", item.Quantity, maxUpstreamOrderQuantity))
		return nil
	}

	candidates, err := s.loadFulfillmentCandidates(item.ProductID, item.SKUID)
	if err != nil {
		s.markProcurementError(procOrder, fmt.Sprintf("lookup fulfillment candidates failed: %v", err))
		return fmt.Errorf("lookup fulfillment candidates: %w", err)
	}
	if len(candidates) == 0 {
		s.rejectProcurement(procOrder, fmt.Sprintf("no active sku mapping for local sku %d", item.SKUID))
		return nil
	}

	startIndex := 0
	for i := range candidates {
		if candidates[i].ConnectionID == procOrder.ConnectionID {
			startIndex = i
			break
		}
		if i == len(candidates)-1 {
			if procOrder.Status == "failed" {
				s.rejectProcurement(procOrder,
					fmt.Sprintf("connection %d is no longer available after a prior upstream attempt", procOrder.ConnectionID))
				return nil
			}
		}
	}

	for i := startIndex; i < len(candidates); i++ {
		candidate := candidates[i]
		connection, openErr := s.connections.Open(candidate.ConnectionID)
		if openErr != nil || connection == nil {
			if procOrder.Status == "pending" && i+1 < len(candidates) {
				logger.Warnw("procurement_source_failover",
					"procurement_order_id", procOrder.ID,
					"from_connection_id", candidate.ConnectionID,
					"to_connection_id", candidates[i+1].ConnectionID,
					"reason", "connection unavailable",
				)
				continue
			}
			if openErr != nil {
				s.markProcurementError(procOrder, fmt.Sprintf("load connection failed: %v", openErr))
				return fmt.Errorf("load connection: %w", openErr)
			}
			s.rejectProcurement(procOrder, fmt.Sprintf("connection %d not found", candidate.ConnectionID))
			return nil
		}

		procOrder.ConnectionID = candidate.ConnectionID
		req := procurementcontract.CreateOrderRequest{
			SKUID:             candidate.UpstreamSKUID,
			Quantity:          item.Quantity,
			DownstreamOrderNo: localOrder.OrderNo,
			TraceID:           procOrder.TraceID,
		}
		if len(item.ManualFormSubmissionJSON) > 0 {
			req.ManualFormData = item.ManualFormSubmissionJSON
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		resp, createErr := connection.CreateOrder(ctx, req)
		cancel()
		if createErr != nil {
			if errors.Is(createErr, procurementcontract.ErrUpstreamAuthFailed) {
				pauseErr := s.connections.Pause(candidate.ConnectionID)
				if pauseErr != nil {
					logger.Warnw("procurement_source_pause_failed",
						"procurement_order_id", procOrder.ID,
						"connection_id", candidate.ConnectionID,
						"error", pauseErr,
					)
				} else {
					logger.Warnw("procurement_source_auth_paused",
						"procurement_order_id", procOrder.ID,
						"connection_id", candidate.ConnectionID,
					)
				}
			}
			canFailover := procOrder.Status == "pending" && i+1 < len(candidates) &&
				errors.Is(createErr, procurementcontract.ErrUpstreamAuthFailed)
			if canFailover {
				s.notifyProcurementFailure(procOrder,
					fmt.Sprintf("upstream connection %d authentication failed; automatic calls paused", candidate.ConnectionID))
				logger.Warnw("procurement_source_failover",
					"procurement_order_id", procOrder.ID,
					"from_connection_id", candidate.ConnectionID,
					"to_connection_id", candidates[i+1].ConnectionID,
					"reason", "authentication failed",
				)
				continue
			}
			retryable := !errors.Is(createErr, procurementcontract.ErrUpstreamAuthFailed)
			return s.handleSubmitFailure(procOrder, connection, fmt.Sprintf("upstream request error: %v", createErr), retryable)
		}

		if !resp.OK {
			errMsg := resp.ErrorMessage
			if errMsg == "" {
				errMsg = resp.ErrorCode
			}
			canFailover := procOrder.Status == "pending" && i+1 < len(candidates) &&
				isFailoverErrorCode(resp.ErrorCode)
			if canFailover {
				logger.Warnw("procurement_source_failover",
					"procurement_order_id", procOrder.ID,
					"from_connection_id", candidate.ConnectionID,
					"to_connection_id", candidates[i+1].ConnectionID,
					"reason", resp.ErrorCode,
				)
				continue
			}
			return s.handleSubmitFailure(procOrder, connection, errMsg, isRetryableErrorCode(resp.ErrorCode))
		}

		// 成功：更新状态，重置 retry_count 用于轮询阶段
		now := time.Now()
		upstreamFields := map[string]interface{}{
			"connection_id":     candidate.ConnectionID,
			"upstream_order_id": resp.OrderID,
			"upstream_order_no": resp.OrderNo,
			"upstream_amount":   resp.Amount,
			"upstream_currency": resp.Currency,
			"updated_at":        now,
		}
		updates := maps.Clone(upstreamFields)
		updates["error_message"] = ""
		updates["retry_count"] = 0
		updates["next_retry_at"] = nil
		accepted, err := s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, constants.ProcurementStatusAccepted, updates)
		if err != nil {
			return fmt.Errorf("update procurement status: %w", err)
		}
		if !accepted {
			return s.recordUpstreamOrderAfterStatusChanged(procOrder.ID, resp.OrderNo, upstreamFields)
		}

		logger.Infow("procurement_order_accepted",
			"procurement_order_id", procOrder.ID,
			"connection_id", candidate.ConnectionID,
			"upstream_order_id", resp.OrderID,
			"upstream_order_no", resp.OrderNo,
		)

		_ = s.orderRepo.UpdateStatus(localOrder.ID, constants.OrderStatusFulfilling, map[string]interface{}{
			"updated_at": now,
		})
		if s.queue != nil {
			_ = s.queue.EnqueuePoll(procOrder.ID, 30*time.Second)
		}
		return nil
	}

	s.rejectProcurement(procOrder, "all fulfillment sources were exhausted")
	return nil
}

// markProcurementError 记录错误信息但不改变状态（用于瞬态错误，asynq 可重试）
func (s *Service) markProcurementError(procOrder *procurementdomain.Order, errMsg string) {
	now := time.Now()
	_, _ = s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, procOrder.Status, map[string]interface{}{
		"error_message": errMsg,
		"updated_at":    now,
	})
	logger.Warnw("procurement_prepare_error",
		"procurement_order_id", procOrder.ID,
		"error", errMsg,
	)
}

// rejectProcurement 将采购单标记为 rejected（用于永久性配置错误，不值得重试）
// 同时回退本地订单状态并通知管理员
func (s *Service) rejectProcurement(procOrder *procurementdomain.Order, errMsg string) {
	now := time.Now()
	rejected, _ := s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, constants.ProcurementStatusRejected, map[string]interface{}{
		"error_message": errMsg,
		"updated_at":    now,
	})
	if !rejected {
		return
	}
	logger.Warnw("procurement_rejected_config_error",
		"procurement_order_id", procOrder.ID,
		"error", errMsg,
	)
	s.rollbackLocalOrderOnProcurementFailure(procOrder, errMsg)
}

// recordUpstreamOrderAfterStatusChanged 上游已成单，但采购单在请求途中被回调推进（如秒发卡密）或被管理员取消：
// 不回退状态，只补记上游订单号，否则对账与上游退款同步会跳过这单；被取消的需告警人工处理。
func (s *Service) recordUpstreamOrderAfterStatusChanged(id uint, upstreamOrderNo string, fields map[string]interface{}) error {
	current, err := s.procRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("reload procurement order: %w", err)
	}
	if current == nil {
		return procurementcontract.ErrNotFound
	}
	if _, err := s.procRepo.UpdateStatus(id, current.Status, current.Status, fields); err != nil {
		return fmt.Errorf("record upstream order: %w", err)
	}
	if current.Status == constants.ProcurementStatusCanceled {
		logger.Errorw("procurement_canceled_but_upstream_created",
			"procurement_order_id", id,
			"upstream_order_no", upstreamOrderNo,
		)
		s.notifyProcurementFailure(current, fmt.Sprintf("procurement canceled locally but upstream order %s was created and paid", upstreamOrderNo))
		return nil
	}
	logger.Infow("procurement_accept_skipped_status_changed", "procurement_order_id", id, "status", current.Status)
	return nil
}

// rollbackLocalOrderOnProcurementFailure 采购单终态失败时回退本地订单状态并通知管理员
func (s *Service) rollbackLocalOrderOnProcurementFailure(procOrder *procurementdomain.Order, errMsg string) {
	localOrder, err := s.orderRepo.GetByID(procOrder.LocalOrderID)
	if err != nil || localOrder == nil {
		return
	}
	if localOrder.Status == constants.OrderStatusFulfilling {
		now := time.Now()
		_ = s.orderRepo.UpdateStatus(localOrder.ID, constants.OrderStatusPaid, map[string]interface{}{
			"updated_at": now,
		})
		// 如果是子订单，同步父订单状态
		if localOrder.ParentID != nil && s.orderLifecycle != nil {
			_, _ = s.orderLifecycle.SyncParentStatus(*localOrder.ParentID, now)
		}
		logger.Infow("procurement_failure_order_rolled_back",
			"procurement_order_id", procOrder.ID,
			"local_order_id", localOrder.ID,
			"from_status", constants.OrderStatusFulfilling,
			"to_status", constants.OrderStatusPaid,
		)
	}
	s.notifyProcurementFailure(procOrder, errMsg)
}

// notifyProcurementFailure 发送采购失败异常告警
func (s *Service) notifyProcurementFailure(procOrder *procurementdomain.Order, errMsg string) {
	if s.notifications == nil {
		return
	}
	_ = s.notifications.NotifyFailure(procOrder, errMsg)
}

// handleSubmitFailure 处理提交失败
func (s *Service) handleSubmitFailure(procOrder *procurementdomain.Order, connection procurementcontract.UpstreamConnection, errMsg string, retryable bool) error {
	now := time.Now()

	if retryable && procOrder.RetryCount < connection.RetryMax() {
		intervals := parseRetryIntervals(connection.RetryIntervals())
		idx := procOrder.RetryCount
		if idx >= len(intervals) {
			idx = len(intervals) - 1
		}
		delay := intervals[idx]
		nextRetry := now.Add(delay)

		updates := map[string]interface{}{
			"connection_id": procOrder.ConnectionID,
			"retry_count":   procOrder.RetryCount + 1,
			"next_retry_at": &nextRetry,
			"error_message": errMsg,
			"updated_at":    now,
		}
		failed, err := s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, constants.ProcurementStatusFailed, updates)
		if err != nil {
			return fmt.Errorf("update procurement status (failed): %w", err)
		}
		if !failed {
			return nil
		}

		logger.Warnw("procurement_submit_failed_retryable",
			"procurement_order_id", procOrder.ID,
			"retry_count", procOrder.RetryCount+1,
			"next_retry_at", nextRetry,
			"error", errMsg,
		)

		// 按配置间隔延迟重试：上游超时可能仍在处理首个请求，立即重试会与之并发
		if s.queue != nil {
			if err := s.queue.EnqueueSubmit(procOrder.ID, delay); err != nil {
				logger.Warnw("procurement_enqueue_retry_failed", "procurement_order_id", procOrder.ID, "error", err)
			}
		}

		return nil
	}

	// 不可重试或已达上限：拒绝
	updates := map[string]interface{}{
		"connection_id": procOrder.ConnectionID,
		"error_message": errMsg,
		"updated_at":    now,
	}
	rejected, err := s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, constants.ProcurementStatusRejected, updates)
	if err != nil {
		return fmt.Errorf("update procurement status (rejected): %w", err)
	}
	if !rejected {
		return nil
	}

	logger.Warnw("procurement_submit_rejected",
		"procurement_order_id", procOrder.ID,
		"error", errMsg,
	)

	// 回退本地订单状态并通知管理员
	s.rollbackLocalOrderOnProcurementFailure(procOrder, errMsg)

	return fmt.Errorf("procurement rejected: %s", errMsg)
}

// isRetryableErrorCode 判断上游错误码是否可重试
func isRetryableErrorCode(code string) bool {
	nonRetryable := map[string]bool{
		"insufficient_balance": true,
		"payment_failed":       true,
		"product_unavailable":  true,
		"sku_unavailable":      true,
		"invalid_request":      true,
		"unauthorized":         true,
		"forbidden":            true,
		"duplicate_order":      true,
		"out_of_stock":         true,
		"product_out_of_stock": true,
		// 上游 v2.1 文档 §10 + 2026-09-22 实测（未鉴权时上游实际返回 authentication_failed）
		"missing_auth_headers":       true,
		"missing_nonce":              true,
		"invalid_timestamp":          true,
		"timestamp_expired":          true,
		"invalid_nonce":              true,
		"invalid_signature":          true,
		"invalid_api_key":            true,
		"user_disabled":              true,
		"authentication_failed":      true,
		"replay_detected":            true, // 需换新 nonce 重新签名，交人工确认后再试
		"idempotency_conflict":       true,
		"insufficient_stock":         true,
		"cancel_not_allowed":         true,
		"callback_not_supported":     true,
		"payment_mode_not_supported": true,
		"product_not_supported":      true,
		"product_not_found":          true,
		"wallet_order_not_enabled":   true,
		"member_level_required":      true,
		"api_paused":                 true,
		// 上游文档 §10：请求格式错误与订单不存在同样不应重试
		"bad_request":     true,
		"order_not_found": true,
	}
	return !nonRetryable[strings.ToLower(strings.TrimSpace(code))]
}

// isFailoverErrorCode identifies failures that prove the current source did not
// create an upstream order. Timeouts, rate limits and 5xx are deliberately excluded.
func isFailoverErrorCode(code string) bool {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "authentication_failed",
		"invalid_api_key",
		"user_disabled",
		"api_paused",
		"wallet_order_not_enabled",
		"member_level_required",
		"insufficient_balance",
		"insufficient_stock",
		"out_of_stock",
		"product_out_of_stock",
		"product_not_supported",
		"product_unavailable",
		"sku_unavailable",
		"product_not_found":
		return true
	default:
		return false
	}
}

// parseRetryIntervals 解析重试间隔配置（JSON 数组格式如 "[30,60,300]"）
func parseRetryIntervals(raw string) []time.Duration {
	raw = strings.TrimSpace(raw)
	// 移除方括号
	raw = strings.TrimPrefix(raw, "[")
	raw = strings.TrimSuffix(raw, "]")

	if raw == "" {
		return []time.Duration{30 * time.Second, 60 * time.Second, 300 * time.Second}
	}

	parts := strings.Split(raw, ",")
	intervals := make([]time.Duration, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		seconds, err := strconv.Atoi(part)
		if err != nil || seconds <= 0 {
			continue
		}
		intervals = append(intervals, time.Duration(seconds)*time.Second)
	}

	if len(intervals) == 0 {
		return []time.Duration{30 * time.Second, 60 * time.Second, 300 * time.Second}
	}
	return intervals
}
