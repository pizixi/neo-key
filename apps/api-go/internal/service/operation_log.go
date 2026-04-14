package service

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/model"
	"gorm.io/gorm"
)

type OperationLogService struct {
	baseService
}

func (s *OperationLogService) List(userID *uuid.UUID, action, targetType, startDate, endDate string, page, pageSize int) (common.PageResult, error) {
	page, pageSize = pageLimit(page, pageSize)
	query := s.db.Model(&model.OperationLog{})
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	if strings.TrimSpace(action) != "" {
		query = query.Where("action LIKE ?", action+"%")
	}
	if strings.TrimSpace(targetType) != "" {
		query = query.Where("target_type = ?", targetType)
	}
	if strings.TrimSpace(startDate) != "" {
		if start, err := time.Parse("2006-01-02", startDate); err == nil {
			query = query.Where("created_at >= ?", start)
		}
	}
	if strings.TrimSpace(endDate) != "" {
		if end, err := time.Parse("2006-01-02", endDate); err == nil {
			query = query.Where("created_at <= ?", end.Add(24*time.Hour-time.Nanosecond))
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return common.PageResult{}, err
	}

	var logs []model.OperationLog
	if err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&logs).Error; err != nil {
		return common.PageResult{}, err
	}
	return common.NewPageResult(logs, page, pageSize, total), nil
}

func (s *OperationLogService) Log(tx *gorm.DB, userID uuid.UUID, username, action, targetType, targetID, detail, ip string) {
	if tx == nil {
		tx = s.db
	}
	_ = tx.Create(&model.OperationLog{
		UserID:     userID,
		Username:   username,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Detail:     detail,
		IPAddress:  ip,
	}).Error
}
