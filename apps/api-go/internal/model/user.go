package model

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	BaseModel
	Username            string     `gorm:"column:username;uniqueIndex;not null" json:"username"`
	Email               string     `gorm:"column:email;uniqueIndex;not null" json:"email"`
	PasswordHash        string     `gorm:"column:password_hash;not null" json:"-"`
	Role                string     `gorm:"column:role;type:varchar(20);not null;default:USER" json:"role"`
	Points              int        `gorm:"column:points;default:0" json:"points"`
	IsDeleted           int        `gorm:"column:is_deleted;default:0" json:"is_deleted"`
	FailedLoginAttempts int        `gorm:"column:failed_login_attempts;default:0" json:"failed_login_attempts"`
	LockUntil           *time.Time `gorm:"column:lock_until" json:"lock_until"`
}

func (User) TableName() string { return "users" }

type PointsLog struct {
	BaseModel
	UserID       uuid.UUID  `gorm:"column:user_id;type:uuid;not null" json:"user_id"`
	ChangeAmount int        `gorm:"column:change_amount" json:"change_amount"`
	BalanceAfter int        `gorm:"column:balance_after" json:"balance_after"`
	Reason       string     `gorm:"column:reason;not null" json:"reason"`
	OrderID      *uuid.UUID `gorm:"column:order_id;type:uuid" json:"order_id"`
}

func (PointsLog) TableName() string { return "points_logs" }

type OperationLog struct {
	BaseModel
	UserID     uuid.UUID `gorm:"column:user_id;type:uuid;not null" json:"user_id"`
	Username   string    `gorm:"column:username" json:"username"`
	Action     string    `gorm:"column:action;not null" json:"action"`
	TargetType string    `gorm:"column:target_type" json:"target_type"`
	TargetID   string    `gorm:"column:target_id" json:"target_id"`
	Detail     string    `gorm:"column:detail;type:text" json:"detail"`
	IPAddress  string    `gorm:"column:ip_address" json:"ip_address"`
}

func (OperationLog) TableName() string { return "operation_logs" }
