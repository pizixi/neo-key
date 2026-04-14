package seed

import (
	"errors"

	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/model"
	"github.com/neo-key/api-go/internal/util"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Options struct {
	IncludeDemoData bool
	AdminPassword   string
}

type categorySeed struct {
	ID        uuid.UUID
	Name      string
	SortOrder int
}

type productSeed struct {
	ID                uuid.UUID
	Title             string
	Description       string
	BasePrice         decimal.Decimal
	CategoryName      string
	LowStockThreshold int
	WholesaleEnabled  bool
	SortOrder         int
}

type cardKeySeed struct {
	ProductTitle string
	Content      string
}

var (
	defaultAdminUsername = "admin"
	defaultAdminEmail    = "admin@orionkey.com"

	siteConfigs = []model.SiteConfig{
		{ConfigKey: "site_name", ConfigValue: "AI发卡商铺", ConfigGroup: "site"},
		{ConfigKey: "site_slogan", ConfigValue: "Instant Keys, Anytime", ConfigGroup: "site"},
		{ConfigKey: "site_description", ConfigValue: "即刻解锁 AI 潜能 · Gemini / ChatGPT / Claude 一键获取 ·  极速发货", ConfigGroup: "site"},
		{ConfigKey: "footer_text", ConfigValue: "由开源 Neo Key 提供服务", ConfigGroup: "site"},
		{ConfigKey: "github_url", ConfigValue: "https://github.com/RivenLau/neo-key", ConfigGroup: "site"},
		{ConfigKey: "points_enabled", ConfigValue: "false", ConfigGroup: "site"},
		{ConfigKey: "points_rate", ConfigValue: "1", ConfigGroup: "site"},
		{ConfigKey: "maintenance_enabled", ConfigValue: "false", ConfigGroup: "site"},
		{ConfigKey: "announcement_enabled", ConfigValue: "false", ConfigGroup: "site"},
		{ConfigKey: "popup_enabled", ConfigValue: "false", ConfigGroup: "site"},
		{ConfigKey: "rate_limit_per_second", ConfigValue: "25", ConfigGroup: "risk"},
		{ConfigKey: "login_attempt_limit", ConfigValue: "10", ConfigGroup: "risk"},
		{ConfigKey: "max_purchase_per_user", ConfigValue: "50", ConfigGroup: "risk"},
		{ConfigKey: "max_pending_orders_per_ip", ConfigValue: "5", ConfigGroup: "risk"},
		{ConfigKey: "max_pending_orders_per_user", ConfigValue: "5", ConfigGroup: "risk"},
		{ConfigKey: "order_expire_minutes", ConfigValue: "15", ConfigGroup: "risk"},
		{ConfigKey: "turnstile_enabled", ConfigValue: "false", ConfigGroup: "risk"},
		{ConfigKey: "device_rate_limit_enabled", ConfigValue: "false", ConfigGroup: "risk"},
		{ConfigKey: "device_order_limit_per_hour", ConfigValue: "15", ConfigGroup: "risk"},
		{ConfigKey: "device_txid_limit_per_hour", ConfigValue: "5", ConfigGroup: "risk"},
		{ConfigKey: "txid_submit_limit_per_order", ConfigValue: "3", ConfigGroup: "risk"},
		{ConfigKey: "device_query_limit_per_hour", ConfigValue: "50", ConfigGroup: "risk"},
		{ConfigKey: "device_login_limit_per_hour", ConfigValue: "10", ConfigGroup: "risk"},
		{ConfigKey: "device_register_limit_per_hour", ConfigValue: "10", ConfigGroup: "risk"},
	}

	currencies = []model.Currency{
		{Code: "CNY", Name: "人民币", Symbol: "¥", Enabled: true, SortOrder: 1},
		{Code: "USD", Name: "美元", Symbol: "$", Enabled: true, SortOrder: 2},
		{Code: "USDT", Name: "USDT (TRC-20)", Symbol: "₮", Enabled: true, SortOrder: 3},
		{Code: "EUR", Name: "欧元", Symbol: "€", Enabled: true, SortOrder: 4},
		{Code: "GBP", Name: "英镑", Symbol: "£", Enabled: true, SortOrder: 5},
	}

	demoCategories = []categorySeed{
		{ID: uuid.MustParse("a0000000-0000-0000-0000-000000000001"), Name: "游戏充值", SortOrder: 1},
		{ID: uuid.MustParse("a0000000-0000-0000-0000-000000000002"), Name: "软件激活", SortOrder: 2},
		{ID: uuid.MustParse("a0000000-0000-0000-0000-000000000003"), Name: "会员订阅", SortOrder: 3},
	}

	demoProducts = []productSeed{
		{
			ID:                uuid.MustParse("b0000000-0000-0000-0000-000000000001"),
			Title:             "Steam 50元充值卡",
			Description:       "Steam 平台50元面值充值卡，购买后即时发送卡密，请在Steam客户端激活使用。",
			BasePrice:         decimal.RequireFromString("50.00"),
			CategoryName:      "游戏充值",
			LowStockThreshold: 5,
			WholesaleEnabled:  false,
			SortOrder:         1,
		},
		{
			ID:                uuid.MustParse("b0000000-0000-0000-0000-000000000002"),
			Title:             "Steam 100元充值卡",
			Description:       "Steam 平台100元面值充值卡，购买后即时发送卡密。",
			BasePrice:         decimal.RequireFromString("100.00"),
			CategoryName:      "游戏充值",
			LowStockThreshold: 5,
			WholesaleEnabled:  false,
			SortOrder:         2,
		},
		{
			ID:                uuid.MustParse("b0000000-0000-0000-0000-000000000003"),
			Title:             "Windows 11 Pro 激活码",
			Description:       "Windows 11 专业版正版激活码，支持全新安装和升级激活，永久有效。",
			BasePrice:         decimal.RequireFromString("298.00"),
			CategoryName:      "软件激活",
			LowStockThreshold: 3,
			WholesaleEnabled:  true,
			SortOrder:         1,
		},
		{
			ID:                uuid.MustParse("b0000000-0000-0000-0000-000000000004"),
			Title:             "Office 365 一年订阅",
			Description:       "Microsoft 365 个人版一年订阅激活码，含 Word/Excel/PowerPoint 全套。",
			BasePrice:         decimal.RequireFromString("399.00"),
			CategoryName:      "软件激活",
			LowStockThreshold: 3,
			WholesaleEnabled:  false,
			SortOrder:         2,
		},
		{
			ID:                uuid.MustParse("b0000000-0000-0000-0000-000000000005"),
			Title:             "Netflix 高级会员月卡",
			Description:       "Netflix Premium 高级会员一个月，支持4K HDR，最多4台设备同时观看。",
			BasePrice:         decimal.RequireFromString("89.00"),
			CategoryName:      "会员订阅",
			LowStockThreshold: 5,
			WholesaleEnabled:  false,
			SortOrder:         1,
		},
		{
			ID:                uuid.MustParse("b0000000-0000-0000-0000-000000000006"),
			Title:             "Spotify 会员季卡",
			Description:       "Spotify Premium 三个月会员卡，无广告畅听，支持离线下载。",
			BasePrice:         decimal.RequireFromString("78.00"),
			CategoryName:      "会员订阅",
			LowStockThreshold: 5,
			WholesaleEnabled:  false,
			SortOrder:         2,
		},
	}

	demoCardKeys = []cardKeySeed{
		{ProductTitle: "Steam 50元充值卡", Content: "STEAM50-TEST-1"},
		{ProductTitle: "Steam 50元充值卡", Content: "STEAM50-TEST-2"},
		{ProductTitle: "Steam 50元充值卡", Content: "STEAM50-TEST-3"},
		{ProductTitle: "Steam 100元充值卡", Content: "STEAM100-TEST-1"},
		{ProductTitle: "Steam 100元充值卡", Content: "STEAM100-TEST-2"},
		{ProductTitle: "Steam 100元充值卡", Content: "STEAM100-TEST-3"},
		{ProductTitle: "Windows 11 Pro 激活码", Content: "WIN11PRO-TEST-1"},
		{ProductTitle: "Windows 11 Pro 激活码", Content: "WIN11PRO-TEST-2"},
		{ProductTitle: "Windows 11 Pro 激活码", Content: "WIN11PRO-TEST-3"},
		{ProductTitle: "Office 365 一年订阅", Content: "OFFICE365-TEST-1"},
		{ProductTitle: "Office 365 一年订阅", Content: "OFFICE365-TEST-2"},
		{ProductTitle: "Office 365 一年订阅", Content: "OFFICE365-TEST-3"},
		{ProductTitle: "Netflix 高级会员月卡", Content: "NETFLIX-TEST-1"},
		{ProductTitle: "Netflix 高级会员月卡", Content: "NETFLIX-TEST-2"},
		{ProductTitle: "Netflix 高级会员月卡", Content: "NETFLIX-TEST-3"},
		{ProductTitle: "Spotify 会员季卡", Content: "SPOTIFY-TEST-1"},
		{ProductTitle: "Spotify 会员季卡", Content: "SPOTIFY-TEST-2"},
		{ProductTitle: "Spotify 会员季卡", Content: "SPOTIFY-TEST-3"},
	}
)

func Run(db *gorm.DB, passwordUtil *util.PasswordUtil, options Options) error {
	adminPassword := options.AdminPassword
	if adminPassword == "" {
		adminPassword = "123456#"
	}

	return db.Transaction(func(tx *gorm.DB) error {
		if err := seedAdmin(tx, passwordUtil, adminPassword); err != nil {
			return err
		}
		if err := seedSiteConfigs(tx); err != nil {
			return err
		}
		if err := seedCurrencies(tx); err != nil {
			return err
		}
		if !options.IncludeDemoData {
			return nil
		}
		if err := seedDemoCatalog(tx); err != nil {
			return err
		}
		return seedDemoCardKeys(tx)
	})
}

func seedAdmin(tx *gorm.DB, passwordUtil *util.PasswordUtil, rawPassword string) error {
	var existing model.User
	err := tx.Where("username = ?", defaultAdminUsername).Take(&existing).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	encoded, err := passwordUtil.Encode(rawPassword)
	if err != nil {
		return err
	}

	admin := model.User{
		Username:            defaultAdminUsername,
		Email:               defaultAdminEmail,
		PasswordHash:        encoded,
		Role:                model.UserRoleAdmin,
		Points:              0,
		IsDeleted:           0,
		FailedLoginAttempts: 0,
	}
	return tx.Create(&admin).Error
}

func seedSiteConfigs(tx *gorm.DB) error {
	for _, item := range siteConfigs {
		var existing model.SiteConfig
		err := tx.Where("config_key = ?", item.ConfigKey).Take(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Create(&item).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedCurrencies(tx *gorm.DB) error {
	for _, item := range currencies {
		var existing model.Currency
		err := tx.Where("code = ?", item.Code).Take(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Create(&item).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedDemoCatalog(tx *gorm.DB) error {
	categoryIDs := make(map[string]uuid.UUID, len(demoCategories))
	for _, item := range demoCategories {
		category, err := ensureCategory(tx, item)
		if err != nil {
			return err
		}
		categoryIDs[item.Name] = category.ID
	}

	for _, item := range demoProducts {
		if _, err := ensureProduct(tx, item, categoryIDs[item.CategoryName]); err != nil {
			return err
		}
	}
	return nil
}

func seedDemoCardKeys(tx *gorm.DB) error {
	productIDs := make(map[string]uuid.UUID, len(demoProducts))
	for _, item := range demoProducts {
		var product model.Product
		if err := tx.Where("title = ?", item.Title).Take(&product).Error; err != nil {
			return err
		}
		productIDs[item.Title] = product.ID
	}

	for _, item := range demoCardKeys {
		productID, ok := productIDs[item.ProductTitle]
		if !ok {
			continue
		}
		var existing model.CardKey
		err := tx.Where("product_id = ? AND content = ?", productID, item.Content).Take(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		cardKey := model.CardKey{
			ProductID: productID,
			Content:   item.Content,
			Status:    model.CardKeyStatusAvailable,
		}
		if err := tx.Create(&cardKey).Error; err != nil {
			return err
		}
	}
	return nil
}

func ensureCategory(tx *gorm.DB, item categorySeed) (model.ProductCategory, error) {
	var category model.ProductCategory
	err := tx.Where("name = ?", item.Name).Take(&category).Error
	if err == nil {
		return category, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ProductCategory{}, err
	}
	category = model.ProductCategory{
		BaseModel: model.BaseModel{ID: item.ID},
		Name:      item.Name,
		SortOrder: item.SortOrder,
		IsDeleted: 0,
	}
	return category, tx.Create(&category).Error
}

func ensureProduct(tx *gorm.DB, item productSeed, categoryID uuid.UUID) (model.Product, error) {
	var product model.Product
	err := tx.Where("title = ?", item.Title).Take(&product).Error
	if err == nil {
		return product, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Product{}, err
	}
	product = model.Product{
		BaseModel:         model.BaseModel{ID: item.ID},
		Title:             item.Title,
		Description:       item.Description,
		BasePrice:         item.BasePrice,
		Currency:          "CNY",
		CategoryID:        categoryID,
		DeliveryType:      "AUTO",
		LowStockThreshold: item.LowStockThreshold,
		WholesaleEnabled:  item.WholesaleEnabled,
		SpecEnabled:       false,
		Enabled:           true,
		SortOrder:         item.SortOrder,
		IsDeleted:         0,
	}
	return product, tx.Create(&product).Error
}
