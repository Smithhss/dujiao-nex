package gormstore

import (
	"fmt"
	"testing"
	"time"

	mappingdomain "github.com/dujiao-next/internal/modules/catalog/mapping/domain"

	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"

	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"

	categorydomain "github.com/dujiao-next/internal/modules/catalog/category/domain"

	"github.com/dujiao-next/internal/constants"
	mappingcontract "github.com/dujiao-next/internal/modules/catalog/mapping/contract"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func setupMappingStoreTest(t *testing.T) (*MappingStore, *SKUMappingStore, *gorm.DB) {
	t.Helper()
	dsn := fmt.Sprintf("file:mapping_store_test_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(
		&categorydomain.Category{},
		&productdomain.Product{},
		&productdomain.ProductSKU{},
		&siteconnectiondomain.Connection{},
		&mappingdomain.Mapping{},
		&mappingdomain.SKUMapping{},
	); err != nil {
		t.Fatalf("migrate mapping models failed: %v", err)
	}
	defaultCategory := categorydomain.Category{
		ID:       1,
		Slug:     "default-test-category",
		NameJSON: jsonmap.JSON{"zh-CN": "default"},
		IsActive: true,
	}
	if err := db.Create(&defaultCategory).Error; err != nil {
		t.Fatalf("seed default category failed: %v", err)
	}
	return NewMappingStore(db), NewSKUMappingStore(db), db
}

func createMappedProduct(t *testing.T, db *gorm.DB, slug, title string) *productdomain.Product {
	t.Helper()
	product := &productdomain.Product{
		CategoryID:      1,
		Slug:            slug,
		TitleJSON:       jsonmap.JSON{"zh-CN": title},
		PriceAmount:     money.FromDecimal(decimal.NewFromInt(100)),
		PurchaseType:    constants.ProductPurchaseMember,
		FulfillmentType: constants.FulfillmentTypeUpstream,
		IsMapped:        true,
		IsActive:        true,
	}
	if err := db.Create(product).Error; err != nil {
		t.Fatalf("create product failed: %v", err)
	}
	return product
}

func createMapping(t *testing.T, store *MappingStore, connectionID, localProductID, upstreamProductID uint, upstreamStatus string, isActive bool) *mappingdomain.Mapping {
	t.Helper()
	mapping := &mappingdomain.Mapping{
		ConnectionID:      connectionID,
		LocalProductID:    localProductID,
		UpstreamProductID: upstreamProductID,
		UpstreamStatus:    upstreamStatus,
		IsActive:          true,
	}
	if err := store.Create(mapping); err != nil {
		t.Fatalf("create mapping failed: %v", err)
	}
	// IsActive 带 default:true 标签，Create 会忽略 false 零值，停用需走 Update
	if !isActive {
		mapping.IsActive = false
		if err := store.Update(mapping); err != nil {
			t.Fatalf("deactivate mapping failed: %v", err)
		}
	}
	return mapping
}

func TestMappingStoreAllowsMultipleSourcesAndOrdersByPriority(t *testing.T) {
	store, _, db := setupMappingStoreTest(t)
	product := createMappedProduct(t, db, "multi-source-product", "多源商品")

	backup := createMapping(t, store, 1, product.ID, 1001, mappingdomain.UpstreamStatusActive, true)
	backup.Priority = 200
	if err := store.Update(backup); err != nil {
		t.Fatalf("update backup priority: %v", err)
	}
	primary := createMapping(t, store, 2, product.ID, 2001, mappingdomain.UpstreamStatusActive, true)
	primary.Priority = 10
	if err := store.Update(primary); err != nil {
		t.Fatalf("update primary priority: %v", err)
	}
	disabled := createMapping(t, store, 3, product.ID, 3001, mappingdomain.UpstreamStatusActive, false)
	disabled.Priority = 1
	if err := store.Update(disabled); err != nil {
		t.Fatalf("update disabled priority: %v", err)
	}

	first, err := store.GetByLocalProductID(product.ID)
	if err != nil {
		t.Fatalf("get preferred mapping: %v", err)
	}
	if first == nil || first.ID != primary.ID {
		t.Fatalf("preferred mapping = %#v, want active primary %d", first, primary.ID)
	}

	rows, err := store.ListByLocalProductID(product.ID)
	if err != nil {
		t.Fatalf("list mappings by local product: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("mapping count = %d, want 3", len(rows))
	}
	if rows[0].ID != primary.ID || rows[1].ID != backup.ID || rows[2].ID != disabled.ID {
		t.Fatalf("mapping order = [%d %d %d], want [%d %d %d]", rows[0].ID, rows[1].ID, rows[2].ID, primary.ID, backup.ID, disabled.ID)
	}

	bySource, err := store.GetByConnectionAndLocalProductID(backup.ConnectionID, product.ID)
	if err != nil || bySource == nil || bySource.ID != backup.ID {
		t.Fatalf("get mapping by source = %#v, %v; want backup %d", bySource, err, backup.ID)
	}
}

func TestMappingStoreListFiltersAndPaginates(t *testing.T) {
	store, _, db := setupMappingStoreTest(t)

	rechargeCard := createMappedProduct(t, db, "recharge-card", "上游充值卡")
	plainProduct := createMappedProduct(t, db, "plain-product", "普通商品")
	otherSite := createMappedProduct(t, db, "other-site", "另一站点商品")

	createMapping(t, store, 1, rechargeCard.ID, 1001, mappingdomain.UpstreamStatusActive, true)
	inactive := createMapping(t, store, 1, plainProduct.ID, 1002, mappingdomain.UpstreamStatusInactive, false)
	createMapping(t, store, 2, otherSite.ID, 2001, mappingdomain.UpstreamStatusActive, true)

	if _, total, err := store.List(mappingcontract.ListFilter{}); err != nil || total != 3 {
		t.Fatalf("list all: total=%d err=%v, want 3", total, err)
	}
	if _, total, err := store.List(mappingcontract.ListFilter{ConnectionID: 1}); err != nil || total != 2 {
		t.Fatalf("list by connection: total=%d err=%v, want 2", total, err)
	}
	rows, total, err := store.List(mappingcontract.ListFilter{UpstreamStatus: mappingdomain.UpstreamStatusInactive})
	if err != nil || total != 1 || len(rows) != 1 || rows[0].ID != inactive.ID {
		t.Fatalf("list by upstream status: rows=%d total=%d err=%v, want the inactive mapping", len(rows), total, err)
	}
	if _, total, err := store.List(mappingcontract.ListFilter{ProductStatus: "active"}); err != nil || total != 2 {
		t.Fatalf("list by product status active: total=%d err=%v, want 2", total, err)
	}
	if _, total, err := store.List(mappingcontract.ListFilter{ProductStatus: "inactive"}); err != nil || total != 1 {
		t.Fatalf("list by product status inactive: total=%d err=%v, want 1", total, err)
	}
	rows, total, err = store.List(mappingcontract.ListFilter{Search: "充值"})
	if err != nil || total != 1 || len(rows) != 1 || rows[0].LocalProductID != rechargeCard.ID {
		t.Fatalf("list by search: rows=%d total=%d err=%v, want the recharge card mapping", len(rows), total, err)
	}

	rows, total, err = store.List(mappingcontract.ListFilter{Page: 1, PageSize: 2})
	if err != nil || total != 3 || len(rows) != 2 {
		t.Fatalf("list page 1: rows=%d total=%d err=%v, want 2 rows of 3", len(rows), total, err)
	}
	rows, total, err = store.List(mappingcontract.ListFilter{Page: 2, PageSize: 2})
	if err != nil || total != 3 || len(rows) != 1 {
		t.Fatalf("list page 2: rows=%d total=%d err=%v, want 1 row of 3", len(rows), total, err)
	}
}

func TestMappingStoreDeleteByLocalProductRemovesSKUMappings(t *testing.T) {
	store, skuStore, db := setupMappingStoreTest(t)

	removed := createMappedProduct(t, db, "removed-product", "待删除商品")
	kept := createMappedProduct(t, db, "kept-product", "保留商品")
	removedMapping := createMapping(t, store, 1, removed.ID, 1001, mappingdomain.UpstreamStatusActive, true)
	keptMapping := createMapping(t, store, 1, kept.ID, 1002, mappingdomain.UpstreamStatusActive, true)

	for i, mappingID := range []uint{removedMapping.ID, removedMapping.ID, keptMapping.ID} {
		if err := skuStore.Create(&mappingdomain.SKUMapping{
			ProductMappingID: mappingID,
			LocalSKUID:       uint(100 + i),
			UpstreamSKUID:    uint(200 + i),
		}); err != nil {
			t.Fatalf("create sku mapping failed: %v", err)
		}
	}

	if err := store.DeleteByLocalProduct(removed.ID); err != nil {
		t.Fatalf("delete by local product failed: %v", err)
	}

	if mapping, err := store.GetByLocalProductID(removed.ID); err != nil || mapping != nil {
		t.Fatalf("removed mapping should be gone: mapping=%v err=%v", mapping, err)
	}
	if rows, err := skuStore.ListByProductMapping(removedMapping.ID); err != nil || len(rows) != 0 {
		t.Fatalf("removed sku mappings should be gone: rows=%d err=%v", len(rows), err)
	}
	var deletedMapping mappingdomain.Mapping
	if err := db.Where("id = ? AND deleted_at IS NOT NULL", removedMapping.ID).First(&deletedMapping).Error; err != nil {
		t.Fatalf("mapping must remain persisted with deleted_at: %v", err)
	}
	var deletedSKUCount int64
	if err := db.Model(&mappingdomain.SKUMapping{}).
		Where("product_mapping_id = ? AND deleted_at IS NOT NULL", removedMapping.ID).
		Count(&deletedSKUCount).Error; err != nil {
		t.Fatalf("count soft-deleted sku mappings: %v", err)
	}
	if deletedSKUCount != 2 {
		t.Fatalf("soft-deleted sku mappings = %d, want 2", deletedSKUCount)
	}
	if mapping, err := store.GetByLocalProductID(kept.ID); err != nil || mapping == nil {
		t.Fatalf("kept mapping should survive: mapping=%v err=%v", mapping, err)
	}
	if rows, err := skuStore.ListByProductMapping(keptMapping.ID); err != nil || len(rows) != 1 {
		t.Fatalf("kept sku mapping should survive: rows=%d err=%v", len(rows), err)
	}
}

func TestMappingStoreDeleteHidesMappingFromEveryReadPath(t *testing.T) {
	store, _, db := setupMappingStoreTest(t)
	product := createMappedProduct(t, db, "single-delete", "单条删除")
	mapping := createMapping(t, store, 9, product.ID, 9001, mappingdomain.UpstreamStatusActive, true)

	if err := store.Delete(mapping.ID); err != nil {
		t.Fatalf("delete mapping: %v", err)
	}

	if got, err := store.GetByID(mapping.ID); err != nil || got != nil {
		t.Fatalf("GetByID after delete = %#v, %v; want nil, nil", got, err)
	}
	if got, err := store.GetByConnectionAndUpstreamID(mapping.ConnectionID, mapping.UpstreamProductID); err != nil || got != nil {
		t.Fatalf("GetByConnectionAndUpstreamID after delete = %#v, %v; want nil, nil", got, err)
	}
	if rows, total, err := store.List(mappingcontract.ListFilter{}); err != nil || total != 0 || len(rows) != 0 {
		t.Fatalf("List after delete = rows %d total %d err %v; want empty", len(rows), total, err)
	}
	if rows, err := store.ListActiveByConnection(mapping.ConnectionID); err != nil || len(rows) != 0 {
		t.Fatalf("ListActiveByConnection after delete = rows %d err %v; want empty", len(rows), err)
	}
	if ids, err := store.ListUpstreamIDsByConnection(mapping.ConnectionID); err != nil || len(ids) != 0 {
		t.Fatalf("ListUpstreamIDsByConnection after delete = ids %v err %v; want empty", ids, err)
	}
}

func TestPickDisplayMappingPrefersActivePrioritySource(t *testing.T) {
	mappings := []mappingdomain.Mapping{
		{ID: 1, Priority: 10, IsActive: true, UpstreamStatus: mappingdomain.UpstreamStatusActive, UpstreamFulfillmentType: constants.FulfillmentTypeManual},
		{ID: 2, Priority: 20, IsActive: true, UpstreamStatus: mappingdomain.UpstreamStatusActive, UpstreamFulfillmentType: constants.FulfillmentTypeAuto},
	}
	skuMappings := []mappingdomain.SKUMapping{
		{ProductMappingID: 1, LocalSKUID: 11, UpstreamIsActive: false},
		{ProductMappingID: 2, LocalSKUID: 11, UpstreamIsActive: true},
	}

	got := mappingdomain.PickDisplayMapping(mappings, skuMappings)
	if got == nil || got.ID != 2 {
		t.Fatalf("expected active priority source 2, got %+v", got)
	}
}

func TestBestAvailableSKUStockDoesNotSumAcrossSources(t *testing.T) {
	mappings := []mappingdomain.Mapping{
		{ID: 1, Priority: 10, IsActive: true, UpstreamStatus: mappingdomain.UpstreamStatusActive},
		{ID: 2, Priority: 20, IsActive: true, UpstreamStatus: mappingdomain.UpstreamStatusActive},
	}
	skuMappings := []mappingdomain.SKUMapping{
		{ProductMappingID: 1, LocalSKUID: 11, UpstreamIsActive: true, UpstreamStock: 3},
		{ProductMappingID: 2, LocalSKUID: 11, UpstreamIsActive: true, UpstreamStock: 7},
	}

	stock, available := mappingdomain.BestAvailableSKUStock(11, mappings, skuMappings)
	if !available || stock != 7 {
		t.Fatalf("expected best single-source stock 7, got stock=%d available=%v", stock, available)
	}
}

func TestMappingIsDeliverableRequiresActiveConnection(t *testing.T) {
	mapping := mappingdomain.Mapping{
		IsActive:       true,
		UpstreamStatus: mappingdomain.UpstreamStatusActive,
		Connection: &siteconnectiondomain.Connection{
			Status: constants.ConnectionStatusDisabled,
		},
	}
	if mapping.IsDeliverable() {
		t.Fatal("expected disabled connection source to be unavailable")
	}
}
