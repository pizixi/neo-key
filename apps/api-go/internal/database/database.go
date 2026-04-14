package database

import (
	"time"

	"github.com/neo-key/api-go/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Open(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.ProductCategory{},
		&model.Product{},
		&model.ProductSpec{},
		&model.WholesaleRule{},
		&model.CartItem{},
		&model.Order{},
		&model.OrderItem{},
		&model.CardKey{},
		&model.CardImportBatch{},
		&model.PaymentChannel{},
		&model.SiteConfig{},
		&model.Currency{},
		&model.PointsLog{},
		&model.VisitStats{},
		&model.OperationLog{},
		&model.UnmatchedTransaction{},
		&model.WebhookEvent{},
	)
}

func RunStartupMigrations(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
			UPDATE orders
			SET usdt_tx_id = NULL
			WHERE usdt_tx_id = ''
		`).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			UPDATE orders
			SET idempotency_key = NULL
			WHERE idempotency_key = ''
		`).Error; err != nil {
			return err
		}
		return tx.Exec(`
			UPDATE products
			SET spec_enabled = true
			WHERE spec_enabled = false
			  AND is_deleted = 0
			  AND EXISTS (
			    SELECT 1 FROM product_specs
			    WHERE product_specs.product_id = products.id
			      AND product_specs.is_deleted = 0
			  )
		`).Error
	})
}

func DateOnly(day time.Time) time.Time {
	y, m, d := day.In(time.Local).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}
