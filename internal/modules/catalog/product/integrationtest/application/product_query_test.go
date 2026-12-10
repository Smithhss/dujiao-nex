package integrationtest

import (
	"strconv"
	"testing"

	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"

	categorydomain "github.com/dujiao-next/internal/modules/catalog/category/domain"

	productcontract "github.com/dujiao-next/internal/modules/catalog/product/contract"
	reseller "github.com/dujiao-next/internal/modules/reseller/contract"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/shopspring/decimal"
)

func TestProductServiceListPublicIncludesChildProductsForParentCategory(t *testing.T) {
	svc, db := newProductServiceForTest(t)

	parent := categorydomain.Category{
		Slug:     "games",
		NameJSON: jsonmap.JSON{"zh-CN": "games"},
	}
	child := categorydomain.Category{
		ParentID: 1,
		Slug:     "steam",
		NameJSON: jsonmap.JSON{"zh-CN": "steam"},
	}
	if err := db.Create(&parent).Error; err != nil {
		t.Fatalf("create parent category failed: %v", err)
	}
	child.ParentID = parent.ID
	if err := db.Create(&child).Error; err != nil {
		t.Fatalf("create child category failed: %v", err)
	}

	parentProduct := productdomain.Product{
		CategoryID:  parent.ID,
		Slug:        "parent-product",
		TitleJSON:   jsonmap.JSON{"zh-CN": "parent-product"},
		PriceAmount: money.FromDecimal(decimal.NewFromInt(10)),
		IsActive:    true,
	}
	childProduct := productdomain.Product{
		CategoryID:  child.ID,
		Slug:        "child-product",
		TitleJSON:   jsonmap.JSON{"zh-CN": "child-product"},
		PriceAmount: money.FromDecimal(decimal.NewFromInt(10)),
		IsActive:    true,
	}
	if err := db.Create(&parentProduct).Error; err != nil {
		t.Fatalf("create parent product failed: %v", err)
	}
	if err := db.Create(&childProduct).Error; err != nil {
		t.Fatalf("create child product failed: %v", err)
	}

	products, total, err := svc.Read.ListPublic(strconv.FormatUint(uint64(parent.ID), 10), "", "", 1, 20)
	if err != nil {
		t.Fatalf("list public products failed: %v", err)
	}
	if total != 2 {
		t.Fatalf("expected total=2, got %d", total)
	}
	if len(products) != 2 {
		t.Fatalf("expected 2 products, got %d", len(products))
	}
}

func TestProductServiceListPublicSortOrderDescending(t *testing.T) {
	svc, db := newProductServiceForTest(t)

	category := categorydomain.Category{
		Slug:     "sort-test",
		NameJSON: jsonmap.JSON{"zh-CN": "sort-test"},
		IsActive: true,
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category failed: %v", err)
	}

	high := productdomain.Product{
		CategoryID:  category.ID,
		Slug:        "high-sort-product",
		TitleJSON:   jsonmap.JSON{"zh-CN": "high"},
		PriceAmount: money.FromDecimal(decimal.NewFromInt(10)),
		IsActive:    true,
		SortOrder:   100,
	}
	low := productdomain.Product{
		CategoryID:  category.ID,
		Slug:        "low-sort-product",
		TitleJSON:   jsonmap.JSON{"zh-CN": "low"},
		PriceAmount: money.FromDecimal(decimal.NewFromInt(10)),
		IsActive:    true,
		SortOrder:   1,
	}
	if err := db.Create(&high).Error; err != nil {
		t.Fatalf("create high sort product failed: %v", err)
	}
	if err := db.Create(&low).Error; err != nil {
		t.Fatalf("create low sort product failed: %v", err)
	}

	rows, total, err := svc.Read.ListPublic("", "", "", 1, 20)
	if err != nil {
		t.Fatalf("list public products failed: %v", err)
	}
	if total != 2 {
		t.Fatalf("expected total=2, got %d", total)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 products, got %d", len(rows))
	}
	if rows[0].Slug != "high-sort-product" || rows[1].Slug != "low-sort-product" {
		t.Fatalf("expected high sort_order first, got %s then %s", rows[0].Slug, rows[1].Slug)
	}
}

func TestProductServiceListPublicSortsByPrice(t *testing.T) {
	svc, db := newProductServiceForTest(t)

	category := categorydomain.Category{
		Slug:     "price-sort-test",
		NameJSON: jsonmap.JSON{"zh-CN": "price-sort-test"},
		IsActive: true,
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category failed: %v", err)
	}

	for _, item := range []struct {
		slug  string
		price int64
	}{
		{slug: "price-30", price: 30},
		{slug: "price-10", price: 10},
		{slug: "price-20", price: 20},
	} {
		product := productdomain.Product{
			CategoryID:  category.ID,
			Slug:        item.slug,
			TitleJSON:   jsonmap.JSON{"zh-CN": item.slug},
			PriceAmount: money.FromDecimal(decimal.NewFromInt(item.price)),
			IsActive:    true,
		}
		if err := db.Create(&product).Error; err != nil {
			t.Fatalf("create product %s failed: %v", item.slug, err)
		}
	}

	ascending, total, err := svc.Read.ListPublic("", "", "price_asc", 1, 20)
	if err != nil {
		t.Fatalf("list price ascending failed: %v", err)
	}
	if total != 3 {
		t.Fatalf("expected total=3, got %d", total)
	}
	if ascending[0].Slug != "price-10" || ascending[1].Slug != "price-20" || ascending[2].Slug != "price-30" {
		t.Fatalf("unexpected ascending order: %s, %s, %s", ascending[0].Slug, ascending[1].Slug, ascending[2].Slug)
	}

	descending, _, err := svc.Read.ListPublic("", "", "price_desc", 1, 20)
	if err != nil {
		t.Fatalf("list price descending failed: %v", err)
	}
	if descending[0].Slug != "price-30" || descending[1].Slug != "price-20" || descending[2].Slug != "price-10" {
		t.Fatalf("unexpected descending order: %s, %s, %s", descending[0].Slug, descending[1].Slug, descending[2].Slug)
	}
}

func TestProductServiceListPublicPriceSortUsesDisplaySKUPrice(t *testing.T) {
	svc, db := newProductServiceForTest(t)

	category := categorydomain.Category{
		Slug:     "display-price-sort-test",
		NameJSON: jsonmap.JSON{"zh-CN": "display-price-sort-test"},
		IsActive: true,
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category failed: %v", err)
	}

	productA := productdomain.Product{
		CategoryID:  category.ID,
		Slug:        "product-a",
		TitleJSON:   jsonmap.JSON{"zh-CN": "product-a"},
		PriceAmount: money.FromDecimal(decimal.NewFromInt(10)),
		IsActive:    true,
	}
	productB := productdomain.Product{
		CategoryID:  category.ID,
		Slug:        "product-b",
		TitleJSON:   jsonmap.JSON{"zh-CN": "product-b"},
		PriceAmount: money.FromDecimal(decimal.NewFromInt(30)),
		IsActive:    true,
	}
	if err := db.Create(&productA).Error; err != nil {
		t.Fatalf("create product a failed: %v", err)
	}
	if err := db.Create(&productB).Error; err != nil {
		t.Fatalf("create product b failed: %v", err)
	}

	for _, sku := range []productdomain.ProductSKU{
		{ProductID: productA.ID, SKUCode: "A-HIGH", PriceAmount: money.FromDecimal(decimal.NewFromInt(100)), IsActive: true, SortOrder: 100},
		{ProductID: productA.ID, SKUCode: "A-LOW", PriceAmount: money.FromDecimal(decimal.NewFromInt(20)), IsActive: true, SortOrder: 1},
		{ProductID: productB.ID, SKUCode: "B-ONLY", PriceAmount: money.FromDecimal(decimal.NewFromInt(50)), IsActive: true},
	} {
		if err := db.Create(&sku).Error; err != nil {
			t.Fatalf("create sku %s failed: %v", sku.SKUCode, err)
		}
	}

	defaultRows, _, err := svc.Read.ListPublic("", "", "price_asc", 1, 20)
	if err != nil {
		t.Fatalf("list default display price failed: %v", err)
	}
	if len(defaultRows) != 2 || defaultRows[0].Slug != "product-b" || defaultRows[1].Slug != "product-a" {
		t.Fatalf("default display price order unexpected: %+v", defaultRows)
	}

	minSKURows, _, err := svc.Read.ListPublicForTenant(
		reseller.MainTenantContext(""),
		nil,
		"",
		"",
		"price_asc",
		productcontract.DisplayPriceStrategyMinSKU,
		1,
		20,
	)
	if err != nil {
		t.Fatalf("list min sku price failed: %v", err)
	}
	if len(minSKURows) != 2 || minSKURows[0].Slug != "product-a" || minSKURows[1].Slug != "product-b" {
		t.Fatalf("min sku price order unexpected: %+v", minSKURows)
	}
}

func TestProductServiceListPublicSortsSKUsDescending(t *testing.T) {
	svc, db := newProductServiceForTest(t)

	category := categorydomain.Category{
		Slug:     "sku-sort-test",
		NameJSON: jsonmap.JSON{"zh-CN": "sku-sort-test"},
		IsActive: true,
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category failed: %v", err)
	}

	product := productdomain.Product{
		CategoryID:  category.ID,
		Slug:        "sku-order-product",
		TitleJSON:   jsonmap.JSON{"zh-CN": "sku-order-product"},
		PriceAmount: money.FromDecimal(decimal.NewFromInt(10)),
		IsActive:    true,
		SortOrder:   0,
	}
	if err := db.Create(&product).Error; err != nil {
		t.Fatalf("create product failed: %v", err)
	}

	high := productdomain.ProductSKU{
		ProductID:      product.ID,
		SKUCode:        "HIGH",
		SpecValuesJSON: jsonmap.JSON{},
		PriceAmount:    money.FromDecimal(decimal.NewFromInt(10)),
		IsActive:       true,
		SortOrder:      100,
	}
	low := productdomain.ProductSKU{
		ProductID:      product.ID,
		SKUCode:        "LOW",
		SpecValuesJSON: jsonmap.JSON{},
		PriceAmount:    money.FromDecimal(decimal.NewFromInt(10)),
		IsActive:       true,
		SortOrder:      1,
	}
	if err := db.Create(&high).Error; err != nil {
		t.Fatalf("create high sort sku failed: %v", err)
	}
	if err := db.Create(&low).Error; err != nil {
		t.Fatalf("create low sort sku failed: %v", err)
	}

	rows, total, err := svc.Read.ListPublic("", "", "", 1, 20)
	if err != nil {
		t.Fatalf("list public products failed: %v", err)
	}
	if total != 1 || len(rows) != 1 {
		t.Fatalf("expected exactly 1 product, total=%d len=%d", total, len(rows))
	}
	if len(rows[0].SKUs) != 2 {
		t.Fatalf("expected 2 skus, got %d", len(rows[0].SKUs))
	}
	if rows[0].SKUs[0].SKUCode != "HIGH" || rows[0].SKUs[1].SKUCode != "LOW" {
		t.Fatalf("expected high sort_order sku first, got %s then %s", rows[0].SKUs[0].SKUCode, rows[0].SKUs[1].SKUCode)
	}
}

func TestProductServiceGetAdminByIDIncludesInactiveSKUs(t *testing.T) {
	svc, db := newProductServiceForTest(t)

	product := productdomain.Product{
		CategoryID:  1,
		Slug:        "admin-all-skus-product",
		TitleJSON:   jsonmap.JSON{"zh-CN": "admin-all-skus-product"},
		PriceAmount: money.FromDecimal(decimal.NewFromInt(10)),
		IsActive:    true,
	}
	if err := db.Create(&product).Error; err != nil {
		t.Fatalf("create product failed: %v", err)
	}

	activeSKU := productdomain.ProductSKU{
		ProductID:      product.ID,
		SKUCode:        "ACTIVE",
		SpecValuesJSON: jsonmap.JSON{},
		PriceAmount:    money.FromDecimal(decimal.NewFromInt(10)),
		IsActive:       true,
		SortOrder:      10,
	}
	inactiveSKU := productdomain.ProductSKU{
		ProductID:      product.ID,
		SKUCode:        "INACTIVE",
		SpecValuesJSON: jsonmap.JSON{},
		PriceAmount:    money.FromDecimal(decimal.NewFromInt(20)),
		IsActive:       false,
		SortOrder:      1,
	}
	if err := db.Create(&activeSKU).Error; err != nil {
		t.Fatalf("create active sku failed: %v", err)
	}
	if err := db.Create(&inactiveSKU).Error; err != nil {
		t.Fatalf("create inactive sku failed: %v", err)
	}
	inactiveSKU.IsActive = false
	if err := db.Save(&inactiveSKU).Error; err != nil {
		t.Fatalf("persist inactive sku failed: %v", err)
	}

	got, err := svc.Read.GetAdminByID(strconv.FormatUint(uint64(product.ID), 10))
	if err != nil {
		t.Fatalf("get admin product failed: %v", err)
	}
	if got == nil {
		t.Fatal("expected product, got nil")
	}
	if len(got.SKUs) != 2 {
		t.Fatalf("expected 2 skus for admin detail, got %d", len(got.SKUs))
	}
	if got.SKUs[0].SKUCode != "ACTIVE" || !got.SKUs[0].IsActive {
		t.Fatalf("expected first sku to be active ACTIVE, got %+v", got.SKUs[0])
	}
	if got.SKUs[1].SKUCode != "INACTIVE" || got.SKUs[1].IsActive {
		t.Fatalf("expected second sku to be inactive INACTIVE, got %+v", got.SKUs[1])
	}
}
