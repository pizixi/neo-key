package service

import (
	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/model"
)

type CategoryService struct {
	baseService
}

func (s *CategoryService) List() ([]any, error) {
	var categories []model.ProductCategory
	if err := s.db.Where("is_deleted = 0").Order("sort_order ASC").Find(&categories).Error; err != nil {
		return nil, err
	}
	return mapAny(categories, func(category model.ProductCategory) any {
		return map[string]any{
			"id":         category.ID,
			"name":       category.Name,
			"sort_order": category.SortOrder,
		}
	}), nil
}

func (s *CategoryService) Create(payload map[string]any) error {
	name := asString(payload["name"])
	var count int64
	if err := s.db.Model(&model.ProductCategory{}).Where("name = ? AND is_deleted = 0", name).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return common.NewError(model.ErrorCategoryExists, "分类名称已存在")
	}
	return s.db.Create(&model.ProductCategory{
		Name:      name,
		SortOrder: asInt(payload["sort_order"]),
	}).Error
}

func (s *CategoryService) Update(id uuid.UUID, payload map[string]any) error {
	var category model.ProductCategory
	if err := s.db.Where("id = ? AND is_deleted = 0", id).Take(&category).Error; err != nil {
		return common.NewError(model.ErrorNotFound, "分类不存在")
	}
	if payload["name"] != nil {
		name := asString(payload["name"])
		var count int64
		if err := s.db.Model(&model.ProductCategory{}).Where("name = ? AND id <> ? AND is_deleted = 0", name, id).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return common.NewError(model.ErrorCategoryExists, "分类名称已存在")
		}
		category.Name = name
	}
	if payload["sort_order"] != nil {
		category.SortOrder = asInt(payload["sort_order"])
	}
	return s.db.Save(&category).Error
}

func (s *CategoryService) Delete(id uuid.UUID) error {
	var category model.ProductCategory
	if err := s.db.Where("id = ? AND is_deleted = 0", id).Take(&category).Error; err != nil {
		return common.NewError(model.ErrorNotFound, "分类不存在")
	}
	var count int64
	if err := s.db.Model(&model.Product{}).Where("category_id = ? AND is_deleted = 0", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return common.NewError(model.ErrorCategoryHasProduct, "该分类下存在商品，无法删除")
	}
	category.IsDeleted = 1
	return s.db.Save(&category).Error
}
