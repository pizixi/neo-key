package service

import (
	"errors"
	"strconv"

	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/model"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type CartService struct {
	baseService
}

func (s *CartService) Get(userID *uuid.UUID, sessionToken string) (map[string]any, error) {
	if userID != nil && sessionToken != "" {
		if err := s.mergeGuestCart(*userID, sessionToken); err != nil {
			return nil, err
		}
	}

	var items []model.CartItem
	query := s.db.Model(&model.CartItem{})
	switch {
	case userID != nil:
		query = query.Where("user_id = ?", *userID)
	case sessionToken != "":
		query = query.Where("session_token = ?", sessionToken)
	default:
		return map[string]any{"items": []any{}, "total_amount": decimal.Zero}, nil
	}
	if err := query.Find(&items).Error; err != nil {
		return nil, err
	}

	resultItems := make([]any, 0, len(items))
	total := decimal.Zero
	for _, item := range items {
		data := s.toCartItemMap(item)
		if subtotal, ok := data["subtotal"].(decimal.Decimal); ok {
			total = total.Add(subtotal)
		}
		resultItems = append(resultItems, data)
	}
	return map[string]any{"items": resultItems, "total_amount": total}, nil
}

func (s *CartService) Add(userID *uuid.UUID, sessionToken string, payload map[string]any) (string, error) {
	productID, err := asUUID(payload["product_id"])
	if err != nil {
		return sessionToken, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	specID, err := asOptionalUUID(payload["spec_id"])
	if err != nil {
		return sessionToken, common.NewError(model.ErrorBadRequest, "规格参数错误")
	}
	quantity := asInt(payload["quantity"])
	maxQuantity := s.maxPurchasePerUser()
	if quantity < 1 || quantity > maxQuantity {
		return sessionToken, common.NewErrorWithParams(model.ErrorPurchaseLimit, "购买数量无效，允许范围 1~"+strconv.Itoa(maxQuantity), map[string]any{"max": maxQuantity})
	}

	var product model.Product
	if err := s.db.Where("id = ? AND is_deleted = 0 AND is_enabled = true", productID).Take(&product).Error; err != nil {
		return sessionToken, common.NewError(model.ErrorProductNotFound, "商品不存在或已下架")
	}

	token := sessionToken
	if userID == nil && token == "" {
		token = uuid.NewString()
	}

	var existing model.CartItem
	query := s.db.Where("product_id = ?", productID)
	if specID == nil {
		query = query.Where("spec_id IS NULL")
	} else {
		query = query.Where("spec_id = ?", *specID)
	}
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	} else {
		query = query.Where("session_token = ?", token)
	}
	err = query.Take(&existing).Error
	existingQty := 0
	if err == nil {
		existingQty = existing.Quantity
	}
	totalQty := existingQty + quantity
	if totalQty > maxQuantity {
		return token, common.NewErrorWithParams(model.ErrorPurchaseLimit, "购买数量无效，允许范围 1~"+strconv.Itoa(maxQuantity), map[string]any{"max": maxQuantity})
	}

	available := s.stockAvailable(productID, specID)
	if totalQty > int(available) {
		return token, common.NewErrorWithParams(model.ErrorInsufficientStock, "该商品库存不足，最多可购买 "+strconv.FormatInt(available, 10)+" 件", map[string]any{"available": available})
	}

	if err == nil {
		existing.Quantity = totalQty
		return token, s.db.Save(&existing).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return token, err
	}

	item := model.CartItem{ProductID: productID, Quantity: quantity}
	if specID != nil {
		item.SpecID = specID
	}
	if userID != nil {
		item.UserID = userID
	} else {
		item.SessionToken = token
	}
	return token, s.db.Create(&item).Error
}

func (s *CartService) Update(userID *uuid.UUID, sessionToken string, itemID uuid.UUID, quantity int) error {
	maxQuantity := s.maxPurchasePerUser()
	if quantity < 1 || quantity > maxQuantity {
		return common.NewErrorWithParams(model.ErrorPurchaseLimit, "购买数量无效，允许范围 1~"+strconv.Itoa(maxQuantity), map[string]any{"max": maxQuantity})
	}

	var item model.CartItem
	if err := s.db.Where("id = ?", itemID).Take(&item).Error; err != nil {
		return common.NewError(model.ErrorNotFound, "购物车项不存在")
	}
	if !ownsCartItem(item, userID, sessionToken) {
		return common.NewHTTPError(model.ErrorForbidden, "无权操作此购物车项", 403)
	}

	available := s.stockAvailable(item.ProductID, item.SpecID)
	if quantity > int(available) {
		return common.NewErrorWithParams(model.ErrorInsufficientStock, "该商品库存不足，最多可购买 "+strconv.FormatInt(available, 10)+" 件", map[string]any{"available": available})
	}

	item.Quantity = quantity
	return s.db.Save(&item).Error
}

func (s *CartService) Delete(userID *uuid.UUID, sessionToken string, itemID uuid.UUID) error {
	var item model.CartItem
	if err := s.db.Where("id = ?", itemID).Take(&item).Error; err != nil {
		return common.NewError(model.ErrorNotFound, "购物车项不存在")
	}
	if !ownsCartItem(item, userID, sessionToken) {
		return common.NewHTTPError(model.ErrorForbidden, "无权操作此购物车项", 403)
	}
	return s.db.Delete(&item).Error
}

func (s *CartService) mergeGuestCart(userID uuid.UUID, sessionToken string) error {
	var guestItems []model.CartItem
	if err := s.db.Where("session_token = ?", sessionToken).Find(&guestItems).Error; err != nil {
		return err
	}
	maxQuantity := s.maxPurchasePerUser()
	for _, guestItem := range guestItems {
		var existing model.CartItem
		query := s.db.Where("user_id = ? AND product_id = ?", userID, guestItem.ProductID)
		if guestItem.SpecID == nil {
			query = query.Where("spec_id IS NULL")
		} else {
			query = query.Where("spec_id = ?", *guestItem.SpecID)
		}
		err := query.Take(&existing).Error
		if err == nil {
			existing.Quantity = minInt(existing.Quantity+guestItem.Quantity, maxQuantity)
			if err := s.db.Save(&existing).Error; err != nil {
				return err
			}
			if err := s.db.Delete(&guestItem).Error; err != nil {
				return err
			}
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		guestItem.UserID = &userID
		guestItem.SessionToken = ""
		if err := s.db.Save(&guestItem).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *CartService) toCartItemMap(item model.CartItem) map[string]any {
	var product model.Product
	_ = s.db.Where("id = ?", item.ProductID).Take(&product).Error

	unitPrice := product.BasePrice
	specName := ""
	if item.SpecID != nil {
		var spec model.ProductSpec
		if err := s.db.Where("id = ?", *item.SpecID).Take(&spec).Error; err == nil {
			specName = spec.Name
			unitPrice = spec.Price
		}
	}

	subtotal := unitPrice.Mul(decimal.NewFromInt(int64(item.Quantity)))
	return map[string]any{
		"id":              item.ID,
		"product_id":      item.ProductID,
		"spec_id":         item.SpecID,
		"product_title":   defaultString(product.Title, "未知商品"),
		"spec_name":       specName,
		"cover_url":       product.CoverURL,
		"currency":        defaultString(product.Currency, "CNY"),
		"unit_price":      unitPrice,
		"quantity":        item.Quantity,
		"subtotal":        subtotal,
		"stock_available": s.stockAvailable(item.ProductID, item.SpecID),
	}
}

func (s *CartService) maxPurchasePerUser() int {
	value := s.getConfigInt("max_purchase_per_user", 999)
	if value <= 0 || value > 999 {
		return 999
	}
	return value
}

func (s *CartService) stockAvailable(productID uuid.UUID, specID *uuid.UUID) int64 {
	query := s.db.Model(&model.CardKey{}).Where("product_id = ? AND status = ?", productID, model.CardKeyStatusAvailable)
	if specID == nil {
		query = query.Where("spec_id IS NULL")
	} else {
		query = query.Where("spec_id = ?", *specID)
	}
	var total int64
	_ = query.Count(&total).Error
	return total
}

func ownsCartItem(item model.CartItem, userID *uuid.UUID, sessionToken string) bool {
	if userID != nil && item.UserID != nil && *item.UserID == *userID {
		return true
	}
	return sessionToken != "" && sessionToken == item.SessionToken
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
