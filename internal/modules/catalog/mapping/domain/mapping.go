package domain

import (
	"time"

	"github.com/dujiao-next/internal/constants"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"
	"github.com/dujiao-next/internal/shared/money"
)

// 上游商品状态枚举（Mapping.UpstreamStatus）
const (
	UpstreamStatusActive   = "active"   // 正常在售
	UpstreamStatusInactive = "inactive" // 上游已下架，但商品仍存在
	UpstreamStatusDeleted  = "deleted"  // 上游已删除（软删），不再存在
)

// Mapping 表示一个本地商品与上游商品之间的映射。
type Mapping struct {
	ID                      uint       `gorm:"primarykey" json:"id"`
	ConnectionID            uint       `gorm:"index;not null" json:"connection_id"`
	LocalProductID          uint       `gorm:"index:idx_product_mappings_local_product;not null" json:"local_product_id"`
	Priority                int        `gorm:"not null;default:100;index" json:"priority"` // 数值越小优先级越高
	UpstreamProductID       uint       `gorm:"not null" json:"upstream_product_id"`
	UpstreamCategoryID      uint       `gorm:"not null;default:0" json:"upstream_category_id"`                              // 上游分类 ID，用于按分类加价；0 表示未知或上游未分类
	UpstreamFulfillmentType string     `gorm:"type:varchar(20);not null;default:'manual'" json:"upstream_fulfillment_type"` // 上游原始交付类型（auto/manual）
	UpstreamStatus          string     `gorm:"type:varchar(16);not null;default:'active';index" json:"upstream_status"`     // 上游商品状态：active/inactive/deleted
	IsActive                bool       `gorm:"not null;default:true" json:"is_active"`
	LastSyncedAt            *time.Time `json:"last_synced_at,omitempty"`
	CreatedAt               time.Time  `gorm:"index" json:"created_at"`
	UpdatedAt               time.Time  `gorm:"index" json:"updated_at"`
	DeletedAt               *time.Time `gorm:"index" json:"-"`

	Connection *siteconnectiondomain.Connection `gorm:"foreignKey:ConnectionID" json:"connection,omitempty"`
	Product    *productdomain.Product           `gorm:"foreignKey:LocalProductID" json:"product,omitempty"`
}

// TableName 指定表名
func (Mapping) TableName() string {
	return "product_mappings"
}

// IsDeliverable reports whether this source is enabled, sellable and served by
// an active site connection. A nil Connection means the caller did not preload it.
func (m Mapping) IsDeliverable() bool {
	if !m.IsActive {
		return false
	}
	if m.UpstreamStatus != "" && m.UpstreamStatus != UpstreamStatusActive {
		return false
	}
	return m.Connection == nil || m.Connection.Status == constants.ConnectionStatusActive
}

// EffectiveFulfillmentType maps unsupported upstream delivery types to manual.
func (m Mapping) EffectiveFulfillmentType() string {
	if m.UpstreamFulfillmentType == constants.FulfillmentTypeAuto {
		return constants.FulfillmentTypeAuto
	}
	return constants.FulfillmentTypeManual
}

// PickDisplayMapping selects the preferred source that has at least one active
// SKU. It falls back to the preferred deliverable source when no SKU is active.
func PickDisplayMapping(mappings []Mapping, skuMappings []SKUMapping) *Mapping {
	activeMappings := make(map[uint]bool, len(skuMappings))
	for _, skuMapping := range skuMappings {
		if skuMapping.UpstreamIsActive {
			activeMappings[skuMapping.ProductMappingID] = true
		}
	}

	var preferredActive *Mapping
	var preferredAny *Mapping
	for i := range mappings {
		mapping := &mappings[i]
		if !mapping.IsDeliverable() {
			continue
		}
		if preferredAny == nil || mappingComesBefore(mapping, preferredAny) {
			preferredAny = mapping
		}
		if activeMappings[mapping.ID] && (preferredActive == nil || mappingComesBefore(mapping, preferredActive)) {
			preferredActive = mapping
		}
	}
	if preferredActive != nil {
		return preferredActive
	}
	return preferredAny
}

// BestAvailableSKUStock returns the largest stock that a single deliverable
// source can fulfill for the local SKU. Stocks are not summed across sources.
// A negative result means unlimited stock.
func BestAvailableSKUStock(localSKUID uint, mappings []Mapping, skuMappings []SKUMapping) (stock int, available bool) {
	deliverable := make(map[uint]bool, len(mappings))
	for _, mapping := range mappings {
		deliverable[mapping.ID] = mapping.IsDeliverable()
	}

	for _, skuMapping := range skuMappings {
		if skuMapping.LocalSKUID != localSKUID ||
			!skuMapping.UpstreamIsActive ||
			!deliverable[skuMapping.ProductMappingID] {
			continue
		}
		if !available || skuMapping.UpstreamStock < 0 {
			stock = skuMapping.UpstreamStock
			available = true
			if stock < 0 {
				return -1, true
			}
			continue
		}
		if skuMapping.UpstreamStock > stock {
			stock = skuMapping.UpstreamStock
		}
	}
	return stock, available
}

func mappingComesBefore(a, b *Mapping) bool {
	if a.Priority != b.Priority {
		return a.Priority < b.Priority
	}
	return a.ID < b.ID
}

// SKUMapping SKU 映射表
type SKUMapping struct {
	ID               uint         `gorm:"primarykey" json:"id"`
	ProductMappingID uint         `gorm:"index;not null" json:"product_mapping_id"`
	LocalSKUID       uint         `gorm:"column:local_sku_id;index;not null" json:"local_sku_id"`
	UpstreamSKUID    uint         `gorm:"column:upstream_sku_id;not null" json:"upstream_sku_id"`
	UpstreamPrice    money.Amount `gorm:"type:decimal(20,2);not null;default:0" json:"upstream_price"`
	UpstreamStock    int          `gorm:"not null;default:0" json:"upstream_stock"`
	UpstreamIsActive bool         `gorm:"not null;default:true" json:"upstream_is_active"`
	StockSyncedAt    *time.Time   `json:"stock_synced_at,omitempty"`
	CreatedAt        time.Time    `gorm:"index" json:"created_at"`
	UpdatedAt        time.Time    `gorm:"index" json:"updated_at"`
	DeletedAt        *time.Time   `gorm:"index" json:"-"`
}

// TableName 指定表名
func (SKUMapping) TableName() string {
	return "sku_mappings"
}
