package service

import (
	"regexp"
	"strconv"

	"github.com/neo-key/api-go/internal/model"
	"gorm.io/gorm"
)

type SiteConfigService struct {
	baseService
}

var publicSiteKeys = []string{
	"site_name", "site_slogan", "site_description", "logo_url", "favicon_url",
	"announcement_enabled", "announcement", "popup_enabled", "popup_content",
	"contact_email", "contact_telegram", "contact_telegram_group", "points_enabled", "points_rate",
	"maintenance_enabled", "maintenance_message", "footer_text", "github_url", "custom_css",
}

var editableSiteKeys = map[string]struct{}{
	"site_name": {}, "site_slogan": {}, "site_description": {}, "logo_url": {}, "favicon_url": {},
	"announcement_enabled": {}, "announcement": {}, "popup_enabled": {}, "popup_content": {},
	"contact_email": {}, "contact_telegram": {}, "contact_telegram_group": {},
	"points_enabled": {}, "points_rate": {},
	"maintenance_enabled": {}, "maintenance_message": {},
	"footer_text": {}, "github_url": {}, "custom_css": {},
	"order_expire_minutes": {}, "max_pending_orders_per_user": {}, "max_pending_orders_per_ip": {},
	"rate_limit_per_second": {},
}

var dangerousCSSPattern = regexp.MustCompile(`(?i)(expression\s*\(|javascript\s*:|@import\s|\\00|behavior\s*:|-moz-binding\s*:|url\s*\(\s*["']?\s*javascript)`)

func (s *SiteConfigService) GetPublicConfig() (map[string]any, error) {
	values, err := s.loadConfigValues(publicSiteKeys)
	if err != nil {
		return nil, err
	}

	result := make(map[string]any)
	for _, key := range publicSiteKeys {
		value, ok := values[key]
		if !ok {
			continue
		}
		switch key {
		case "points_rate":
			if parsed, err := strconv.Atoi(value); err == nil {
				result[key] = parsed
			} else {
				result[key] = value
			}
		default:
			if value == "true" || value == "false" {
				result[key] = value == "true"
			} else {
				result[key] = value
			}
		}
	}
	if customCSS, ok := result["custom_css"].(string); ok {
		result["custom_css"] = sanitizeCSS(customCSS)
	}
	if s.getConfigBool("turnstile_enabled", false) && stringsTrim(s.cfg.TurnstileSiteKey) != "" {
		result["turnstile_site_key"] = s.cfg.TurnstileSiteKey
	}
	return result, nil
}

func (s *SiteConfigService) loadConfigValues(keys []string) (map[string]string, error) {
	result := make(map[string]string, len(keys))
	if len(keys) == 0 {
		return result, nil
	}

	var configs []model.SiteConfig
	if err := s.db.Where("config_key IN ?", keys).Find(&configs).Error; err != nil {
		return nil, err
	}

	for _, cfg := range configs {
		result[cfg.ConfigKey] = cfg.ConfigValue
	}

	return result, nil
}

func (s *SiteConfigService) GetAll() ([]any, error) {
	var configs []model.SiteConfig
	if err := s.db.Order("config_group ASC, config_key ASC").Find(&configs).Error; err != nil {
		return nil, err
	}
	return mapAny(configs, func(cfg model.SiteConfig) any {
		return map[string]any{
			"config_key":   cfg.ConfigKey,
			"config_value": cfg.ConfigValue,
			"config_group": cfg.ConfigGroup,
		}
	}), nil
}

func (s *SiteConfigService) Update(configs []map[string]string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		for _, item := range configs {
			key := item["config_key"]
			if _, ok := editableSiteKeys[key]; !ok {
				continue
			}
			value := item["config_value"]
			if key == "custom_css" {
				value = sanitizeCSS(value)
			}
			if err := s.saveConfig(tx, key, value, "site"); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *SiteConfigService) ToggleMaintenance(enabled bool) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		return s.saveConfig(tx, "maintenance_enabled", strconv.FormatBool(enabled), "site")
	})
}

func sanitizeCSS(input string) string {
	clean := regexp.MustCompile(`<[^>]*>`).ReplaceAllString(input, "")
	return dangerousCSSPattern.ReplaceAllString(clean, "/* blocked */")
}
