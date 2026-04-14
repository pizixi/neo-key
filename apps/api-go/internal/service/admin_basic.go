package service

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/model"
)

type AdminUserService struct {
	baseService
}

type AdminOrderService struct {
	baseService
}

type AdminPaymentService struct {
	baseService
}

func (s *AdminUserService) List(keyword string, page, pageSize int) (common.PageResult, error) {
	page, pageSize = pageLimit(page, pageSize)
	query := s.db.Model(&model.User{})
	if strings.TrimSpace(keyword) != "" {
		query = query.Where("username LIKE ? OR email LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return common.PageResult{}, err
	}
	var users []model.User
	if err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&users).Error; err != nil {
		return common.PageResult{}, err
	}
	return common.NewPageResult(mapAny(users, func(user model.User) any {
		return map[string]any{
			"id":         user.ID,
			"username":   user.Username,
			"email":      user.Email,
			"role":       user.Role,
			"points":     user.Points,
			"is_deleted": user.IsDeleted,
			"created_at": user.CreatedAt,
		}
	}), page, pageSize, total), nil
}

func (s *AdminUserService) Toggle(id uuid.UUID, isDeleted int) error {
	if isDeleted != 0 && isDeleted != 1 {
		return common.NewError(model.ErrorBadRequest, "is_deleted 参数只能为 0 或 1")
	}
	var user model.User
	if err := s.db.Where("id = ?", id).Take(&user).Error; err != nil {
		return common.NewError(model.ErrorNotFound, "用户不存在")
	}
	user.IsDeleted = isDeleted
	return s.db.Save(&user).Error
}

func (s *AdminOrderService) List(status, orderType, paymentMethod string, risk *bool, keyword string, page, pageSize int) (common.PageResult, error) {
	page, pageSize = pageLimit(page, pageSize)
	query := s.db.Model(&model.Order{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if orderType != "" {
		query = query.Where("order_type = ?", orderType)
	}
	if paymentMethod != "" {
		query = query.Where("payment_method = ?", paymentMethod)
	}
	if risk != nil {
		query = query.Where("is_risk_flagged = ?", *risk)
	}
	if strings.TrimSpace(keyword) != "" {
		pattern := "%" + keyword + "%"
		query = query.Joins("LEFT JOIN order_items oi ON oi.order_id = orders.id").Where("CAST(orders.id AS text) LIKE ? OR orders.email LIKE ? OR oi.product_title LIKE ?", pattern, pattern, pattern).Distinct("orders.id")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return common.PageResult{}, err
	}
	var orders []model.Order
	if err := query.Order("orders.created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&orders).Error; err != nil {
		return common.PageResult{}, err
	}
	items := make([]any, 0, len(orders))
	for _, order := range orders {
		detail, err := s.Detail(order.ID)
		if err != nil {
			return common.PageResult{}, err
		}
		items = append(items, detail)
	}
	return common.NewPageResult(items, page, pageSize, total), nil
}

func (s *AdminOrderService) Detail(id uuid.UUID) (map[string]any, error) {
	var order model.Order
	if err := s.db.Where("id = ?", id).Take(&order).Error; err != nil {
		return nil, common.NewError(model.ErrorOrderNotFound, "订单不存在")
	}
	return s.adminOrderMap(order), nil
}

func (s *AdminOrderService) MarkPaid(id uuid.UUID) error {
	var order model.Order
	if err := s.db.Where("id = ?", id).Take(&order).Error; err != nil {
		return common.NewError(model.ErrorOrderNotFound, "订单不存在")
	}
	if order.Status != model.OrderStatusPending && order.Status != model.OrderStatusExpired {
		return common.NewError(model.ErrorBadRequest, "仅 PENDING 或 EXPIRED 状态订单可标记为已支付")
	}
	now := time.Now()
	order.Status = model.OrderStatusPaid
	order.PaidAt = &now
	return s.db.Save(&order).Error
}

func (s *AdminOrderService) adminOrderMap(order model.Order) map[string]any {
	result := map[string]any{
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
		"user_id":         order.UserID,
		"is_risk_flagged": order.RiskFlagged,
	}
	if order.UserID != nil {
		var user model.User
		if err := s.db.Where("id = ?", *order.UserID).Take(&user).Error; err == nil {
			result["username"] = user.Username
		}
	}
	var orderItems []model.OrderItem
	_ = s.db.Where("order_id = ?", order.ID).Find(&orderItems).Error
	result["items"] = mapAny(orderItems, func(item model.OrderItem) any {
		return map[string]any{
			"id":            item.ID,
			"product_id":    item.ProductID,
			"product_title": item.ProductTitle,
			"spec_name":     item.SpecName,
			"quantity":      item.Quantity,
			"unit_price":    item.UnitPrice,
			"subtotal":      item.Subtotal,
		}
	})
	return result
}

func (s *AdminPaymentService) List() ([]any, error) {
	var channels []model.PaymentChannel
	if err := s.db.Where("is_deleted = 0").Order("sort_order ASC").Find(&channels).Error; err != nil {
		return nil, err
	}
	return mapAny(channels, func(channel model.PaymentChannel) any {
		return map[string]any{
			"id":            channel.ID,
			"channel_code":  channel.ChannelCode,
			"channel_name":  channel.ChannelName,
			"provider_type": channel.ProviderType,
			"config_data":   maskSensitiveConfig(parseJSONMap(channel.ConfigData)),
			"is_enabled":    channel.Enabled,
			"sort_order":    channel.SortOrder,
			"created_at":    channel.CreatedAt,
		}
	}), nil
}

func (s *AdminPaymentService) Create(payload map[string]any) error {
	channel := model.PaymentChannel{
		ChannelCode:  asString(payload["channel_code"]),
		ChannelName:  asString(payload["channel_name"]),
		ProviderType: defaultString(asString(payload["provider_type"]), "epay"),
		ConfigData:   toJSONString(payload["config_data"]),
		Enabled:      payload["is_enabled"] == nil || asBool(payload["is_enabled"]),
		SortOrder:    asInt(payload["sort_order"]),
	}
	return s.db.Create(&channel).Error
}

func (s *AdminPaymentService) Update(id uuid.UUID, payload map[string]any) error {
	var channel model.PaymentChannel
	if err := s.db.Where("id = ? AND is_deleted = 0", id).Take(&channel).Error; err != nil {
		return common.NewError(model.ErrorNotFound, "支付渠道不存在")
	}
	if payload["channel_name"] != nil {
		channel.ChannelName = asString(payload["channel_name"])
	}
	if payload["provider_type"] != nil {
		channel.ProviderType = asString(payload["provider_type"])
	}
	if payload["config_data"] != nil {
		channel.ConfigData = mergeConfigData(payload["config_data"], channel.ConfigData)
	}
	if payload["is_enabled"] != nil {
		channel.Enabled = asBool(payload["is_enabled"])
	}
	if payload["sort_order"] != nil {
		channel.SortOrder = asInt(payload["sort_order"])
	}
	return s.db.Save(&channel).Error
}

func (s *AdminPaymentService) Delete(id uuid.UUID) error {
	var channel model.PaymentChannel
	if err := s.db.Where("id = ?", id).Take(&channel).Error; err != nil {
		return common.NewError(model.ErrorNotFound, "支付渠道不存在")
	}
	channel.IsDeleted = 1
	return s.db.Save(&channel).Error
}
