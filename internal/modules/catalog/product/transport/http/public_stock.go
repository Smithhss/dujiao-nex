package producthttp

import (
	"strings"

	mappingdomain "github.com/dujiao-next/internal/modules/catalog/mapping/domain"

	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"

	"github.com/dujiao-next/internal/constants"
	domaincatalog "github.com/dujiao-next/internal/modules/catalog"
)

func (h *PublicHandler) decorateProductStock(product *productdomain.Product, item *publicProductView) {
	if product == nil || item == nil {
		return
	}

	stockStatus := constants.ProductStockStatusInStock
	manualAvailable := 0

	item.ManualStockAvailable = manualAvailable
	item.AutoStockTotal = 0
	item.AutoStockLocked = 0
	item.AutoStockSold = 0
	item.AutoStockAvailable = 0
	item.StockStatus = stockStatus
	item.IsSoldOut = false

	fulfillmentType := strings.TrimSpace(product.FulfillmentType)
	if fulfillmentType == "" {
		fulfillmentType = constants.FulfillmentTypeManual
	}

	// upstream 类型：根据 SKU 映射中的上游库存判断
	if fulfillmentType == constants.FulfillmentTypeUpstream {
		h.decorateUpstreamStock(product, item)
		return
	}

	if fulfillmentType == constants.FulfillmentTypeManual {
		hasActiveSKU := false
		hasUnlimitedSKU := false
		skuRemaining := 0
		for _, sku := range product.SKUs {
			if !sku.IsActive {
				continue
			}
			hasActiveSKU = true
			if sku.ManualStockTotal == constants.ManualStockUnlimited {
				hasUnlimitedSKU = true
				continue
			}
			if sku.ManualStockTotal > 0 {
				skuRemaining += sku.ManualStockTotal
			}
		}
		if hasActiveSKU {
			if hasUnlimitedSKU {
				item.ManualStockAvailable = constants.ManualStockUnlimited
				item.StockStatus = constants.ProductStockStatusUnlimited
				item.IsSoldOut = false
				return
			}
			manualAvailable = skuRemaining
		} else if product.ManualStockTotal == constants.ManualStockUnlimited {
			item.ManualStockAvailable = constants.ManualStockUnlimited
			item.StockStatus = constants.ProductStockStatusUnlimited
			item.IsSoldOut = false
			return
		} else {
			manualAvailable = product.ManualStockTotal
			if manualAvailable < 0 {
				manualAvailable = 0
			}
		}
		item.ManualStockAvailable = manualAvailable
		item.StockStatus = domaincatalog.StorefrontStockPolicy().Status(int64(manualAvailable))
		item.IsSoldOut = item.StockStatus == constants.ProductStockStatusOutOfStock
		return
	}

	autoAvailable := int64(0)
	autoTotal := int64(0)
	autoLocked := int64(0)
	autoSold := int64(0)
	for _, sku := range product.SKUs {
		if !sku.IsActive {
			continue
		}
		autoAvailable += sku.AutoStockAvailable
		autoTotal += sku.AutoStockTotal
		autoLocked += sku.AutoStockLocked
		autoSold += sku.AutoStockSold
	}
	item.AutoStockAvailable = autoAvailable
	item.AutoStockTotal = autoTotal
	item.AutoStockLocked = autoLocked
	item.AutoStockSold = autoSold

	item.StockStatus = domaincatalog.StorefrontStockPolicy().Status(autoAvailable)
	item.IsSoldOut = item.StockStatus == constants.ProductStockStatusOutOfStock
}

// decorateUpstreamStock 根据 SKU 映射的上游库存信息填充商品及 SKU 级库存状态
func (h *PublicHandler) decorateUpstreamStock(product *productdomain.Product, item *publicProductView) {
	// 通过本地商品 ID 查找所有 product mapping
	mappings, err := h.mappings.ListByLocalProductID(product.ID)
	if err != nil || len(mappings) == 0 {
		// 没有映射记录，降级为显示有库存（避免误售罄）
		item.Product.FulfillmentType = constants.FulfillmentTypeManual
		item.StockStatus = constants.ProductStockStatusInStock
		item.IsSoldOut = false
		return
	}

	skuMappingsByProduct := make(map[uint][]mappingdomain.SKUMapping, len(mappings))
	skuMappingLookups := 0
	for i := range mappings {
		skuMappings, listErr := h.skuMappings.ListByProductMapping(mappings[i].ID)
		if listErr == nil {
			skuMappingLookups++
			skuMappingsByProduct[mappings[i].ID] = skuMappings
		}
	}
	if skuMappingLookups == 0 {
		// 数据库读取失败时 fail-open，避免把整页商品误判为售罄。
		item.Product.FulfillmentType = constants.FulfillmentTypeManual
		item.StockStatus = constants.ProductStockStatusInStock
		item.IsSoldOut = false
		return
	}

	allSKUMappings := make([]mappingdomain.SKUMapping, 0)
	for _, skuMappings := range skuMappingsByProduct {
		allSKUMappings = append(allSKUMappings, skuMappings...)
	}

	displayMapping := mappingdomain.PickDisplayMapping(mappings, allSKUMappings)
	if displayMapping == nil {
		// 有映射但没有任何可用来源：明确显示售罄，而不是走“无映射”降级。
		item.Product.FulfillmentType = mappings[0].EffectiveFulfillmentType()
		item.StockStatus = constants.ProductStockStatusOutOfStock
		item.IsSoldOut = true
		return
	}
	displayType := displayMapping.EffectiveFulfillmentType()
	item.Product.FulfillmentType = displayType

	// 填充每个 SKU 的上游库存，同时汇总商品级状态
	hasUnlimited := false
	totalStock := 0
	hasActiveMapping := false

	for i := range item.Product.SKUs {
		sku := &item.Product.SKUs[i]
		stock, available := mappingdomain.BestAvailableSKUStock(sku.ID, mappings, allSKUMappings)
		if !available {
			sku.UpstreamStock = 0
			continue
		}
		hasActiveMapping = true
		sku.UpstreamStock = stock

		// 根据展示类型填充对应的库存字段，让前端详情页的库存判断逻辑正确工作
		if displayType == constants.FulfillmentTypeAuto {
			if stock == -1 {
				sku.AutoStockAvailable = -1 // 前端对 auto 类型 -1 不做特殊处理，但总量为负时不限购
			} else {
				sku.AutoStockAvailable = int64(stock)
			}
		} else {
			if stock == -1 {
				sku.ManualStockTotal = constants.ManualStockUnlimited
			} else {
				sku.ManualStockTotal = stock
			}
		}

		if stock == -1 {
			hasUnlimited = true
		} else {
			totalStock += stock
		}
	}

	if !hasActiveMapping {
		item.StockStatus = constants.ProductStockStatusOutOfStock
		item.IsSoldOut = true
		return
	}

	if hasUnlimited {
		if displayType == constants.FulfillmentTypeAuto {
			item.AutoStockAvailable = -1
		} else {
			item.ManualStockAvailable = constants.ManualStockUnlimited
		}
		item.StockStatus = constants.ProductStockStatusUnlimited
		item.IsSoldOut = false
		return
	}

	if displayType == constants.FulfillmentTypeAuto {
		item.AutoStockAvailable = int64(totalStock)
	} else {
		item.ManualStockAvailable = totalStock
	}

	item.StockStatus = domaincatalog.StorefrontStockPolicy().Status(int64(totalStock))
	item.IsSoldOut = item.StockStatus == constants.ProductStockStatusOutOfStock
}
