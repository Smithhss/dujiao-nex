package procurement_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"

	mappingdomain "github.com/dujiao-next/internal/modules/catalog/mapping/domain"

	"github.com/dujiao-next/internal/constants"
	siteconnectionapp "github.com/dujiao-next/internal/modules/siteconnection/application"
	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"
	"gorm.io/gorm"
)

// ── SubmitToUpstream tests ──

func TestSubmitToUpstream_Success(t *testing.T) {
	db := setupProcurementTestDB(t)

	order := createProcTestOrder(t, db, "PROC-SUBMIT-001", constants.OrderStatusPaid, constants.FulfillmentTypeUpstream)
	// 创建 product mapping 和 sku mapping
	pm := &mappingdomain.Mapping{
		ConnectionID:      1,
		LocalProductID:    1,
		UpstreamProductID: 101,
		IsActive:          true,
	}
	db.Create(pm)
	sm := &mappingdomain.SKUMapping{
		ProductMappingID: pm.ID,
		LocalSKUID:       1,
		UpstreamSKUID:    201,
		UpstreamIsActive: true,
	}
	db.Create(sm)

	// mock upstream server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"ok":       true,
			"order_id": 999,
			"order_no": "UP-999",
			"status":   "accepted",
			"amount":   "50.00",
			"currency": "CNY",
		})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn, err := connSvc.Create(siteconnectionapp.CreateInput{
		Name:      "test-upstream",
		BaseURL:   server.URL,
		ApiKey:    "key",
		ApiSecret: "secret",
		Protocol:  constants.ConnectionProtocolDujiaoNext,
	})
	if err != nil {
		t.Fatalf("create connection: %v", err)
	}

	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending")

	svc := newTestProcurementService(db, connSvc)

	if err := svc.SubmitToUpstream(proc.ID); err != nil {
		t.Fatalf("SubmitToUpstream: %v", err)
	}

	// 验证采购单状态 = accepted
	var updatedProc ProcurementOrder
	db.First(&updatedProc, proc.ID)
	if updatedProc.Status != "accepted" {
		t.Errorf("expected procurement status 'accepted', got %q", updatedProc.Status)
	}
	if updatedProc.UpstreamOrderID != 999 {
		t.Errorf("expected upstream_order_id=999, got %d", updatedProc.UpstreamOrderID)
	}

	// 验证本地订单状态 = fulfilling
	var updatedOrder orderdomain.Order
	db.First(&updatedOrder, order.ID)
	if updatedOrder.Status != constants.OrderStatusFulfilling {
		t.Errorf("expected order status %q, got %q", constants.OrderStatusFulfilling, updatedOrder.Status)
	}
}

func TestSubmitToUpstream_NonRetryableError_Rejects(t *testing.T) {
	db := setupProcurementTestDB(t)

	order := createProcTestOrder(t, db, "PROC-NONRETRY-001", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	pm := &mappingdomain.Mapping{ConnectionID: 1, LocalProductID: 1, UpstreamProductID: 101, IsActive: true}
	db.Create(pm)
	sm := &mappingdomain.SKUMapping{ProductMappingID: pm.ID, LocalSKUID: 1, UpstreamSKUID: 201, UpstreamIsActive: true}
	db.Create(sm)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"ok":            false,
			"error_code":    "product_out_of_stock",
			"error_message": "product out of stock",
		})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn, _ := connSvc.Create(siteconnectionapp.CreateInput{
		Name: "test-upstream", BaseURL: server.URL,
		ApiKey: "key", ApiSecret: "secret", Protocol: constants.ConnectionProtocolDujiaoNext,
	})

	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending")
	svc := newTestProcurementService(db, connSvc)

	// 不可重试错误应返回 error
	_ = svc.SubmitToUpstream(proc.ID)

	// 验证采购单状态 = rejected
	var updatedProc ProcurementOrder
	db.First(&updatedProc, proc.ID)
	if updatedProc.Status != "rejected" {
		t.Errorf("expected procurement status 'rejected', got %q", updatedProc.Status)
	}

	// 验证本地订单状态回退到 paid
	var updatedOrder orderdomain.Order
	db.First(&updatedOrder, order.ID)
	if updatedOrder.Status != constants.OrderStatusPaid {
		t.Errorf("expected order status %q after rejection, got %q", constants.OrderStatusPaid, updatedOrder.Status)
	}
}

func TestSubmitToUpstream_RetryableError_Retries(t *testing.T) {
	db := setupProcurementTestDB(t)

	order := createProcTestOrder(t, db, "PROC-RETRY-001", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	pm := &mappingdomain.Mapping{ConnectionID: 1, LocalProductID: 1, UpstreamProductID: 101, IsActive: true}
	db.Create(pm)
	sm := &mappingdomain.SKUMapping{ProductMappingID: pm.ID, LocalSKUID: 1, UpstreamSKUID: 201, UpstreamIsActive: true}
	db.Create(sm)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"ok":            false,
			"error_code":    "server_error",
			"error_message": "temporary failure",
		})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn, _ := connSvc.Create(siteconnectionapp.CreateInput{
		Name: "test-upstream", BaseURL: server.URL,
		ApiKey: "key", ApiSecret: "secret", Protocol: constants.ConnectionProtocolDujiaoNext,
		RetryMax: 3,
	})

	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending")
	svc := newTestProcurementService(db, connSvc)

	// 可重试错误不应返回 error（已入队重试）
	if err := svc.SubmitToUpstream(proc.ID); err != nil {
		t.Fatalf("expected no error for retryable failure, got: %v", err)
	}

	// 验证采购单状态 = failed（而非 rejected）
	var updatedProc ProcurementOrder
	db.First(&updatedProc, proc.ID)
	if updatedProc.Status != "failed" {
		t.Errorf("expected procurement status 'failed', got %q", updatedProc.Status)
	}
	if updatedProc.RetryCount != 1 {
		t.Errorf("expected retry_count=1, got %d", updatedProc.RetryCount)
	}
}

func TestHandleSubmitFailure_MaxRetriesExhausted(t *testing.T) {
	db := setupProcurementTestDB(t)

	order := createProcTestOrder(t, db, "PROC-MAXRETRY-001", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	productMapping := &mappingdomain.Mapping{ConnectionID: 1, LocalProductID: 1, UpstreamProductID: 101, IsActive: true}
	db.Create(productMapping)
	db.Create(&mappingdomain.SKUMapping{
		ProductMappingID: productMapping.ID,
		LocalSKUID:       1,
		UpstreamSKUID:    201,
		UpstreamIsActive: true,
	})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":            false,
			"error_code":    "server_error",
			"error_message": "timeout after retries",
		})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn, err := connSvc.Create(siteconnectionapp.CreateInput{
		Name: "test-upstream", BaseURL: server.URL,
		ApiKey: "key", ApiSecret: "secret", Protocol: constants.ConnectionProtocolDujiaoNext,
		RetryMax: 2, RetryIntervals: "[30,60]",
	})
	if err != nil {
		t.Fatalf("create connection: %v", err)
	}

	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "failed")
	// 设置 retry_count 已达上限
	db.Model(proc).Update("retry_count", 2)

	svc := newTestProcurementService(db, connSvc)

	// 通过公开提交入口验证：可重试错误在次数耗尽后仍必须转为 rejected。
	_ = svc.SubmitToUpstream(proc.ID)

	// 验证采购单状态 = rejected
	var updatedProc ProcurementOrder
	db.First(&updatedProc, proc.ID)
	if updatedProc.Status != "rejected" {
		t.Errorf("expected procurement status 'rejected', got %q", updatedProc.Status)
	}

	// 验证本地订单回退到 paid
	var updatedOrder orderdomain.Order
	db.First(&updatedOrder, order.ID)
	if updatedOrder.Status != constants.OrderStatusPaid {
		t.Errorf("expected order status %q, got %q", constants.OrderStatusPaid, updatedOrder.Status)
	}
}

func TestSubmitToUpstreamFailsOverOnDefinitiveFailure(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-FAILOVER-001", constants.OrderStatusPaid, constants.FulfillmentTypeUpstream)

	primaryCalls := 0
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		primaryCalls++
		writeJSON(t, w, map[string]any{
			"ok":            false,
			"error_code":    "insufficient_balance",
			"error_message": "balance is empty",
		})
	}))
	defer primary.Close()

	backupCalls := 0
	backup := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		backupCalls++
		writeJSON(t, w, map[string]any{
			"ok": true, "order_id": 999, "order_no": "UP-BACKUP-999",
			"status": "accepted", "amount": "50.00", "currency": "CNY",
		})
	}))
	defer backup.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	primaryConn := createActiveTestConnection(t, db, connSvc, "primary", primary.URL)
	backupConn := createActiveTestConnection(t, db, connSvc, "backup", backup.URL)
	createTestSourceMapping(t, db, primaryConn.ID, 10, 201, 0)
	createTestSourceMapping(t, db, backupConn.ID, 20, 202, 10)

	proc := createTestProcurementOrder(t, db, primaryConn.ID, order.ID, order.OrderNo, "pending")
	svc := newTestProcurementService(db, connSvc)
	if err := svc.SubmitToUpstream(proc.ID); err != nil {
		t.Fatalf("SubmitToUpstream: %v", err)
	}

	var updated ProcurementOrder
	if err := db.First(&updated, proc.ID).Error; err != nil {
		t.Fatalf("reload procurement: %v", err)
	}
	if updated.Status != "accepted" || updated.ConnectionID != backupConn.ID {
		t.Fatalf("expected accepted on backup source, got status=%s connection=%d", updated.Status, updated.ConnectionID)
	}
	if primaryCalls != 1 || backupCalls != 1 {
		t.Fatalf("expected one call per source, got primary=%d backup=%d", primaryCalls, backupCalls)
	}
}

func TestSubmitToUpstreamFailsOverOnAuthFailure(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-FAILOVER-AUTH-001", constants.OrderStatusPaid, constants.FulfillmentTypeUpstream)

	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error_code": "authentication_failed", "error_message": "bad key",
		})
	}))
	defer primary.Close()
	backup := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(t, w, map[string]any{
			"ok": true, "order_id": 1000, "order_no": "UP-BACKUP-1000",
			"status": "accepted", "amount": "50.00", "currency": "CNY",
		})
	}))
	defer backup.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	primaryConn := createActiveTestConnection(t, db, connSvc, "primary-auth", primary.URL)
	backupConn := createActiveTestConnection(t, db, connSvc, "backup-auth", backup.URL)
	createTestSourceMapping(t, db, primaryConn.ID, 10, 201, 10)
	createTestSourceMapping(t, db, backupConn.ID, 20, 202, 10)

	proc := createTestProcurementOrder(t, db, primaryConn.ID, order.ID, order.OrderNo, "pending")
	svc := newTestProcurementService(db, connSvc)
	if err := svc.SubmitToUpstream(proc.ID); err != nil {
		t.Fatalf("SubmitToUpstream: %v", err)
	}

	var updated ProcurementOrder
	db.First(&updated, proc.ID)
	if updated.Status != "accepted" || updated.ConnectionID != backupConn.ID {
		t.Fatalf("expected accepted on backup source, got status=%s connection=%d", updated.Status, updated.ConnectionID)
	}
	var pausedPrimary siteconnectiondomain.Connection
	if err := db.First(&pausedPrimary, primaryConn.ID).Error; err != nil {
		t.Fatalf("reload primary connection: %v", err)
	}
	if pausedPrimary.Status != constants.ConnectionStatusDisabled {
		t.Fatalf("expected auth-failed source to be disabled, got %q", pausedPrimary.Status)
	}
}

func TestSubmitToUpstreamDoesNotFailoverOnServerErrorOrRetry(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-NO-FAILOVER-001", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)

	primaryCalls := 0
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		primaryCalls++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error_code": "server_error", "error_message": "temporary",
		})
	}))
	defer primary.Close()
	backupCalls := 0
	backup := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		backupCalls++
		writeJSON(t, w, map[string]any{"ok": true, "order_id": 1, "order_no": "SHOULD-NOT-RUN"})
	}))
	defer backup.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	primaryConn := createActiveTestConnection(t, db, connSvc, "primary-5xx", primary.URL)
	backupConn := createActiveTestConnection(t, db, connSvc, "backup-5xx", backup.URL)
	createTestSourceMapping(t, db, primaryConn.ID, 10, 201, 10)
	createTestSourceMapping(t, db, backupConn.ID, 20, 202, 10)

	proc := createTestProcurementOrder(t, db, primaryConn.ID, order.ID, order.OrderNo, "pending")
	svc := newTestProcurementService(db, connSvc)
	if err := svc.SubmitToUpstream(proc.ID); err != nil {
		t.Fatalf("first SubmitToUpstream: %v", err)
	}
	if err := svc.SubmitToUpstream(proc.ID); err != nil {
		t.Fatalf("retry SubmitToUpstream: %v", err)
	}

	var updated ProcurementOrder
	db.First(&updated, proc.ID)
	if updated.ConnectionID != primaryConn.ID {
		t.Fatalf("retry must stay on primary, got connection=%d", updated.ConnectionID)
	}
	if updated.Status != "failed" {
		t.Fatalf("expected retryable failure status, got %s", updated.Status)
	}
	if primaryCalls != 2 || backupCalls != 0 {
		t.Fatalf("expected no cross-source failover, got primary=%d backup=%d", primaryCalls, backupCalls)
	}
}

func TestSubmitToUpstreamNon200BusinessErrorsRejectWithoutRetry(t *testing.T) {
	cases := []struct {
		name   string
		code   string
		status int
	}{
		{name: "invalid_request", code: "invalid_request", status: http.StatusBadRequest},
		{name: "insufficient_balance", code: "insufficient_balance", status: http.StatusConflict},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := setupProcurementTestDB(t)
			order := createProcTestOrder(t, db, "PROC-NON200-"+tc.name, constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				writeJSON(t, w, map[string]any{
					"error_code":    tc.code,
					"error_message": tc.name,
				})
			}))
			defer server.Close()

			connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
			conn := createActiveTestConnection(t, db, connSvc, "non200-"+tc.name, server.URL)
			createTestSourceMapping(t, db, conn.ID, 10, 201, 0)

			proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending")
			svc := newTestProcurementService(db, connSvc)

			if err := svc.SubmitToUpstream(proc.ID); err == nil {
				t.Fatal("非 200 业务错误应直接拒绝，不应入队重试")
			}

			var updated ProcurementOrder
			db.First(&updated, proc.ID)
			if updated.Status != "rejected" {
				t.Fatalf("expected rejected, got %s", updated.Status)
			}
			if updated.RetryCount != 0 {
				t.Fatalf("expected retry_count=0, got %d", updated.RetryCount)
			}

			var connection siteconnectiondomain.Connection
			db.First(&connection, conn.ID)
			if connection.Status != constants.ConnectionStatusActive {
				t.Fatalf("业务错误不应停用连接，got %s", connection.Status)
			}
		})
	}
}

func TestSubmitToUpstream403BusinessErrorDoesNotPauseConnection(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-403-BUSINESS", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		writeJSON(t, w, map[string]any{
			"error_code":    "member_level_required",
			"error_message": "members only",
		})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn := createActiveTestConnection(t, db, connSvc, "member-only", server.URL)
	createTestSourceMapping(t, db, conn.ID, 10, 201, 0)

	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending")
	svc := newTestProcurementService(db, connSvc)

	if err := svc.SubmitToUpstream(proc.ID); err == nil {
		t.Fatal("member_level_required 应直接拒绝")
	}

	var updated ProcurementOrder
	db.First(&updated, proc.ID)
	if updated.Status != "rejected" {
		t.Fatalf("expected rejected, got %s", updated.Status)
	}

	var connection siteconnectiondomain.Connection
	db.First(&connection, conn.ID)
	if connection.Status != constants.ConnectionStatusActive {
		t.Fatalf("业务 403 不应停用整个连接，got %s", connection.Status)
	}
}

func TestSubmitToUpstream403CredentialPausedPausesConnection(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-403-PAUSED", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		writeJSON(t, w, map[string]any{
			"error_code":    "credential_paused",
			"error_message": "credential paused",
		})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn := createActiveTestConnection(t, db, connSvc, "paused-credential", server.URL)
	createTestSourceMapping(t, db, conn.ID, 10, 201, 0)

	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending")
	svc := newTestProcurementService(db, connSvc)

	if err := svc.SubmitToUpstream(proc.ID); err == nil {
		t.Fatal("credential_paused 应直接拒绝")
	}

	var updated ProcurementOrder
	db.First(&updated, proc.ID)
	if updated.Status != "rejected" {
		t.Fatalf("expected rejected, got %s", updated.Status)
	}

	var connection siteconnectiondomain.Connection
	db.First(&connection, conn.ID)
	if connection.Status != constants.ConnectionStatusDisabled {
		t.Fatalf("credential_paused 应停用连接，got %s", connection.Status)
	}
}

func TestSubmitToUpstream200CredentialPausedPausesWithoutRetry(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-200-PAUSED", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(t, w, map[string]any{
			"ok":            false,
			"error_code":    "credential_paused",
			"error_message": "credential paused",
		})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn := createActiveTestConnection(t, db, connSvc, "paused-credential-200", server.URL)
	createTestSourceMapping(t, db, conn.ID, 10, 201, 0)

	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending")
	queue := &fakeProcurementEnqueuer{}
	svc := newTestProcurementService(db, connSvc, queue)

	if err := svc.SubmitToUpstream(proc.ID); err == nil {
		t.Fatal("credential_paused 应直接拒绝")
	}

	var updated ProcurementOrder
	db.First(&updated, proc.ID)
	if updated.Status != "rejected" {
		t.Fatalf("expected rejected, got %s", updated.Status)
	}
	if updated.RetryCount != 0 {
		t.Fatalf("expected retry_count=0, got %d", updated.RetryCount)
	}
	if len(queue.submitDelays) != 0 {
		t.Fatalf("credential_paused 不应入队重试: %v", queue.submitDelays)
	}

	var connection siteconnectiondomain.Connection
	db.First(&connection, conn.ID)
	if connection.Status != constants.ConnectionStatusDisabled {
		t.Fatalf("credential_paused 应停用连接，got %s", connection.Status)
	}
}

func TestSubmitToUpstream429UsesRetryAfterAndDelaysQueue(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-429-RETRY-AFTER", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "5")
		w.WriteHeader(http.StatusTooManyRequests)
		writeJSON(t, w, map[string]any{
			"error_code":    "rate_limited",
			"error_message": "too many requests",
		})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn, err := connSvc.Create(siteconnectionapp.CreateInput{
		Name:           "rate-limited",
		BaseURL:        server.URL,
		ApiKey:         "key",
		ApiSecret:      "secret",
		Protocol:       constants.ConnectionProtocolDujiaoNext,
		RetryMax:       3,
		RetryIntervals: "[1]",
	})
	if err != nil {
		t.Fatalf("create connection: %v", err)
	}
	if err := db.Model(&siteconnectiondomain.Connection{}).Where("id = ?", conn.ID).
		Update("status", constants.ConnectionStatusActive).Error; err != nil {
		t.Fatalf("activate connection: %v", err)
	}
	conn.Status = constants.ConnectionStatusActive
	createTestSourceMapping(t, db, conn.ID, 10, 201, 0)

	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending")
	queue := &fakeProcurementEnqueuer{}
	svc := newTestProcurementService(db, connSvc, queue)

	if err := svc.SubmitToUpstream(proc.ID); err != nil {
		t.Fatalf("429 应进入延迟重试，got %v", err)
	}

	var updated ProcurementOrder
	db.First(&updated, proc.ID)
	if updated.Status != "failed" || updated.RetryCount != 1 {
		t.Fatalf("expected failed retry_count=1, got status=%s retry_count=%d", updated.Status, updated.RetryCount)
	}
	if updated.NextRetryAt == nil || time.Until(*updated.NextRetryAt) < 4*time.Second {
		t.Fatalf("next_retry_at 未按 Retry-After 延后: %v", updated.NextRetryAt)
	}
	if len(queue.submitDelays) != 1 || queue.submitDelays[0] < 4*time.Second {
		t.Fatalf("EnqueueSubmit 未收到 Retry-After 延迟: %v", queue.submitDelays)
	}
}

func TestCreateForOrderUsesBackupWhenPrimaryStockInsufficient(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-CREATE-BACKUP-001", constants.OrderStatusPaid, constants.FulfillmentTypeUpstream)

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	primaryConn := createActiveTestConnection(t, db, connSvc, "primary-stock", "http://127.0.0.1:1")
	backupConn := createActiveTestConnection(t, db, connSvc, "backup-stock", "http://127.0.0.1:2")
	createTestSourceMapping(t, db, primaryConn.ID, 10, 201, 0)
	createTestSourceMapping(t, db, backupConn.ID, 20, 202, 10)

	svc := newTestProcurementService(db, connSvc)
	if err := svc.CreateForOrder(order.ID); err != nil {
		t.Fatalf("CreateForOrder: %v", err)
	}

	var rows []ProcurementOrder
	if err := db.Find(&rows).Error; err != nil {
		t.Fatalf("list procurement orders: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected one procurement order, got %d", len(rows))
	}
	if rows[0].ConnectionID != backupConn.ID {
		t.Fatalf("expected backup connection %d, got %d", backupConn.ID, rows[0].ConnectionID)
	}
}

func createActiveTestConnection(t *testing.T, db *gorm.DB, connSvc *siteconnectionapp.Service, name, baseURL string) *siteconnectiondomain.Connection {
	t.Helper()
	conn, err := connSvc.Create(siteconnectionapp.CreateInput{
		Name:      name,
		BaseURL:   baseURL,
		ApiKey:    "key",
		ApiSecret: "secret",
		Protocol:  constants.ConnectionProtocolDujiaoNext,
	})
	if err != nil {
		t.Fatalf("create connection %s: %v", name, err)
	}
	if err := db.Model(&siteconnectiondomain.Connection{}).
		Where("id = ?", conn.ID).
		Update("status", constants.ConnectionStatusActive).Error; err != nil {
		t.Fatalf("activate connection %s: %v", name, err)
	}
	conn.Status = constants.ConnectionStatusActive
	return conn
}

func createTestSourceMapping(t *testing.T, db *gorm.DB, connectionID uint, priority int, upstreamSKUID uint, stock int) {
	t.Helper()
	productMapping := &mappingdomain.Mapping{
		ConnectionID:      connectionID,
		LocalProductID:    1,
		Priority:          priority,
		UpstreamProductID: uint(1000 + priority),
		IsActive:          true,
		UpstreamStatus:    mappingdomain.UpstreamStatusActive,
	}
	if err := db.Create(productMapping).Error; err != nil {
		t.Fatalf("create product mapping: %v", err)
	}
	if err := db.Create(&mappingdomain.SKUMapping{
		ProductMappingID: productMapping.ID,
		LocalSKUID:       1,
		UpstreamSKUID:    upstreamSKUID,
		UpstreamIsActive: true,
		UpstreamStock:    stock,
	}).Error; err != nil {
		t.Fatalf("create sku mapping: %v", err)
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, payload any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Errorf("encode response: %v", err)
	}
}
