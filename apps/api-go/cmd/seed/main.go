package main

import (
	"log"

	"github.com/neo-key/api-go/internal/config"
	"github.com/neo-key/api-go/internal/database"
	"github.com/neo-key/api-go/internal/seed"
	"github.com/neo-key/api-go/internal/util"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	db, err := database.Open(cfg.DBDSN)
	if err != nil {
		log.Fatalf("open database failed: %v", err)
	}
	defer func() {
		sqlDB, sqlErr := db.DB()
		if sqlErr == nil {
			_ = sqlDB.Close()
		}
	}()

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}
	if err := database.RunStartupMigrations(db); err != nil {
		log.Fatalf("startup migration failed: %v", err)
	}

	passwordUtil := util.NewPasswordUtil(cfg.PasswordPlain)
	if err := seed.Run(db, passwordUtil, seed.Options{
		IncludeDemoData: cfg.SeedDemoData,
		AdminPassword:   cfg.SeedAdminPassword,
	}); err != nil {
		log.Fatalf("seed failed: %v", err)
	}

	log.Printf("seed completed (demo_data=%v)", cfg.SeedDemoData)
}
