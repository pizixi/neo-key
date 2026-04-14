package service

import (
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/model"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type DeliveryService struct {
	baseService
	email *EmailService
}

func (s *DeliveryService) QueryOrders(payload map[string]any) ([]any, error) {
	orderIDSet := map[uuid.UUID]struct{}{}
	if rawIDs, ok := payload["order_ids"].([]any); ok {
		for _, rawID := range rawIDs {
			if orderID, err := uuid.Parse(asString(rawID)); err == nil {
				orderIDSet[orderID] = struct{}{}
			}
		}
	}
	if emails, ok := payload["emails"].([]any); ok && len(emails) > 0 {
		emailList := make([]string, 0, len(emails))
		for _, email := range emails {
			emailList = append(emailList, asString(email))
		}
		var emailOrders []model.Order
		if err := s.db.Where("email IN ?", emailList).Order("created_at DESC").Find(&emailOrders).Error; err != nil {
			return nil, err
		}
		for _, order := range emailOrders {
			orderIDSet[order.ID] = struct{}{}
		}
	}
	if len(orderIDSet) == 0 {
		return nil, common.NewError(model.ErrorOrderNotFound, "订单不存在")
	}

	orderIDs := make([]uuid.UUID, 0, len(orderIDSet))
	for orderID := range orderIDSet {
		orderIDs = append(orderIDs, orderID)
	}
	var orders []model.Order
	if err := s.db.Where("id IN ?", orderIDs).Find(&orders).Error; err != nil {
		return nil, err
	}
	now := time.Now()
	for _, order := range orders {
		if order.Status == model.OrderStatusPending && order.ExpiresAt != nil && order.ExpiresAt.Before(now) {
			order.Status = model.OrderStatusExpired
			_ = s.db.Save(&order).Error
		}
	}
	sort.Slice(orders, func(i, j int) bool {
		return orders[i].CreatedAt.After(orders[j].CreatedAt)
	})
	result := make([]any, 0, len(orders))
	for _, order := range orders {
		item := map[string]any{
			"id":             order.ID,
			"total_amount":   order.TotalAmount,
			"actual_amount":  order.ActualAmount,
			"status":         order.Status,
			"order_type":     order.OrderType,
			"payment_method": order.PaymentMethod,
			"created_at":     order.CreatedAt,
		}
		if strings.HasPrefix(order.PaymentMethod, "usdt_") {
			if order.UsdtTxID != nil {
				item["usdt_tx_id"] = stringValue(order.UsdtTxID)
			}
			var reviews []model.UnmatchedTransaction
			_ = s.db.Where("order_id = ?", order.ID).Find(&reviews).Error
			sort.Slice(reviews, func(i, j int) bool { return reviews[i].SubmittedAt.After(reviews[j].SubmittedAt) })
			if len(reviews) > 0 {
				item["txid_review_status"] = reviews[0].Status
				item["txid_review_reason"] = reviews[0].VerifyReason
			}
		}
		result = append(result, item)
	}
	return result, nil
}

func (s *DeliveryService) DeliverOrders(payload map[string]any) ([]any, error) {
	rawIDs, ok := payload["order_ids"].([]any)
	if !ok || len(rawIDs) == 0 {
		return nil, common.NewError(model.ErrorOrderNotFound, "订单不存在")
	}
	result := make([]any, 0, len(rawIDs))
	for _, rawID := range rawIDs {
		orderID, err := uuid.Parse(asString(rawID))
		if err != nil {
			return nil, common.NewError(model.ErrorBadRequest, "订单参数错误")
		}
		item, err := s.deliverOne(orderID)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, nil
}

func (s *DeliveryService) ExportCardKeys(orderID uuid.UUID) (string, error) {
	var order model.Order
	if err := s.db.Where("id = ?", orderID).Take(&order).Error; err != nil {
		return "", common.NewError(model.ErrorOrderNotFound, "订单不存在")
	}
	if order.Status != model.OrderStatusDelivered {
		return "", common.NewError(model.ErrorOrderNotPaid, "订单未发货")
	}
	var items []model.OrderItem
	var keys []model.CardKey
	_ = s.db.Where("order_id = ?", orderID).Find(&items).Error
	_ = s.db.Where("order_id = ?", orderID).Find(&keys).Error
	itemMap := map[uuid.UUID]model.OrderItem{}
	for _, item := range items {
		itemMap[item.ID] = item
	}
	groups := map[uuid.UUID][]string{}
	for _, key := range keys {
		if key.OrderItemID != nil {
			groups[*key.OrderItemID] = append(groups[*key.OrderItemID], key.Content)
		}
	}
	var builder strings.Builder
	builder.WriteString("订单号: " + orderID.String() + "\n")
	builder.WriteString(strings.Repeat("=", 40) + "\n\n")
	for orderItemID, cardKeys := range groups {
		item, ok := itemMap[orderItemID]
		if !ok {
			continue
		}
		builder.WriteString("商品: " + item.ProductTitle)
		if item.SpecName != "" {
			builder.WriteString(" [" + item.SpecName + "]")
		}
		builder.WriteString("\n")
		for _, key := range cardKeys {
			builder.WriteString(key + "\n")
		}
		builder.WriteString("\n")
	}
	return builder.String(), nil
}

func (s *DeliveryService) deliverOne(orderID uuid.UUID) (map[string]any, error) {
	var result map[string]any
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var order model.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", orderID).Take(&order).Error; err != nil {
			return common.NewError(model.ErrorOrderNotFound, "订单不存在")
		}
		result = map[string]any{"order_id": orderID}

		switch order.Status {
		case model.OrderStatusDelivered:
			result["status"] = model.OrderStatusDelivered
			result["groups"] = s.buildGroups(tx, orderID)
			return nil
		case model.OrderStatusPending:
			result["status"] = model.OrderStatusPending
			result["groups"] = []any{}
			return nil
		case model.OrderStatusExpired:
			result["status"] = model.OrderStatusExpired
			result["groups"] = []any{}
			return nil
		}

		var items []model.OrderItem
		if err := tx.Where("order_id = ?", orderID).Find(&items).Error; err != nil {
			return err
		}
		for _, item := range items {
			if item.Quantity <= 0 {
				order.Status = model.OrderStatusExpired
				_ = tx.Save(&order).Error
				result["status"] = model.OrderStatusExpired
				result["groups"] = []any{}
				return nil
			}
			keys, err := s.lockAvailableCardKeys(tx, item.ProductID, item.SpecID, item.Quantity)
			if err != nil {
				result["status"] = model.OrderStatusPaid
				result["groups"] = []any{}
				return nil
			}
			now := time.Now()
			for _, key := range keys {
				key.Status = model.CardKeyStatusSold
				key.OrderID = &order.ID
				key.OrderItemID = &item.ID
				key.SoldAt = &now
				if err := tx.Save(&key).Error; err != nil {
					return err
				}
			}
		}
		now := time.Now()
		order.Status = model.OrderStatusDelivered
		order.DeliveredAt = &now
		if err := tx.Save(&order).Error; err != nil {
			return err
		}
		if err := s.awardPoints(tx, order); err != nil {
			return err
		}
		result["status"] = model.OrderStatusDelivered
		result["groups"] = s.buildGroups(tx, orderID)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if result["status"] == model.OrderStatusDelivered && s.email != nil {
		go s.email.SendDelivery(orderID)
	}
	return result, nil
}

func (s *DeliveryService) lockAvailableCardKeys(tx *gorm.DB, productID uuid.UUID, specID *uuid.UUID, count int) ([]model.CardKey, error) {
	query := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).Where("product_id = ? AND status = ?", productID, model.CardKeyStatusAvailable)
	if specID == nil {
		query = query.Where("spec_id IS NULL")
	} else {
		query = query.Where("spec_id = ?", *specID)
	}
	var keys []model.CardKey
	if err := query.Order("created_at ASC").Limit(count).Find(&keys).Error; err != nil {
		return nil, err
	}
	if len(keys) < count {
		return nil, common.NewError(model.ErrorOrderOutOfStock, "缺货补货中，请联系客服")
	}
	return keys, nil
}

func (s *DeliveryService) buildGroups(tx *gorm.DB, orderID uuid.UUID) []any {
	var items []model.OrderItem
	var keys []model.CardKey
	_ = tx.Where("order_id = ?", orderID).Find(&items).Error
	_ = tx.Where("order_id = ?", orderID).Find(&keys).Error
	itemMap := map[uuid.UUID]model.OrderItem{}
	for _, item := range items {
		itemMap[item.ID] = item
	}
	groupMap := map[uuid.UUID][]string{}
	for _, key := range keys {
		if key.OrderItemID != nil {
			groupMap[*key.OrderItemID] = append(groupMap[*key.OrderItemID], key.Content)
		}
	}
	result := make([]any, 0, len(groupMap))
	for itemID, cardKeys := range groupMap {
		item, ok := itemMap[itemID]
		if !ok {
			continue
		}
		result = append(result, map[string]any{
			"product_title": item.ProductTitle,
			"spec_name":     item.SpecName,
			"card_keys":     cardKeys,
		})
	}
	return result
}

func (s *DeliveryService) awardPoints(tx *gorm.DB, order model.Order) error {
	if order.UserID == nil || !s.getConfigBool("points_enabled", false) {
		return nil
	}
	rate := s.getConfigInt("points_rate", 0)
	if rate <= 0 {
		return nil
	}
	pointsEarned := int(order.ActualAmount.Mul(decimal.NewFromInt(int64(rate))).Floor().IntPart())
	if pointsEarned <= 0 {
		return nil
	}
	var user model.User
	if err := tx.Where("id = ?", *order.UserID).Take(&user).Error; err != nil {
		return nil
	}
	user.Points += pointsEarned
	if err := tx.Save(&user).Error; err != nil {
		return err
	}
	logEntry := model.PointsLog{
		UserID:       user.ID,
		ChangeAmount: pointsEarned,
		BalanceAfter: user.Points,
		Reason:       "购物奖励积分",
		OrderID:      &order.ID,
	}
	return tx.Create(&logEntry).Error
}
