package model

import (
	"time"

	"github.com/google/uuid"
)

type SiteConfig struct {
	BaseModel
	ConfigKey   string `gorm:"column:config_key;uniqueIndex;not null" json:"config_key"`
	ConfigValue string `gorm:"column:config_value;type:text" json:"config_value"`
	ConfigGroup string `gorm:"column:config_group" json:"config_group"`
}

func (SiteConfig) TableName() string { return "site_configs" }

type VisitStats struct {
	BaseModel
	VisitDate time.Time `gorm:"column:visit_date;type:date;uniqueIndex;not null" json:"visit_date"`
	PV        int       `gorm:"column:pv;default:0" json:"pv"`
	UV        int       `gorm:"column:uv;default:0" json:"uv"`
}

func (VisitStats) TableName() string { return "visit_stats" }

type WebhookEvent struct {
	BaseModel
	EventID       string    `gorm:"column:event_id;uniqueIndex;not null" json:"event_id"`
	ChannelCode   string    `gorm:"column:channel_code;not null" json:"channel_code"`
	OrderID       uuid.UUID `gorm:"column:order_id;type:uuid;not null" json:"order_id"`
	Payload       string    `gorm:"column:payload;type:text" json:"payload"`
	ProcessResult string    `gorm:"column:process_result" json:"process_result"`
	RetryCount    int       `gorm:"column:retry_count;default:0" json:"retry_count"`
}

func (WebhookEvent) TableName() string { return "webhook_events" }

type UnmatchedTransaction struct {
	BaseModel
	OrderID        *uuid.UUID `gorm:"column:order_id;type:uuid;index" json:"order_id"`
	TxID           string     `gorm:"column:txid;uniqueIndex;not null" json:"txid"`
	Chain          string     `gorm:"column:chain" json:"chain"`
	OnChainFrom    string     `gorm:"column:on_chain_from" json:"on_chain_from"`
	OnChainTo      string     `gorm:"column:on_chain_to" json:"on_chain_to"`
	OnChainAmount  string     `gorm:"column:on_chain_amount" json:"on_chain_amount"`
	ExpectedAmount string     `gorm:"column:expected_amount" json:"expected_amount"`
	AmountDiff     string     `gorm:"column:amount_diff" json:"amount_diff"`
	Source         string     `gorm:"column:source;not null;default:USER_SUBMIT" json:"source"`
	Status         string     `gorm:"column:status;not null;default:PENDING_REVIEW;index" json:"status"`
	VerifyReason   string     `gorm:"column:verify_reason;size:512" json:"verify_reason"`
	ReviewerID     *uuid.UUID `gorm:"column:reviewer_id;type:uuid" json:"reviewer_id"`
	ReviewedAt     *time.Time `gorm:"column:reviewed_at" json:"reviewed_at"`
	SubmittedAt    time.Time  `gorm:"column:submitted_at;not null" json:"submitted_at"`
}

func (UnmatchedTransaction) TableName() string { return "unmatched_transactions" }
