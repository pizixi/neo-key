package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/config"
	"github.com/neo-key/api-go/internal/database"
	"github.com/neo-key/api-go/internal/model"
	"github.com/neo-key/api-go/internal/util"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Dependencies struct {
	DB       *gorm.DB
	Config   config.Config
	JWT      *util.JWTUtil
	Password *util.PasswordUtil
	Captcha  *util.CaptchaUtil
}

type Services struct {
	Auth         *AuthService
	User         *UserService
	Category     *CategoryService
	Product      *ProductService
	Cart         *CartService
	Payment      *PaymentService
	Order        *OrderService
	Delivery     *DeliveryService
	SiteConfig   *SiteConfigService
	Risk         *RiskService
	Dashboard    *DashboardService
	Visit        *VisitService
	OperationLog *OperationLogService
	AdminUser    *AdminUserService
	AdminOrder   *AdminOrderService
	AdminCardKey *AdminCardKeyService
	AdminPayment *AdminPaymentService
	TXID         *TXIDService
	Webhook      *WebhookService
	Email        *EmailService
}

type baseService struct {
	db  *gorm.DB
	cfg config.Config
}

func newBase(deps Dependencies) baseService {
	return baseService{db: deps.DB, cfg: deps.Config}
}

func NewServices(deps Dependencies) *Services {
	s := &Services{}

	s.OperationLog = &OperationLogService{baseService: newBase(deps)}
	s.SiteConfig = &SiteConfigService{baseService: newBase(deps)}
	s.Risk = &RiskService{baseService: newBase(deps)}
	s.Dashboard = &DashboardService{baseService: newBase(deps)}
	s.Visit = &VisitService{baseService: newBase(deps), currentDate: database.DateOnly(time.Now()), todayIPs: map[string]struct{}{}}
	s.Category = &CategoryService{baseService: newBase(deps)}
	s.Product = &ProductService{baseService: newBase(deps)}
	s.Cart = &CartService{baseService: newBase(deps)}
	s.AdminPayment = &AdminPaymentService{baseService: newBase(deps)}
	s.Email = &EmailService{baseService: newBase(deps)}
	s.Payment = &PaymentService{baseService: newBase(deps)}
	s.TXID = &TXIDService{baseService: newBase(deps)}
	s.Webhook = &WebhookService{baseService: newBase(deps)}
	s.Order = &OrderService{baseService: newBase(deps)}
	s.Delivery = &DeliveryService{baseService: newBase(deps)}
	s.Auth = &AuthService{
		baseService: newBase(deps),
		jwt:         deps.JWT,
		password:    deps.Password,
		captcha:     deps.Captcha,
		cart:        s.Cart,
	}
	s.User = &UserService{baseService: newBase(deps), password: deps.Password}
	s.AdminUser = &AdminUserService{baseService: newBase(deps)}
	s.AdminOrder = &AdminOrderService{baseService: newBase(deps)}
	s.AdminCardKey = &AdminCardKeyService{baseService: newBase(deps)}

	s.Email.siteURL = deps.Config.MailSiteURL
	s.Email.enabled = deps.Config.MailEnabled
	s.Email.from = deps.Config.MailUsername

	s.Payment.email = s.Email
	s.Payment.product = s.Product
	s.Payment.order = s.Order
	s.Payment.txid = s.TXID

	s.Order.payment = s.Payment
	s.Order.product = s.Product

	s.Delivery.email = s.Email

	s.Webhook.payment = s.Payment
	s.Webhook.txid = s.TXID

	return s
}

func asString(value any) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	case fmt.Stringer:
		return v.String()
	default:
		return fmt.Sprint(v)
	}
}

func nullableString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func asBool(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(v, "true")
	case float64:
		return v != 0
	case int:
		return v != 0
	default:
		return false
	}
}

func asInt(value any) int {
	switch v := value.(type) {
	case int:
		return v
	case int32:
		return int(v)
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		i, _ := strconv.Atoi(v)
		return i
	default:
		return 0
	}
}

func asUUID(value any) (uuid.UUID, error) {
	switch v := value.(type) {
	case uuid.UUID:
		return v, nil
	case string:
		return uuid.Parse(strings.TrimSpace(v))
	case map[string]any:
		for _, key := range []string{"id", "value", "category_id", "product_id", "spec_id"} {
			if nested, ok := v[key]; ok {
				return asUUID(nested)
			}
		}
	case map[any]any:
		for _, key := range []string{"id", "value", "category_id", "product_id", "spec_id"} {
			if nested, ok := v[key]; ok {
				return asUUID(nested)
			}
		}
	default:
		return uuid.Nil, errors.New("invalid uuid")
	}
	return uuid.Nil, errors.New("invalid uuid")
}

func asOptionalUUID(value any) (*uuid.UUID, error) {
	if value == nil {
		return nil, nil
	}
	str := strings.TrimSpace(asString(value))
	if str == "" {
		return nil, nil
	}
	id, err := uuid.Parse(str)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func asDecimal(value any) (decimal.Decimal, error) {
	switch v := value.(type) {
	case decimal.Decimal:
		return v, nil
	case string:
		return decimal.NewFromString(v)
	default:
		return decimal.NewFromString(asString(v))
	}
}

func mustDecimal(value string) decimal.Decimal {
	d, err := decimal.NewFromString(value)
	if err != nil {
		return decimal.Zero
	}
	return d
}

func mapAny[T any](items []T, fn func(T) any) []any {
	result := make([]any, 0, len(items))
	for _, item := range items {
		result = append(result, fn(item))
	}
	return result
}

func pageLimit(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	return page, pageSize
}

func (b baseService) getConfig(key string) (string, bool) {
	var cfg model.SiteConfig
	tx := b.db.Where("config_key = ?", key).Limit(1).Find(&cfg)
	err := tx.Error
	if err != nil {
		return "", false
	}
	if tx.RowsAffected == 0 {
		return "", false
	}
	return cfg.ConfigValue, true
}

func (b baseService) getConfigInt(key string, fallback int) int {
	value, ok := b.getConfig(key)
	if !ok {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func (b baseService) getConfigBool(key string, fallback bool) bool {
	value, ok := b.getConfig(key)
	if !ok {
		return fallback
	}
	if strings.EqualFold(value, "true") {
		return true
	}
	if strings.EqualFold(value, "false") {
		return false
	}
	return fallback
}

func (b baseService) saveConfig(tx *gorm.DB, key, value, group string) error {
	var cfg model.SiteConfig
	err := tx.Where("config_key = ?", key).Take(&cfg).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		cfg = model.SiteConfig{ConfigKey: key, ConfigGroup: group}
	}
	cfg.ConfigValue = value
	if cfg.ConfigGroup == "" {
		cfg.ConfigGroup = group
	}
	return tx.Save(&cfg).Error
}

func lockOrder(tx *gorm.DB, orderID uuid.UUID) (*model.Order, error) {
	var order model.Order
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", orderID).Take(&order).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func normalizeKeyword(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return "%" + strings.ToLower(value) + "%"
}

func parseJSONMap(value string) map[string]any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	var result map[string]any
	if err := json.Unmarshal([]byte(value), &result); err != nil {
		return nil
	}
	return result
}

func toJSONString(value any) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			return ""
		}
		return string(raw)
	}
}

func maskSensitiveConfig(cfg map[string]any) map[string]any {
	if cfg == nil {
		return nil
	}
	result := make(map[string]any, len(cfg))
	for key, value := range cfg {
		str := asString(value)
		switch key {
		case "api_token", "key", "secret", "password", "private_key":
			if str == "" {
				result[key] = value
				continue
			}
			if len(str) <= 8 {
				keep := 2
				if len(str) < keep {
					keep = len(str)
				}
				result[key] = str[:keep] + "****"
				continue
			}
			result[key] = str[:4] + "****" + str[len(str)-2:]
		default:
			result[key] = value
		}
	}
	return result
}

func mergeConfigData(newValue any, existing string) string {
	updated := parseJSONMap(toJSONString(newValue))
	if updated == nil {
		return toJSONString(newValue)
	}
	old := parseJSONMap(existing)
	for _, key := range []string{"api_token", "key", "secret", "password", "private_key"} {
		if value, ok := updated[key]; ok && strings.Contains(asString(value), "****") && old != nil {
			if original, exists := old[key]; exists {
				updated[key] = original
			}
		}
	}
	return toJSONString(updated)
}

func ensureDir(path string) error {
	resolved := path
	if !filepath.IsAbs(resolved) {
		cwd, _ := os.Getwd()
		resolved = filepath.Join(cwd, resolved)
	}
	return os.MkdirAll(resolved, 0o755)
}

func decimalToIntFloor(value decimal.Decimal) int {
	f, _ := value.Floor().Float64()
	return int(math.Floor(f))
}

func nowDateOnly() time.Time {
	return database.DateOnly(time.Now())
}

func ctxUser(ctx context.Context) *common.UserInfo {
	user, _ := ctx.Value(contextUserKey{}).(*common.UserInfo)
	return user
}

type contextUserKey struct{}

func withUser(ctx context.Context, user *common.UserInfo) context.Context {
	return context.WithValue(ctx, contextUserKey{}, user)
}

func logWarn(format string, args ...any) {
	log.Printf("[WARN] "+format, args...)
}

func logInfo(format string, args ...any) {
	log.Printf("[INFO] "+format, args...)
}

func stringsTrim(value string) string {
	return strings.TrimSpace(value)
}
