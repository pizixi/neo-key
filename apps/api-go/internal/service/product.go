package service

import (
	"strings"

	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/model"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ProductService struct {
	baseService
}

func (s *ProductService) ListPublic(categoryID *uuid.UUID, keyword string, page, pageSize int) (common.PageResult, error) {
	page, pageSize = pageLimit(page, pageSize)
	query := s.db.Model(&model.Product{}).Where("is_deleted = 0 AND is_enabled = true")
	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}
	if kw := normalizeKeyword(keyword); kw != "" {
		query = query.Where("LOWER(title) LIKE ?", kw)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return common.PageResult{}, err
	}
	var products []model.Product
	if err := query.Order("sort_order ASC, created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&products).Error; err != nil {
		return common.PageResult{}, err
	}
	list := make([]any, 0, len(products))
	for _, product := range products {
		list = append(list, s.toProductCard(product))
	}
	return common.NewPageResult(list, page, pageSize, total), nil
}

func (s *ProductService) ListAdmin(categoryID *uuid.UUID, keyword string, enabled *bool, page, pageSize int) (common.PageResult, error) {
	page, pageSize = pageLimit(page, pageSize)
	query := s.db.Model(&model.Product{}).Where("is_deleted = 0")
	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}
	if enabled != nil {
		query = query.Where("is_enabled = ?", *enabled)
	}
	if kw := normalizeKeyword(keyword); kw != "" {
		query = query.Where("LOWER(title) LIKE ?", kw)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return common.PageResult{}, err
	}
	var products []model.Product
	if err := query.Order("sort_order ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&products).Error; err != nil {
		return common.PageResult{}, err
	}
	list := make([]any, 0, len(products))
	for _, product := range products {
		item := s.toProductDetail(product)
		item["is_enabled"] = product.Enabled
		item["sort_order"] = product.SortOrder
		item["low_stock_threshold"] = product.LowStockThreshold
		item["sales_count"] = s.salesCount(product.ID)
		item["created_at"] = product.CreatedAt
		item["updated_at"] = product.UpdatedAt
		list = append(list, item)
	}
	return common.NewPageResult(list, page, pageSize, total), nil
}

func (s *ProductService) GetPublic(id uuid.UUID) (map[string]any, error) {
	var product model.Product
	if err := s.db.Where("id = ? AND is_deleted = 0 AND is_enabled = true", id).Take(&product).Error; err != nil {
		return nil, common.NewError(model.ErrorProductNotFound, "商品不存在或已下架")
	}
	result := s.toProductDetail(product)
	if !product.SpecEnabled {
		result["specs"] = []any{}
	}
	return result, nil
}

func (s *ProductService) GetAdmin(id uuid.UUID) (map[string]any, error) {
	var product model.Product
	if err := s.db.Where("id = ? AND is_deleted = 0", id).Take(&product).Error; err != nil {
		return nil, common.NewError(model.ErrorProductNotFound, "商品不存在")
	}
	result := s.toProductDetail(product)
	result["is_enabled"] = product.Enabled
	result["sort_order"] = product.SortOrder
	result["low_stock_threshold"] = product.LowStockThreshold
	result["created_at"] = product.CreatedAt
	result["updated_at"] = product.UpdatedAt
	return result, nil
}

func (s *ProductService) Create(payload map[string]any) (map[string]any, error) {
	categoryID, err := s.resolveCategoryID(payload["category_id"])
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "分类参数错误")
	}
	basePrice, err := asDecimal(payload["base_price"])
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "价格参数错误")
	}
	product := model.Product{
		Title:             asString(payload["title"]),
		Description:       asString(payload["description"]),
		DetailMD:          asString(payload["detail_md"]),
		CoverURL:          asString(payload["cover_url"]),
		BasePrice:         basePrice,
		Currency:          defaultString(asString(payload["currency"]), "CNY"),
		CategoryID:        categoryID,
		DeliveryType:      defaultString(asString(payload["delivery_type"]), "AUTO"),
		LowStockThreshold: defaultInt(asInt(payload["low_stock_threshold"]), 10),
		WholesaleEnabled:  asBool(payload["wholesale_enabled"]),
		SpecEnabled:       asBool(payload["spec_enabled"]),
		Enabled:           payload["is_enabled"] == nil || asBool(payload["is_enabled"]),
		InitialSales:      asInt(payload["initial_sales"]),
		SortOrder:         asInt(payload["sort_order"]),
	}
	if err := s.db.Create(&product).Error; err != nil {
		return nil, err
	}
	return s.toProductDetail(product), nil
}

func (s *ProductService) Update(id uuid.UUID, payload map[string]any) error {
	var product model.Product
	if err := s.db.Where("id = ? AND is_deleted = 0", id).Take(&product).Error; err != nil {
		return common.NewError(model.ErrorProductNotFound, "商品不存在")
	}
	if payload["title"] != nil {
		product.Title = asString(payload["title"])
	}
	if payload["description"] != nil {
		product.Description = asString(payload["description"])
	}
	if payload["detail_md"] != nil {
		product.DetailMD = asString(payload["detail_md"])
	}
	if payload["cover_url"] != nil {
		product.CoverURL = asString(payload["cover_url"])
	}
	if payload["base_price"] != nil {
		price, err := asDecimal(payload["base_price"])
		if err != nil {
			return common.NewError(model.ErrorBadRequest, "价格参数错误")
		}
		product.BasePrice = price
	}
	if payload["currency"] != nil {
		product.Currency = asString(payload["currency"])
	}
	if payload["delivery_type"] != nil {
		product.DeliveryType = asString(payload["delivery_type"])
	}
	if payload["category_id"] != nil {
		categoryID, err := s.resolveCategoryID(payload["category_id"])
		if err != nil {
			return common.NewError(model.ErrorBadRequest, "分类参数错误")
		}
		product.CategoryID = categoryID
	}
	if payload["low_stock_threshold"] != nil {
		product.LowStockThreshold = asInt(payload["low_stock_threshold"])
	}
	if payload["wholesale_enabled"] != nil {
		product.WholesaleEnabled = asBool(payload["wholesale_enabled"])
	}
	if payload["spec_enabled"] != nil {
		product.SpecEnabled = asBool(payload["spec_enabled"])
	}
	if payload["is_enabled"] != nil {
		product.Enabled = asBool(payload["is_enabled"])
	}
	if payload["initial_sales"] != nil {
		product.InitialSales = asInt(payload["initial_sales"])
	}
	if payload["sort_order"] != nil {
		product.SortOrder = asInt(payload["sort_order"])
	}
	return s.db.Save(&product).Error
}

func (s *ProductService) Delete(id uuid.UUID) error {
	var product model.Product
	if err := s.db.Where("id = ?", id).Take(&product).Error; err != nil {
		return common.NewError(model.ErrorProductNotFound, "商品不存在")
	}
	product.IsDeleted = 1
	return s.db.Save(&product).Error
}

func (s *ProductService) ListSpecs(productID uuid.UUID) ([]any, error) {
	specs := s.specs(productID)
	list := make([]any, 0, len(specs))
	for _, spec := range specs {
		list = append(list, s.toSpecMap(spec))
	}
	return list, nil
}

func (s *ProductService) CreateSpec(productID uuid.UUID, payload map[string]any) error {
	var product model.Product
	if err := s.db.Where("id = ? AND is_deleted = 0", productID).Take(&product).Error; err != nil {
		return common.NewError(model.ErrorProductNotFound, "商品不存在")
	}
	name := asString(payload["name"])
	var count int64
	if err := s.db.Model(&model.ProductSpec{}).Where("product_id = ? AND name = ? AND is_deleted = 0", productID, name).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return common.NewError(model.ErrorSpecNameDuplicate, "同一商品下规格名称不能重复")
	}
	price, err := asDecimal(payload["price"])
	if err != nil {
		return common.NewError(model.ErrorBadRequest, "价格参数错误")
	}
	return s.db.Create(&model.ProductSpec{
		ProductID: productID,
		Name:      name,
		Price:     price,
		Visible:   payload["is_visible"] == nil || asBool(payload["is_visible"]),
		SortOrder: asInt(payload["sort_order"]),
	}).Error
}

func (s *ProductService) UpdateSpec(productID, specID uuid.UUID, payload map[string]any) error {
	var spec model.ProductSpec
	if err := s.db.Where("id = ? AND product_id = ? AND is_deleted = 0", specID, productID).Take(&spec).Error; err != nil {
		return common.NewError(model.ErrorSpecNotFound, "规格不存在")
	}
	if payload["name"] != nil {
		name := asString(payload["name"])
		var count int64
		if err := s.db.Model(&model.ProductSpec{}).Where("product_id = ? AND name = ? AND id <> ? AND is_deleted = 0", productID, name, specID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return common.NewError(model.ErrorSpecNameDuplicate, "同一商品下规格名称不能重复")
		}
		spec.Name = name
	}
	if payload["price"] != nil {
		price, err := asDecimal(payload["price"])
		if err != nil {
			return common.NewError(model.ErrorBadRequest, "价格参数错误")
		}
		spec.Price = price
	}
	if payload["is_visible"] != nil {
		spec.Visible = asBool(payload["is_visible"])
	}
	if payload["sort_order"] != nil {
		spec.SortOrder = asInt(payload["sort_order"])
	}
	return s.db.Save(&spec).Error
}

func (s *ProductService) DeleteSpec(productID, specID uuid.UUID) error {
	var spec model.ProductSpec
	if err := s.db.Where("id = ? AND product_id = ?", specID, productID).Take(&spec).Error; err != nil {
		return common.NewError(model.ErrorSpecNotFound, "规格不存在")
	}
	if err := s.db.Model(&model.CardKey{}).Where("product_id = ? AND spec_id = ? AND status = ?", productID, specID, model.CardKeyStatusAvailable).Update("status", model.CardKeyStatusInvalid).Error; err != nil {
		return err
	}
	spec.IsDeleted = 1
	return s.db.Save(&spec).Error
}

func (s *ProductService) ListWholesaleRules(productID uuid.UUID) ([]any, error) {
	var rules []model.WholesaleRule
	if err := s.db.Where("product_id = ?", productID).Order("min_quantity ASC").Find(&rules).Error; err != nil {
		return nil, err
	}
	return mapAny(rules, func(rule model.WholesaleRule) any {
		return map[string]any{
			"min_quantity": rule.MinQuantity,
			"unit_price":   rule.UnitPrice,
		}
	}), nil
}

func (s *ProductService) SetWholesaleRules(productID uuid.UUID, payload map[string]any) error {
	specID, err := asOptionalUUID(payload["spec_id"])
	if err != nil {
		return common.NewError(model.ErrorBadRequest, "规格参数错误")
	}
	rules, _ := payload["rules"].([]any)
	return s.db.Transaction(func(tx *gorm.DB) error {
		query := tx.Where("product_id = ?", productID)
		if specID == nil {
			query = query.Where("spec_id IS NULL")
		} else {
			query = query.Where("spec_id = ?", *specID)
		}
		if err := query.Delete(&model.WholesaleRule{}).Error; err != nil {
			return err
		}
		for _, item := range rules {
			ruleMap, _ := item.(map[string]any)
			price, err := asDecimal(ruleMap["unit_price"])
			if err != nil {
				return common.NewError(model.ErrorBadRequest, "批发价参数错误")
			}
			rule := model.WholesaleRule{
				ProductID:   productID,
				SpecID:      specID,
				MinQuantity: asInt(ruleMap["min_quantity"]),
				UnitPrice:   price,
			}
			if err := tx.Create(&rule).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *ProductService) ValidateSpecConsistency(product model.Product, specID *uuid.UUID) error {
	if product.SpecEnabled {
		var count int64
		if err := s.db.Model(&model.ProductSpec{}).Where("product_id = ? AND is_deleted = 0", product.ID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 && specID == nil {
			return common.NewError(model.ErrorBadRequest, "该商品需要选择规格")
		}
	} else if specID != nil {
		return common.NewError(model.ErrorBadRequest, "该商品不支持规格选择")
	}
	return nil
}

func (s *ProductService) UnitPrice(product model.Product, specID *uuid.UUID, quantity int) (decimal.Decimal, error) {
	price := product.BasePrice
	if specID != nil {
		var spec model.ProductSpec
		if err := s.db.Where("id = ? AND product_id = ? AND is_deleted = 0", *specID, product.ID).Take(&spec).Error; err != nil {
			return decimal.Zero, common.NewError(model.ErrorSpecNotFound, "商品规格不存在或与商品不匹配")
		}
		price = spec.Price
	}
	if product.WholesaleEnabled {
		query := s.db.Where("product_id = ?", product.ID)
		if specID == nil {
			query = query.Where("spec_id IS NULL")
		} else {
			query = query.Where("spec_id = ?", *specID)
		}
		var rules []model.WholesaleRule
		if err := query.Order("min_quantity ASC").Find(&rules).Error; err != nil {
			return decimal.Zero, err
		}
		for i := len(rules) - 1; i >= 0; i-- {
			if quantity >= rules[i].MinQuantity {
				return rules[i].UnitPrice, nil
			}
		}
	}
	return price, nil
}

func (s *ProductService) toProductCard(product model.Product) map[string]any {
	specs := s.specs(product.ID)
	hasSpecs := product.SpecEnabled && len(specs) > 0
	var stock int64
	if hasSpecs {
		for _, spec := range specs {
			id := spec.ID
			stock += s.stockAvailable(product.ID, &id)
		}
	} else {
		stock = s.stockAvailable(product.ID, nil)
	}
	return map[string]any{
		"id":              product.ID,
		"title":           product.Title,
		"description":     product.Description,
		"cover_url":       product.CoverURL,
		"base_price":      product.BasePrice,
		"currency":        product.Currency,
		"category_id":     product.CategoryID,
		"stock_available": stock,
		"has_specs":       hasSpecs,
		"delivery_type":   product.DeliveryType,
		"sales_count":     s.salesCount(product.ID),
		"initial_sales":   product.InitialSales,
		"created_at":      product.CreatedAt,
	}
}

func (s *ProductService) toProductDetail(product model.Product) map[string]any {
	result := s.toProductCard(product)
	specs := s.specs(product.ID)
	specMaps := make([]any, 0, len(specs))
	for _, spec := range specs {
		specMaps = append(specMaps, s.toSpecMap(spec))
	}
	var rules []model.WholesaleRule
	_ = s.db.Where("product_id = ?", product.ID).Order("min_quantity ASC").Find(&rules).Error
	wholesale := make([]any, 0, len(rules))
	for _, rule := range rules {
		wholesale = append(wholesale, map[string]any{
			"min_quantity": rule.MinQuantity,
			"unit_price":   rule.UnitPrice,
		})
	}
	result["detail_md"] = product.DetailMD
	result["specs"] = specMaps
	result["spec_enabled"] = product.SpecEnabled
	result["wholesale_enabled"] = product.WholesaleEnabled
	result["wholesale_rules"] = wholesale
	return result
}

func (s *ProductService) toSpecMap(spec model.ProductSpec) map[string]any {
	id := spec.ID
	return map[string]any{
		"id":              spec.ID,
		"name":            spec.Name,
		"price":           spec.Price,
		"stock_available": s.stockAvailable(spec.ProductID, &id),
		"card_key_count":  s.cardKeyCountExcludingInvalid(spec.ProductID, &id),
	}
}

func (s *ProductService) specs(productID uuid.UUID) []model.ProductSpec {
	var specs []model.ProductSpec
	_ = s.db.Where("product_id = ? AND is_deleted = 0", productID).Order("sort_order ASC").Find(&specs).Error
	return specs
}

func (s *ProductService) resolveCategoryID(value any) (uuid.UUID, error) {
	if id, err := asUUID(value); err == nil {
		return id, nil
	}

	name := strings.TrimSpace(asString(value))
	if name == "" {
		return uuid.Nil, common.NewError(model.ErrorBadRequest, "分类参数错误")
	}

	var category model.ProductCategory
	if err := s.db.Where("name = ? AND is_deleted = 0", name).Take(&category).Error; err != nil {
		return uuid.Nil, err
	}

	return category.ID, nil
}

func (s *ProductService) stockAvailable(productID uuid.UUID, specID *uuid.UUID) int64 {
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

func (s *ProductService) cardKeyCountExcludingInvalid(productID uuid.UUID, specID *uuid.UUID) int64 {
	query := s.db.Model(&model.CardKey{}).Where("product_id = ? AND status <> ?", productID, model.CardKeyStatusInvalid)
	if specID == nil {
		query = query.Where("spec_id IS NULL")
	} else {
		query = query.Where("spec_id = ?", *specID)
	}
	var total int64
	_ = query.Count(&total).Error
	return total
}

func (s *ProductService) salesCount(productID uuid.UUID) int64 {
	type result struct{ Total int64 }
	var out result
	_ = s.db.Table("order_items oi").
		Select("COALESCE(SUM(oi.quantity), 0) AS total").
		Joins("JOIN orders o ON oi.order_id = o.id").
		Where("oi.product_id = ? AND o.status IN ?", productID, []string{model.OrderStatusPaid, model.OrderStatusDelivered}).
		Scan(&out).Error
	return out.Total
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func defaultInt(value, fallback int) int {
	if value == 0 {
		return fallback
	}
	return value
}
