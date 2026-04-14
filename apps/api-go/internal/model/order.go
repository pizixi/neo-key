package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CartItem struct {
	BaseModel
	UserID       *uuid.UUID `gorm:"column:user_id;type:uuid" json:"user_id"`
	SessionToken string     `gorm:"column:session_token" json:"session_token"`
	ProductID    uuid.UUID  `gorm:"column:product_id;type:uuid;not null" json:"product_id"`
	SpecID       *uuid.UUID `gorm:"column:spec_id;type:uuid" json:"spec_id"`
	Quantity     int        `gorm:"column:quantity;not null" json:"quantity"`
}

func (CartItem) TableName() string { return "cart_items" }

type Order struct {
	BaseModel
	UserID            *uuid.UUID      `gorm:"column:user_id;type:uuid" json:"user_id"`
	Email             string          `gorm:"column:email" json:"email"`
	TotalAmount       decimal.Decimal `gorm:"column:total_amount;type:numeric(10,2)" json:"total_amount"`
	ActualAmount      decimal.Decimal `gorm:"column:actual_amount;type:numeric(10,2)" json:"actual_amount"`
	Status            string          `gorm:"column:status;type:varchar(20);not null;default:PENDING" json:"status"`
	OrderType         string          `gorm:"column:order_type;type:varchar(20);not null" json:"order_type"`
	PaymentMethod     string          `gorm:"column:payment_method" json:"payment_method"`
	PointsDeducted    int             `gorm:"column:points_deducted;default:0" json:"points_deducted"`
	PointsDiscount    decimal.Decimal `gorm:"column:points_discount;type:numeric(10,2);default:0" json:"points_discount"`
	ExpiresAt         *time.Time      `gorm:"column:expires_at" json:"expires_at"`
	PaidAt            *time.Time      `gorm:"column:paid_at" json:"paid_at"`
	DeliveredAt       *time.Time      `gorm:"column:delivered_at" json:"delivered_at"`
	IdempotencyKey    *string         `gorm:"column:idempotency_key;uniqueIndex" json:"idempotency_key"`
	RiskFlagged       bool            `gorm:"column:is_risk_flagged;default:false" json:"is_risk_flagged"`
	ClientIP          string          `gorm:"column:client_ip" json:"client_ip"`
	SessionToken      string          `gorm:"column:session_token" json:"session_token"`
	PaymentURL        string          `gorm:"column:payment_url;type:text" json:"payment_url"`
	QrcodeURL         string          `gorm:"column:qrcode_url;type:text" json:"qrcode_url"`
	EpayTradeNo       string          `gorm:"column:epay_trade_no" json:"epay_trade_no"`
	UsdtWalletAddress string          `gorm:"column:usdt_wallet_address" json:"usdt_wallet_address"`
	UsdtCryptoAmount  string          `gorm:"column:usdt_crypto_amount" json:"usdt_crypto_amount"`
	UsdtTradeID       string          `gorm:"column:usdt_trade_id" json:"usdt_trade_id"`
	UsdtChain         string          `gorm:"column:usdt_chain" json:"usdt_chain"`
	UsdtTxID          *string         `gorm:"column:usdt_tx_id;uniqueIndex" json:"usdt_tx_id"`
}

func (Order) TableName() string { return "orders" }

type OrderItem struct {
	BaseModel
	OrderID      uuid.UUID       `gorm:"column:order_id;type:uuid;not null" json:"order_id"`
	ProductID    uuid.UUID       `gorm:"column:product_id;type:uuid;not null" json:"product_id"`
	ProductTitle string          `gorm:"column:product_title;not null" json:"product_title"`
	SpecID       *uuid.UUID      `gorm:"column:spec_id;type:uuid" json:"spec_id"`
	SpecName     string          `gorm:"column:spec_name" json:"spec_name"`
	Quantity     int             `gorm:"column:quantity;not null" json:"quantity"`
	UnitPrice    decimal.Decimal `gorm:"column:unit_price;type:numeric(10,2);not null" json:"unit_price"`
	Subtotal     decimal.Decimal `gorm:"column:subtotal;type:numeric(10,2);not null" json:"subtotal"`
}

func (OrderItem) TableName() string { return "order_items" }

type CardKey struct {
	BaseModel
	ProductID     uuid.UUID  `gorm:"column:product_id;type:uuid;not null" json:"product_id"`
	SpecID        *uuid.UUID `gorm:"column:spec_id;type:uuid" json:"spec_id"`
	Content       string     `gorm:"column:content;type:text;not null" json:"content"`
	Status        string     `gorm:"column:status;type:varchar(20);not null;default:AVAILABLE" json:"status"`
	OrderID       *uuid.UUID `gorm:"column:order_id;type:uuid" json:"order_id"`
	OrderItemID   *uuid.UUID `gorm:"column:order_item_id;type:uuid" json:"order_item_id"`
	ImportBatchID *uuid.UUID `gorm:"column:import_batch_id;type:uuid" json:"import_batch_id"`
	SoldAt        *time.Time `gorm:"column:sold_at" json:"sold_at"`
}

func (CardKey) TableName() string { return "card_keys" }

type CardImportBatch struct {
	BaseModel
	ProductID    uuid.UUID  `gorm:"column:product_id;type:uuid;not null" json:"product_id"`
	SpecID       *uuid.UUID `gorm:"column:spec_id;type:uuid" json:"spec_id"`
	ImportedBy   uuid.UUID  `gorm:"column:imported_by;type:uuid;not null" json:"imported_by"`
	TotalCount   int        `gorm:"column:total_count" json:"total_count"`
	SuccessCount int        `gorm:"column:success_count" json:"success_count"`
	FailCount    int        `gorm:"column:fail_count" json:"fail_count"`
	FailDetail   string     `gorm:"column:fail_detail;type:text" json:"fail_detail"`
}

func (CardImportBatch) TableName() string { return "card_import_batches" }

type PaymentChannel struct {
	BaseModel
	ChannelCode  string `gorm:"column:channel_code;not null" json:"channel_code"`
	ChannelName  string `gorm:"column:channel_name;not null" json:"channel_name"`
	ProviderType string `gorm:"column:provider_type;not null;default:epay" json:"provider_type"`
	ConfigData   string `gorm:"column:config_data;type:text" json:"config_data"`
	Enabled      bool   `gorm:"column:is_enabled;default:true" json:"is_enabled"`
	SortOrder    int    `gorm:"column:sort_order;default:0" json:"sort_order"`
	IsDeleted    int    `gorm:"column:is_deleted;default:0" json:"is_deleted"`
}

func (PaymentChannel) TableName() string { return "payment_channels" }
