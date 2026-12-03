package application

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/logger"
	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"

	"github.com/google/uuid"
)

type fulfillmentCandidate struct {
	ProductMappingID uint
	ConnectionID     uint
	UpstreamSKUID    uint
	Priority         int
	UpstreamStock    int
}

// CreateForOrder 为已支付订单创建采购单（上游交付类型）
func (s *Service) CreateForOrder(orderID uint) error {
	order, err := s.orderRepo.GetByID(orderID)
	if err != nil {
		return fmt.Errorf("load order: %w", err)
	}
	if order == nil {
		return procurementcontract.ErrOrderNotFound
	}

	// 父订单有子订单：遍历子订单。单个子订单失败不能挡住其余子订单的采购。
	if order.ParentID == nil && len(order.Children) > 0 {
		var errs []error
		for i := range order.Children {
			child := &order.Children[i]
			if !s.hasUpstreamItems(child) {
				continue
			}
			if err := s.createProcurementForSingleOrder(child); err != nil && !errors.Is(err, procurementcontract.ErrExists) {
				logger.Warnw("procurement_create_child_failed",
					"parent_order_id", orderID,
					"child_order_id", child.ID,
					"error", err,
				)
				errs = append(errs, err)
			}
		}
		return errors.Join(errs...)
	}

	// 单订单
	if !s.hasUpstreamItems(order) {
		return nil
	}
	return s.createProcurementForSingleOrder(order)
}

// createProcurementForSingleOrder 为单个订单创建采购单
func (s *Service) createProcurementForSingleOrder(order *procurementdomain.LocalOrder) error {
	// 检查是否已存在
	existing, err := s.procRepo.GetByLocalOrderID(order.ID)
	if err != nil {
		return fmt.Errorf("check existing procurement: %w", err)
	}
	if existing != nil {
		return procurementcontract.ErrExists
	}

	if len(order.Items) == 0 {
		return fmt.Errorf("order %d has no items", order.ID)
	}
	item := order.Items[0]

	candidates, err := s.loadFulfillmentCandidates(item.ProductID, item.SKUID)
	if err != nil {
		return fmt.Errorf("lookup fulfillment candidates: %w", err)
	}
	candidate, found := selectFulfillmentCandidate(candidates, item.Quantity)
	if !found {
		// 兼容尚未建立 SKU 映射的历史数据，提交阶段会给出明确错误。
		connectionID, legacyFound, lookupErr := s.mappingRepo.FindConnectionID(item.ProductID)
		if lookupErr != nil {
			return fmt.Errorf("lookup product mapping: %w", lookupErr)
		}
		if !legacyFound {
			return fmt.Errorf("no product mapping for product %d", item.ProductID)
		}
		candidate = fulfillmentCandidate{ConnectionID: connectionID}
	}

	procOrder := &procurementdomain.Order{
		ConnectionID:    candidate.ConnectionID,
		LocalOrderID:    order.ID,
		LocalOrderNo:    order.OrderNo,
		Status:          "pending",
		LocalSellAmount: order.TotalAmount,
		Currency:        order.Currency,
		TraceID:         uuid.NewString(),
	}

	if err := s.procRepo.Create(procOrder); err != nil {
		return fmt.Errorf("create procurement order: %w", err)
	}

	logger.Infow("procurement_order_created",
		"procurement_order_id", procOrder.ID,
		"local_order_id", order.ID,
		"connection_id", candidate.ConnectionID,
		"product_mapping_id", candidate.ProductMappingID,
	)

	// 入队提交任务
	if s.queue != nil {
		if err := s.queue.EnqueueSubmit(procOrder.ID, 0); err != nil {
			logger.Warnw("procurement_enqueue_submit_failed",
				"procurement_order_id", procOrder.ID,
				"error", err,
			)
		}
	}

	return nil
}

func (s *Service) loadFulfillmentCandidates(productID, skuID uint) ([]fulfillmentCandidate, error) {
	if productID == 0 || skuID == 0 {
		return nil, nil
	}
	mappings, err := s.mappingRepo.ListByLocalProductID(productID)
	if err != nil {
		return nil, err
	}
	skuMappings, err := s.skuMapRepo.ListByLocalSKUID(skuID)
	if err != nil {
		return nil, err
	}

	upstreamSKUByMappingID := make(map[uint]uint, len(skuMappings))
	stockByMappingID := make(map[uint]int, len(skuMappings))
	for _, skuMapping := range skuMappings {
		if !skuMapping.UpstreamIsActive {
			continue
		}
		upstreamSKUByMappingID[skuMapping.ProductMappingID] = skuMapping.UpstreamSKUID
		stockByMappingID[skuMapping.ProductMappingID] = skuMapping.UpstreamStock
	}

	candidates := make([]fulfillmentCandidate, 0, len(mappings))
	for _, mapping := range mappings {
		if !mapping.IsDeliverable() {
			continue
		}
		upstreamSKUID, ok := upstreamSKUByMappingID[mapping.ID]
		if !ok {
			continue
		}
		candidates = append(candidates, fulfillmentCandidate{
			ProductMappingID: mapping.ID,
			ConnectionID:     mapping.ConnectionID,
			UpstreamSKUID:    upstreamSKUID,
			Priority:         mapping.Priority,
			UpstreamStock:    stockByMappingID[mapping.ID],
		})
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].Priority == candidates[j].Priority {
			return candidates[i].ProductMappingID < candidates[j].ProductMappingID
		}
		return candidates[i].Priority < candidates[j].Priority
	})
	return candidates, nil
}

func selectFulfillmentCandidate(candidates []fulfillmentCandidate, quantity int) (fulfillmentCandidate, bool) {
	if len(candidates) == 0 {
		return fulfillmentCandidate{}, false
	}
	for _, candidate := range candidates {
		if candidate.UpstreamStock < 0 || candidate.UpstreamStock >= quantity {
			return candidate, true
		}
	}
	best := candidates[0]
	for _, candidate := range candidates[1:] {
		if candidate.UpstreamStock > best.UpstreamStock {
			best = candidate
		}
	}
	return best, true
}

// hasUpstreamItems 检查订单是否包含上游交付类型的商品
func (s *Service) hasUpstreamItems(order *procurementdomain.LocalOrder) bool {
	for _, item := range order.Items {
		if strings.TrimSpace(item.FulfillmentType) == constants.FulfillmentTypeUpstream {
			return true
		}
	}
	return false
}
