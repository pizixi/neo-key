package service

import (
	"strings"

	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/model"
	"gorm.io/gorm"
)

type AdminCardKeyService struct {
	baseService
}

func (s *AdminCardKeyService) StockSummary(productID, specID *uuid.UUID) ([]any, error) {
	var products []model.Product
	query := s.db.Model(&model.Product{})
	if productID != nil {
		query = query.Where("id = ?", *productID)
	}
	if err := query.Find(&products).Error; err != nil {
		return nil, err
	}
	result := make([]any, 0)
	for _, product := range products {
		if product.IsDeleted != 0 {
			continue
		}
		specs := s.productSpecs(product.ID)
		if specID == nil {
			entry := s.buildStockEntry(product.ID, product.Title, nil, "")
			if entry["total"].(int64) > 0 || len(specs) == 0 {
				entry["spec_enabled"] = product.SpecEnabled
				result = append(result, entry)
			}
			for _, spec := range specs {
				id := spec.ID
				entry := s.buildStockEntry(product.ID, product.Title, &id, spec.Name)
				entry["spec_enabled"] = product.SpecEnabled
				result = append(result, entry)
			}
			continue
		}
		for _, spec := range specs {
			if spec.ID == *specID {
				id := spec.ID
				entry := s.buildStockEntry(product.ID, product.Title, &id, spec.Name)
				entry["spec_enabled"] = product.SpecEnabled
				result = append(result, entry)
			}
		}
	}
	return result, nil
}

func (s *AdminCardKeyService) Import(payload map[string]any, importedBy uuid.UUID) (map[string]any, error) {
	productID, err := asUUID(payload["product_id"])
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	specID, err := asOptionalUUID(payload["spec_id"])
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "规格参数错误")
	}
	content := asString(payload["content"])

	var product model.Product
	if err := s.db.Where("id = ? AND is_deleted = 0", productID).Take(&product).Error; err != nil {
		return nil, common.NewError(model.ErrorProductNotFound, "商品不存在")
	}
	if specID != nil {
		var spec model.ProductSpec
		if err := s.db.Where("id = ? AND product_id = ? AND is_deleted = 0", *specID, productID).Take(&spec).Error; err != nil {
			return nil, common.NewError(model.ErrorSpecNotFound, "规格不存在或不属于该商品")
		}
	}

	lines := strings.Split(content, "\n")
	total, success, fail := 0, 0, 0
	failLines := []string{}
	imported := []model.CardKey{}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			total++
			query := tx.Model(&model.CardKey{}).Where("content = ? AND product_id = ?", trimmed, productID)
			if specID == nil {
				query = query.Where("spec_id IS NULL")
			} else {
				query = query.Where("spec_id = ?", *specID)
			}
			var count int64
			if err := query.Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				fail++
				failLines = append(failLines, "重复: "+trimmed)
				continue
			}
			key := model.CardKey{ProductID: productID, SpecID: specID, Content: trimmed, Status: model.CardKeyStatusAvailable}
			if err := tx.Create(&key).Error; err != nil {
				return err
			}
			imported = append(imported, key)
			success++
		}
		if total == 0 {
			return common.NewError(model.ErrorCardKeyFormat, "卡密导入格式错误")
		}
		batch := model.CardImportBatch{
			ProductID:    productID,
			SpecID:       specID,
			ImportedBy:   importedBy,
			TotalCount:   total,
			SuccessCount: success,
			FailCount:    fail,
			FailDetail:   strings.Join(failLines, "\n"),
		}
		if err := tx.Create(&batch).Error; err != nil {
			return err
		}
		for _, key := range imported {
			key.ImportBatchID = &batch.ID
			if err := tx.Save(&key).Error; err != nil {
				return err
			}
		}
		payload["batch"] = batch
		return nil
	})
	if err != nil {
		return nil, err
	}
	batch := payload["batch"].(model.CardImportBatch)
	return map[string]any{
		"id":            batch.ID,
		"product_id":    batch.ProductID,
		"spec_id":       batch.SpecID,
		"imported_by":   batch.ImportedBy,
		"total_count":   batch.TotalCount,
		"success_count": batch.SuccessCount,
		"fail_count":    batch.FailCount,
		"fail_detail":   batch.FailDetail,
		"created_at":    batch.CreatedAt,
	}, nil
}

func (s *AdminCardKeyService) ImportBatches(productID *uuid.UUID, page, pageSize int) (common.PageResult, error) {
	page, pageSize = pageLimit(page, pageSize)
	query := s.db.Model(&model.CardImportBatch{})
	if productID != nil {
		query = query.Where("product_id = ?", *productID)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return common.PageResult{}, err
	}
	var batches []model.CardImportBatch
	if err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&batches).Error; err != nil {
		return common.PageResult{}, err
	}
	return common.NewPageResult(batches, page, pageSize, total), nil
}

func (s *AdminCardKeyService) Invalidate(id uuid.UUID) error {
	var key model.CardKey
	if err := s.db.Where("id = ?", id).Take(&key).Error; err != nil {
		return common.NewError(model.ErrorNotFound, "卡密不存在")
	}
	if key.Status == model.CardKeyStatusSold {
		return common.NewError(model.ErrorBadRequest, "已售出的卡密不可作废")
	}
	key.Status = model.CardKeyStatusInvalid
	return s.db.Save(&key).Error
}

func (s *AdminCardKeyService) BatchInvalidate(productID uuid.UUID, specID *uuid.UUID) (int64, error) {
	query := s.db.Model(&model.CardKey{}).Where("product_id = ? AND status = ?", productID, model.CardKeyStatusAvailable)
	if specID == nil {
		query = query.Where("spec_id IS NULL")
	} else {
		query = query.Where("spec_id = ?", *specID)
	}
	result := query.Update("status", model.CardKeyStatusInvalid)
	return result.RowsAffected, result.Error
}

func (s *AdminCardKeyService) ByOrder(orderID uuid.UUID) ([]any, error) {
	var keys []model.CardKey
	var items []model.OrderItem
	_ = s.db.Where("order_id = ?", orderID).Find(&keys).Error
	_ = s.db.Where("order_id = ?", orderID).Find(&items).Error
	itemMap := map[uuid.UUID]model.OrderItem{}
	for _, item := range items {
		itemMap[item.ID] = item
	}
	return mapAny(keys, func(key model.CardKey) any {
		var item model.OrderItem
		if key.OrderItemID != nil {
			item = itemMap[*key.OrderItemID]
		}
		return map[string]any{
			"card_key_id":   key.ID,
			"content":       key.Content,
			"product_title": item.ProductTitle,
			"spec_name":     item.SpecName,
			"status":        key.Status,
		}
	}), nil
}

func (s *AdminCardKeyService) List(productID uuid.UUID, specID *uuid.UUID, page, pageSize int) (common.PageResult, error) {
	page, pageSize = pageLimit(page, pageSize)
	query := s.db.Model(&model.CardKey{}).Where("product_id = ?", productID)
	if specID == nil {
		query = query.Where("spec_id IS NULL")
	} else {
		query = query.Where("spec_id = ?", *specID)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return common.PageResult{}, err
	}
	var keys []model.CardKey
	if err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&keys).Error; err != nil {
		return common.PageResult{}, err
	}
	return common.NewPageResult(mapAny(keys, func(key model.CardKey) any {
		return map[string]any{
			"id":         key.ID,
			"content":    key.Content,
			"status":     key.Status,
			"order_id":   key.OrderID,
			"created_at": key.CreatedAt,
			"sold_at":    key.SoldAt,
		}
	}), page, pageSize, total), nil
}

func (s *AdminCardKeyService) buildStockEntry(productID uuid.UUID, productTitle string, specID *uuid.UUID, specName string) map[string]any {
	query := s.db.Model(&model.CardKey{}).Where("product_id = ?", productID)
	if specID == nil {
		query = query.Where("spec_id IS NULL")
	} else {
		query = query.Where("spec_id = ?", *specID)
	}
	type row struct {
		Status string
		Count  int64
	}
	var rows []row
	_ = query.Select("status, COUNT(*) AS count").Group("status").Scan(&rows).Error
	result := map[string]any{
		"product_id":    productID,
		"product_title": productTitle,
		"spec_id":       specID,
		"spec_name":     specName,
		"total":         int64(0),
		"available":     int64(0),
		"sold":          int64(0),
		"locked":        int64(0),
		"invalid":       int64(0),
	}
	for _, row := range rows {
		result["total"] = result["total"].(int64) + row.Count
		switch row.Status {
		case model.CardKeyStatusAvailable:
			result["available"] = row.Count
		case model.CardKeyStatusSold:
			result["sold"] = row.Count
		case model.CardKeyStatusLocked:
			result["locked"] = row.Count
		case model.CardKeyStatusInvalid:
			result["invalid"] = row.Count
		}
	}
	return result
}

func (s *AdminCardKeyService) productSpecs(productID uuid.UUID) []model.ProductSpec {
	var specs []model.ProductSpec
	_ = s.db.Where("product_id = ? AND is_deleted = 0").Order("sort_order ASC").Find(&specs).Error
	return specs
}
