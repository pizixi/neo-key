package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/neo-key/api-go/internal/config"
	"github.com/neo-key/api-go/internal/database"
	"github.com/neo-key/api-go/internal/http/handler"
	"github.com/neo-key/api-go/internal/http/router"
	"github.com/neo-key/api-go/internal/seed"
	"github.com/neo-key/api-go/internal/service"
	"github.com/neo-key/api-go/internal/util"
	"gorm.io/gorm"
)

type App struct {
	Config   config.Config
	DB       *gorm.DB
	Engine   *gin.Engine
	Services *service.Services
}

func Bootstrap(ctx context.Context) (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	db, err := database.Open(cfg.DBDSN)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := database.AutoMigrate(db); err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}
	if err := database.RunStartupMigrations(db); err != nil {
		return nil, fmt.Errorf("startup migration: %w", err)
	}
	if err := ensureUploadDir(cfg.UploadPath); err != nil {
		return nil, fmt.Errorf("ensure upload dir: %w", err)
	}

	jwtUtil := util.NewJWTUtil(cfg.JWTSecret, cfg.JWTExpirationMS)
	passwordUtil := util.NewPasswordUtil(cfg.PasswordPlain)
	captchaUtil := util.NewCaptchaUtil()
	if cfg.SeedOnBoot {
		if err := seed.Run(db, passwordUtil, seed.Options{
			IncludeDemoData: cfg.SeedDemoData,
			AdminPassword:   cfg.SeedAdminPassword,
		}); err != nil {
			return nil, fmt.Errorf("seed database: %w", err)
		}
	}

	services := service.NewServices(service.Dependencies{
		DB:       db,
		Config:   cfg,
		JWT:      jwtUtil,
		Password: passwordUtil,
		Captcha:  captchaUtil,
	})
	services.Order.StartExpireLoop(ctx)

	httpHandler := &handler.Handler{
		Config:   cfg,
		DB:       db,
		Services: services,
		JWT:      jwtUtil,
	}
	engine, err := router.New(cfg, db, httpHandler, jwtUtil)
	if err != nil {
		return nil, fmt.Errorf("build router: %w", err)
	}

	return &App{
		Config:   cfg,
		DB:       db,
		Engine:   engine,
		Services: services,
	}, nil
}

func (a *App) Close() error {
	if a == nil || a.DB == nil {
		return nil
	}
	sqlDB, err := a.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func ensureUploadDir(path string) error {
	if path == "" {
		return nil
	}
	resolved := path
	if !filepath.IsAbs(resolved) {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		resolved = filepath.Join(cwd, resolved)
	}
	return os.MkdirAll(resolved, 0o755)
}
