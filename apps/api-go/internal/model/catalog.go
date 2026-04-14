package model

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type ProductCategory struct {
	BaseModel
	Name      string `gorm:"column:name;not null" json:"name"`
	SortOrder int    `gorm:"column:sort_order;default:0" json:"sort_order"`
	IsDeleted int    `gorm:"column:is_deleted;default:0" json:"is_deleted"`
}

func (ProductCategory) TableName() string { return "product_categories" }

type Product struct {
	BaseModel
	Title             string          `gorm:"column:title;not null" json:"title"`
	Description       string          `gorm:"column:description;type:text" json:"description"`
	DetailMD          string          `gorm:"column:detail_md;type:text" json:"detail_md"`
	CoverURL          string          `gorm:"column:cover_url" json:"cover_url"`
	BasePrice         decimal.Decimal `gorm:"column:base_price;type:numeric(10,2);not null" json:"base_price"`
	Currency          string          `gorm:"column:currency;type:varchar(10);default:CNY" json:"currency"`
	CategoryID        uuid.UUID       `gorm:"column:category_id;type:uuid;not null" json:"category_id"`
	DeliveryType      string          `gorm:"column:delivery_type;type:varchar(10);default:AUTO" json:"delivery_type"`
	LowStockThreshold int             `gorm:"column:low_stock_threshold;default:10" json:"low_stock_threshold"`
	WholesaleEnabled  bool            `gorm:"column:wholesale_enabled;default:false" json:"wholesale_enabled"`
	SpecEnabled       bool            `gorm:"column:spec_enabled;default:false" json:"spec_enabled"`
	Enabled           bool            `gorm:"column:is_enabled;default:true" json:"is_enabled"`
	InitialSales      int             `gorm:"column:initial_sales;default:0" json:"initial_sales"`
	SortOrder         int             `gorm:"column:sort_order;default:0" json:"sort_order"`
	IsDeleted         int             `gorm:"column:is_deleted;default:0" json:"is_deleted"`
}

func (Product) TableName() string { return "products" }

type ProductSpec struct {
	BaseModel
	ProductID uuid.UUID       `gorm:"column:product_id;type:uuid;not null" json:"product_id"`
	Name      string          `gorm:"column:name;not null" json:"name"`
	Price     decimal.Decimal `gorm:"column:price;type:numeric(10,2);not null" json:"price"`
	Visible   bool            `gorm:"column:is_visible;default:true" json:"is_visible"`
	SortOrder int             `gorm:"column:sort_order;default:0" json:"sort_order"`
	IsDeleted int             `gorm:"column:is_deleted;default:0" json:"is_deleted"`
}

func (ProductSpec) TableName() string { return "product_specs" }

type WholesaleRule struct {
	BaseModel
	ProductID   uuid.UUID       `gorm:"column:product_id;type:uuid;not null" json:"product_id"`
	SpecID      *uuid.UUID      `gorm:"column:spec_id;type:uuid" json:"spec_id"`
	MinQuantity int             `gorm:"column:min_quantity;not null" json:"min_quantity"`
	UnitPrice   decimal.Decimal `gorm:"column:unit_price;type:numeric(10,2);not null" json:"unit_price"`
}

func (WholesaleRule) TableName() string { return "wholesale_rules" }

type Currency struct {
	BaseModel
	Code      string `gorm:"column:code;uniqueIndex;not null" json:"code"`
	Name      string `gorm:"column:name;not null" json:"name"`
	Symbol    string `gorm:"column:symbol;not null" json:"symbol"`
	Enabled   bool   `gorm:"column:is_enabled;default:true" json:"is_enabled"`
	SortOrder int    `gorm:"column:sort_order;default:0" json:"sort_order"`
}

func (Currency) TableName() string { return "currencies" }
