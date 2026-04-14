package service

import (
	"errors"
	"math"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/database"
	"github.com/neo-key/api-go/internal/model"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type RiskService struct {
	baseService
}

type DashboardService struct {
	baseService
}

type VisitService struct {
	baseService
	mu          sync.Mutex
	currentDate time.Time
	todayIPs    map[string]struct{}
}

var riskKeys = []string{
	"turnstile_enabled", "device_rate_limit_enabled",
	"device_order_limit_per_hour", "device_txid_limit_per_hour",
	"txid_submit_limit_per_order", "device_query_limit_per_hour",
	"device_login_limit_per_hour", "device_register_limit_per_hour",
	"rate_limit_per_second", "login_attempt_limit", "max_purchase_per_user",
	"max_pending_orders_per_ip", "max_pending_orders_per_user", "order_expire_minutes",
}

func (s *RiskService) GetConfig() (map[string]any, error) {
	result := make(map[string]any)
	for _, key := range riskKeys {
		value, ok := s.getConfig(key)
		if !ok {
			continue
		}
		if value == "true" || value == "false" {
			result[key] = value == "true"
			continue
		}
		if parsed, err := strconv.Atoi(value); err == nil {
			result[key] = parsed
		} else {
			result[key] = value
		}
	}
	return result, nil
}

func (s *RiskService) UpdateConfig(payload map[string]any) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		for _, key := range riskKeys {
			if payload[key] == nil {
				continue
			}
			if err := s.saveConfig(tx, key, asString(payload[key]), "risk"); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *RiskService) GetFlaggedOrders(page, pageSize int) (common.PageResult, error) {
	page, pageSize = pageLimit(page, pageSize)
	query := s.db.Model(&model.Order{}).Where("is_risk_flagged = true")
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return common.PageResult{}, err
	}
	var orders []model.Order
	if err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&orders).Error; err != nil {
		return common.PageResult{}, err
	}
	list := mapAny(orders, func(order model.Order) any {
		return map[string]any{
			"id":              order.ID,
			"total_amount":    order.TotalAmount,
			"actual_amount":   order.ActualAmount,
			"status":          order.Status,
			"order_type":      order.OrderType,
			"payment_method":  order.PaymentMethod,
			"created_at":      order.CreatedAt,
			"email":           order.Email,
			"user_id":         order.UserID,
			"is_risk_flagged": order.RiskFlagged,
		}
	})
	return common.NewPageResult(list, page, pageSize, total), nil
}

func (s *DashboardService) Stats() (map[string]any, error) {
	todayStart := database.DateOnly(time.Now())
	monthStart := time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.Local)

	todaySales := s.sumSalesSince(todayStart)
	monthSales := s.sumSalesSince(monthStart)
	todayOrders := s.countPaidSince(todayStart)
	monthOrders := s.countPaidSince(monthStart)

	var visit model.VisitStats
	todayPV := 0
	todayUV := 0
	if err := s.db.Where("visit_date = ?", database.DateOnly(time.Now())).Take(&visit).Error; err == nil {
		todayPV = visit.PV
		todayUV = visit.UV
	}

	conversion := 0.0
	if todayUV > 0 {
		conversion = float64(todayOrders) / float64(todayUV) * 100
	}

	var products []model.Product
	if err := s.db.Where("is_deleted = 0 AND is_enabled = true").Find(&products).Error; err != nil {
		return nil, err
	}
	lowStock := make([]any, 0)
	for _, product := range products {
		var available int64
		_ = s.db.Model(&model.CardKey{}).Where("product_id = ? AND status = ?", product.ID, model.CardKeyStatusAvailable).Count(&available).Error
		if available <= int64(product.LowStockThreshold) {
			lowStock = append(lowStock, map[string]any{
				"product_id":      product.ID,
				"title":           product.Title,
				"available_stock": available,
				"threshold":       product.LowStockThreshold,
			})
		}
	}

	return map[string]any{
		"today_sales":        todaySales,
		"month_sales":        monthSales,
		"today_orders":       todayOrders,
		"month_orders":       monthOrders,
		"conversion_rate":    math.Round(conversion*100) / 100,
		"today_pv":           todayPV,
		"today_uv":           todayUV,
		"low_stock_products": lowStock,
	}, nil
}

func (s *DashboardService) SalesTrend(period, startDate, endDate string) ([]any, error) {
	start := time.Now().AddDate(0, 0, -30)
	end := time.Now()
	var err error
	if startDate != "" {
		start, err = time.Parse("2006-01-02", startDate)
		if err != nil {
			return nil, err
		}
	}
	if endDate != "" {
		end, err = time.Parse("2006-01-02", endDate)
		if err != nil {
			return nil, err
		}
	}

	var orders []model.Order
	if err := s.db.Where("status IN ? AND paid_at >= ? AND paid_at < ?", []string{model.OrderStatusPaid, model.OrderStatusDelivered}, start, end.Add(24*time.Hour)).Find(&orders).Error; err != nil {
		return nil, err
	}
	sales := map[string]decimal.Decimal{}
	counts := map[string]int{}
	for _, order := range orders {
		if order.PaidAt == nil {
			continue
		}
		key := order.PaidAt.Format("2006-01-02")
		if period == "monthly" {
			key = order.PaidAt.Format("2006-01")
		}
		sales[key] = sales[key].Add(order.ActualAmount)
		counts[key]++
	}
	keys := make([]string, 0, len(sales))
	for key := range sales {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]any, 0, len(keys))
	for _, key := range keys {
		result = append(result, map[string]any{
			"date":         key,
			"sales_amount": sales[key],
			"order_count":  counts[key],
		})
	}
	return result, nil
}

func (s *DashboardService) sumSalesSince(since time.Time) decimal.Decimal {
	type result struct {
		Total decimal.Decimal
	}
	var out result
	_ = s.db.Model(&model.Order{}).Select("COALESCE(SUM(actual_amount), 0) AS total").Where("status IN ? AND paid_at >= ?", []string{model.OrderStatusPaid, model.OrderStatusDelivered}, since).Scan(&out).Error
	return out.Total
}

func (s *DashboardService) countPaidSince(since time.Time) int64 {
	var total int64
	_ = s.db.Model(&model.Order{}).Where("status IN ? AND paid_at >= ?", []string{model.OrderStatusPaid, model.OrderStatusDelivered}, since).Count(&total).Error
	return total
}

func (s *VisitService) Track(ip string) error {
	day := database.DateOnly(time.Now())
	s.mu.Lock()
	if !day.Equal(s.currentDate) {
		s.currentDate = day
		s.todayIPs = map[string]struct{}{}
	}
	_, exists := s.todayIPs[ip]
	s.todayIPs[ip] = struct{}{}
	s.mu.Unlock()

	var stats model.VisitStats
	err := s.db.Where("visit_date = ?", day).Take(&stats).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		stats = model.VisitStats{VisitDate: day}
	}
	stats.PV++
	if !exists {
		stats.UV++
	}
	return s.db.Save(&stats).Error
}
