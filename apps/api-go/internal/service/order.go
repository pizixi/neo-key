package service

import (
	"context"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/model"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type OrderService struct {
	baseService
	payment *PaymentService
	product *ProductService
}

func (s *OrderService) CreateDirect(payload map[string]any, userID *uuid.UUID, clientIP, sessionToken string) (map[string]any, error) {
	device := asString(payload["device"])
	idempotencyKey := asString(payload["idempotency_key"])
	if idempotencyKey != "" {
		var existing model.Order
		if err := s.db.Where("idempotency_key = ?", idempotencyKey).Take(&existing).Error; err == nil {
			if sameOrderOwner(existing, userID, sessionToken) {
				return s.buildOrderResult(existing, device)
			}
			idempotencyKey = ""
		}
	}

	productID, err := asUUID(payload["product_id"])
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	specID, err := asOptionalUUID(payload["spec_id"])
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "规格参数错误")
	}
	quantity := asInt(payload["quantity"])
	email := asString(payload["email"])
	maxQuantity := s.maxPurchasePerUser()
	if quantity < 1 || quantity > maxQuantity {
		return nil, common.NewErrorWithParams(model.ErrorPurchaseLimit, "购买数量无效，允许范围 1~"+strconv.Itoa(maxQuantity), map[string]any{"max": maxQuantity})
	}
	if err := s.checkPendingOrderLimits(userID, clientIP, email); err != nil {
		return nil, err
	}
	paymentMethod := asString(payload["payment_method"])
	if err := s.validatePaymentMethod(paymentMethod); err != nil {
		return nil, err
	}

	var product model.Product
	if err := s.db.Where("id = ? AND is_deleted = 0 AND is_enabled = true", productID).Take(&product).Error; err != nil {
		return nil, common.NewError(model.ErrorProductNotFound, "商品不存在或已下架")
	}
	if err := s.product.ValidateSpecConsistency(product, specID); err != nil {
		return nil, err
	}

	available := s.product.stockAvailable(productID, specID)
	if available < int64(quantity) {
		return nil, common.NewErrorWithParams(model.ErrorInsufficientStock, "库存不足", map[string]any{"available": available})
	}

	unitPrice, err := s.product.UnitPrice(product, specID, quantity)
	if err != nil {
		return nil, err
	}
	totalAmount := unitPrice.Mul(decimal.NewFromInt(int64(quantity)))
	if totalAmount.Cmp(decimal.Zero) <= 0 {
		return nil, common.NewError(model.ErrorBadRequest, "订单金额异常，请联系客服")
	}
	expireMinutes := s.getConfigInt("order_expire_minutes", 15)

	var order model.Order
	err = s.db.Transaction(func(tx *gorm.DB) error {
		expiresAt := time.Now().Add(time.Duration(expireMinutes) * time.Minute)
		order = model.Order{
			UserID:         userID,
			Email:          email,
			TotalAmount:    totalAmount,
			ActualAmount:   totalAmount,
			Status:         model.OrderStatusPending,
			OrderType:      model.OrderTypeDirect,
			PaymentMethod:  paymentMethod,
			ExpiresAt:      &expiresAt,
			IdempotencyKey: nullableString(idempotencyKey),
			ClientIP:       clientIP,
			SessionToken:   sessionToken,
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		specName := ""
		if specID != nil {
			var spec model.ProductSpec
			if err := tx.Where("id = ?", *specID).Take(&spec).Error; err == nil {
				specName = spec.Name
			}
		}
		item := model.OrderItem{
			OrderID:      order.ID,
			ProductID:    productID,
			ProductTitle: product.Title,
			SpecID:       specID,
			SpecName:     specName,
			Quantity:     quantity,
			UnitPrice:    unitPrice,
			Subtotal:     totalAmount,
		}
		return tx.Create(&item).Error
	})
	if err != nil {
		return nil, err
	}
	return s.buildOrderResult(order, device)
}

func (s *OrderService) CreateFromCart(payload map[string]any, userID *uuid.UUID, clientIP, sessionToken string) (map[string]any, error) {
	device := asString(payload["device"])
	idempotencyKey := asString(payload["idempotency_key"])
	if idempotencyKey != "" {
		var existing model.Order
		if err := s.db.Where("idempotency_key = ?", idempotencyKey).Take(&existing).Error; err == nil {
			if sameOrderOwner(existing, userID, sessionToken) {
				return s.buildOrderResult(existing, device)
			}
			idempotencyKey = ""
		}
	}

	email := asString(payload["email"])
	if err := s.checkPendingOrderLimits(userID, clientIP, email); err != nil {
		return nil, err
	}
	paymentMethod := asString(payload["payment_method"])
	if err := s.validatePaymentMethod(paymentMethod); err != nil {
		return nil, err
	}

	var cartItems []model.CartItem
	query := s.db.Model(&model.CartItem{})
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	} else if sessionToken != "" {
		query = query.Where("session_token = ?", sessionToken)
	}
	if err := query.Find(&cartItems).Error; err != nil {
		return nil, err
	}
	if len(cartItems) == 0 {
		return nil, common.NewError(model.ErrorCartEmpty, "购物车为空")
	}

	maxQuantity := s.maxPurchasePerUser()
	for _, item := range cartItems {
		if item.Quantity < 1 || item.Quantity > maxQuantity {
			return nil, common.NewErrorWithParams(model.ErrorPurchaseLimit, "购买数量无效，允许范围 1~"+strconv.Itoa(maxQuantity), map[string]any{"max": maxQuantity})
		}
	}
	expireMinutes := s.getConfigInt("order_expire_minutes", 15)

	var order model.Order
	err := s.db.Transaction(func(tx *gorm.DB) error {
		expiresAt := time.Now().Add(time.Duration(expireMinutes) * time.Minute)
		order = model.Order{
			UserID:         userID,
			Email:          email,
			Status:         model.OrderStatusPending,
			OrderType:      model.OrderTypeCart,
			PaymentMethod:  paymentMethod,
			ExpiresAt:      &expiresAt,
			IdempotencyKey: nullableString(idempotencyKey),
			ClientIP:       clientIP,
			SessionToken:   sessionToken,
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		totalAmount := decimal.Zero
		for _, cartItem := range cartItems {
			if cartItem.Quantity < 1 {
				return common.NewError(model.ErrorBadRequest, "购物车包含无效数量，请刷新购物车后重试")
			}
			var product model.Product
			if err := tx.Where("id = ? AND is_deleted = 0 AND is_enabled = true", cartItem.ProductID).Take(&product).Error; err != nil {
				return common.NewError(model.ErrorProductNotFound, "商品不存在或已下架")
			}
			if err := s.product.ValidateSpecConsistency(product, cartItem.SpecID); err != nil {
				return err
			}
			available := s.product.stockAvailable(cartItem.ProductID, cartItem.SpecID)
			if available < int64(cartItem.Quantity) {
				return common.NewErrorWithParams(model.ErrorInsufficientStock, "商品「"+product.Title+"」库存不足", map[string]any{"available": available, "title": product.Title})
			}
			unitPrice, err := s.product.UnitPrice(product, cartItem.SpecID, cartItem.Quantity)
			if err != nil {
				return err
			}
			subtotal := unitPrice.Mul(decimal.NewFromInt(int64(cartItem.Quantity)))
			totalAmount = totalAmount.Add(subtotal)
			specName := ""
			if cartItem.SpecID != nil {
				var spec model.ProductSpec
				if err := tx.Where("id = ?", *cartItem.SpecID).Take(&spec).Error; err == nil {
					specName = spec.Name
				}
			}
			orderItem := model.OrderItem{
				OrderID:      order.ID,
				ProductID:    cartItem.ProductID,
				ProductTitle: product.Title,
				SpecID:       cartItem.SpecID,
				SpecName:     specName,
				Quantity:     cartItem.Quantity,
				UnitPrice:    unitPrice,
				Subtotal:     subtotal,
			}
			if err := tx.Create(&orderItem).Error; err != nil {
				return err
			}
		}
		if totalAmount.Cmp(decimal.Zero) <= 0 {
			return common.NewError(model.ErrorBadRequest, "订单金额异常，请联系客服")
		}
		order.TotalAmount = totalAmount
		order.ActualAmount = totalAmount
		if err := tx.Save(&order).Error; err != nil {
			return err
		}
		for _, cartItem := range cartItems {
			if err := tx.Delete(&cartItem).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.buildOrderResult(order, device)
}

func (s *OrderService) GetStatus(orderID uuid.UUID) (map[string]any, error) {
	var order model.Order
	if err := s.db.Where("id = ?", orderID).Take(&order).Error; err != nil {
		return nil, common.NewError(model.ErrorOrderNotFound, "订单不存在")
	}
	if order.Status == model.OrderStatusPending && order.ExpiresAt != nil && order.ExpiresAt.Before(time.Now()) {
		order.Status = model.OrderStatusExpired
		_ = s.db.Save(&order).Error
	}
	remaining := int64(0)
	if order.Status == model.OrderStatusPending && order.ExpiresAt != nil {
		remaining = int64(time.Until(*order.ExpiresAt).Seconds())
		if remaining < 0 {
			remaining = 0
		}
	}
	result := map[string]any{
		"order_id":          order.ID,
		"status":            order.Status,
		"expires_at":        order.ExpiresAt,
		"remaining_seconds": remaining,
	}
	if order.Status == model.OrderStatusPending {
		effectiveURL := order.QrcodeURL
		if effectiveURL == "" {
			effectiveURL = order.PaymentURL
		}
		if effectiveURL != "" {
			result["payment_url"] = effectiveURL
		}
	}
	return result, nil
}

func (s *OrderService) RefreshStatus(orderID uuid.UUID) (map[string]any, error) {
	return s.GetStatus(orderID)
}

func (s *OrderService) ExpireOrders() error {
	return s.db.Model(&model.Order{}).Where("status = ? AND expires_at < ?", model.OrderStatusPending, time.Now()).Update("status", model.OrderStatusExpired).Error
}

func (s *OrderService) StartExpireLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := s.ExpireOrders(); err != nil {
					logWarn("expire orders failed: %v", err)
				}
			}
		}
	}()
}

func (s *OrderService) buildOrderResult(order model.Order, device string) (map[string]any, error) {
	var items []model.OrderItem
	if err := s.db.Where("order_id = ?", order.ID).Find(&items).Error; err != nil {
		return nil, err
	}
	payment, err := s.payment.CreatePayment(order.ID, order.PaymentMethod, order.ActualAmount, device)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"order":   s.toOrderDetail(order, items),
		"payment": payment,
	}, nil
}

func (s *OrderService) toOrderDetail(order model.Order, items []model.OrderItem) map[string]any {
	return map[string]any{
		"id":              order.ID,
		"total_amount":    order.TotalAmount,
		"actual_amount":   order.ActualAmount,
		"status":          order.Status,
		"order_type":      order.OrderType,
		"payment_method":  order.PaymentMethod,
		"created_at":      order.CreatedAt,
		"email":           order.Email,
		"points_deducted": order.PointsDeducted,
		"points_discount": order.PointsDiscount,
		"expires_at":      order.ExpiresAt,
		"paid_at":         order.PaidAt,
		"delivered_at":    order.DeliveredAt,
		"items": mapAny(items, func(item model.OrderItem) any {
			return map[string]any{
				"id":            item.ID,
				"product_id":    item.ProductID,
				"product_title": item.ProductTitle,
				"spec_name":     item.SpecName,
				"quantity":      item.Quantity,
				"unit_price":    item.UnitPrice,
				"subtotal":      item.Subtotal,
			}
		}),
	}
}

func (s *OrderService) checkPendingOrderLimits(userID *uuid.UUID, clientIP, email string) error {
	maxPending := s.getConfigInt("max_pending_orders_per_user", 5)
	if userID != nil {
		var count int64
		if err := s.db.Model(&model.Order{}).Where("user_id = ? AND status = ?", *userID, model.OrderStatusPending).Count(&count).Error; err != nil {
			return err
		}
		if count >= int64(maxPending) {
			return common.NewError(model.ErrorUnpaidOrderExists, "您有未支付的订单，请先完成支付或等待过期")
		}
	}
	if clientIP != "" {
		var count int64
		if err := s.db.Model(&model.Order{}).Where("client_ip = ? AND status = ?", clientIP, model.OrderStatusPending).Count(&count).Error; err != nil {
			return err
		}
		if count >= int64(maxPending) {
			return common.NewError(model.ErrorUnpaidOrderExists, "您有未支付的订单，请先完成支付或等待过期")
		}
	}
	if email != "" {
		var count int64
		if err := s.db.Model(&model.Order{}).Where("email = ? AND status = ?", email, model.OrderStatusPending).Count(&count).Error; err != nil {
			return err
		}
		if count >= int64(maxPending) {
			return common.NewError(model.ErrorUnpaidOrderExists, "该邮箱有未支付的订单，请先完成支付或等待过期")
		}
	}
	return nil
}

func (s *OrderService) validatePaymentMethod(paymentMethod string) error {
	if paymentMethod == "" {
		return common.NewError(model.ErrorBadRequest, "支付方式不能为空")
	}
	var count int64
	if err := s.db.Model(&model.PaymentChannel{}).Where("channel_code = ? AND is_deleted = 0 AND is_enabled = true", paymentMethod).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return common.NewError(model.ErrorChannelUnavailable, "支付渠道不可用")
	}
	return nil
}

func (s *OrderService) maxPurchasePerUser() int {
	value := s.getConfigInt("max_purchase_per_user", 999)
	if value <= 0 || value > 999 {
		return 999
	}
	return value
}

func sameOrderOwner(order model.Order, userID *uuid.UUID, sessionToken string) bool {
	if userID != nil && order.UserID != nil && *userID == *order.UserID {
		return true
	}
	return userID == nil && order.UserID == nil && order.SessionToken == sessionToken
}
