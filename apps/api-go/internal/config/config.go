package config

import (
	"bytes"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	ServerPort          string
	ContextPath         string
	DBDSN               string
	JWTSecret           string
	JWTExpirationMS     int64
	PasswordPlain       bool
	UploadPath          string
	UploadURLPrefix     string
	UploadMaxSizeBytes  int64
	MailEnabled         bool
	MailHost            string
	MailPort            int
	MailUsername        string
	MailPassword        string
	MailSiteURL         string
	SeedOnBoot          bool
	SeedDemoData        bool
	SeedAdminPassword   string
	TurnstileSecretKey  string
	TurnstileSiteKey    string
	TrustedProxies      []string
	CORSAllowedOrigins  []string
	WebhookAllowedIPs   []string
	WebhookAllowedHosts []string
}

type fileConfig struct {
	Server struct {
		Port           string   `yaml:"port"`
		ContextPath    string   `yaml:"context_path"`
		TrustedProxies []string `yaml:"trusted_proxies"`
	} `yaml:"server"`
	Web struct {
		Enabled    *bool  `yaml:"enabled"`
		Port       string `yaml:"port"`
		BackendURL string `yaml:"backend_url"`
	} `yaml:"web"`
	Database struct {
		DSN      string `yaml:"dsn"`
		URL      string `yaml:"url"`
		Username string `yaml:"username"`
		Password string `yaml:"password"`
	} `yaml:"database"`
	JWT struct {
		Secret       string `yaml:"secret"`
		ExpirationMS *int64 `yaml:"expiration_ms"`
	} `yaml:"jwt"`
	Security struct {
		PasswordPlain *bool `yaml:"password_plain"`
	} `yaml:"security"`
	Upload struct {
		Path         string `yaml:"path"`
		URLPrefix    string `yaml:"url_prefix"`
		MaxSizeBytes *int64 `yaml:"max_size_bytes"`
	} `yaml:"upload"`
	Mail struct {
		Enabled  *bool  `yaml:"enabled"`
		Host     string `yaml:"host"`
		Port     *int   `yaml:"port"`
		Username string `yaml:"username"`
		Password string `yaml:"password"`
		SiteURL  string `yaml:"site_url"`
	} `yaml:"mail"`
	Seed struct {
		OnBoot        *bool  `yaml:"on_boot"`
		DemoData      *bool  `yaml:"demo_data"`
		AdminPassword string `yaml:"admin_password"`
	} `yaml:"seed"`
	Turnstile struct {
		SecretKey string `yaml:"secret_key"`
		SiteKey   string `yaml:"site_key"`
	} `yaml:"turnstile"`
	CORS struct {
		AllowedOrigins []string `yaml:"allowed_origins"`
	} `yaml:"cors"`
	Webhook struct {
		AllowedIPs   []string `yaml:"allowed_ips"`
		AllowedHosts []string `yaml:"allowed_hosts"`
	} `yaml:"webhook"`
}

func Load() (Config, error) {
	cfg := defaultConfig()

	path, err := resolveConfigPath()
	if err != nil {
		return Config{}, err
	}
	if path == "" {
		return cfg, nil
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config file %s: %w", path, err)
	}

	var parsed fileConfig
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	if err := decoder.Decode(&parsed); err != nil {
		return Config{}, fmt.Errorf("parse config file %s: %w", path, err)
	}

	applyFileConfig(&cfg, parsed)
	return cfg, nil
}

func defaultConfig() Config {
	return Config{
		ServerPort:          "8083",
		ContextPath:         "/api",
		DBDSN:               normalizeDBSource("", "jdbc:postgresql://localhost:5432/db", "postgres", "postgres"),
		JWTSecret:           "neo-key-dev-secret-key-must-be-at-least-256-bits-long-for-hs256",
		JWTExpirationMS:     86400000,
		PasswordPlain:       true,
		UploadPath:          "./uploads",
		UploadURLPrefix:     "/api/uploads",
		UploadMaxSizeBytes:  10 * 1024 * 1024,
		MailEnabled:         true,
		MailHost:            "mail.example.com",
		MailPort:            465,
		MailUsername:        "noreply@example.com",
		MailPassword:        "your_password",
		MailSiteURL:         "https://example.com",
		SeedOnBoot:          false,
		SeedDemoData:        true,
		SeedAdminPassword:   "123456#",
		TurnstileSecretKey:  "",
		TurnstileSiteKey:    "",
		TrustedProxies:      []string{"127.0.0.1", "::1", "0:0:0:0:0:0:0:1"},
		CORSAllowedOrigins:  []string{"http://localhost:3000", "http://localhost:3001"},
		WebhookAllowedIPs:   nil,
		WebhookAllowedHosts: nil,
	}
}

func resolveConfigPath() (string, error) {
	if explicit := strings.TrimSpace(os.Getenv("ORION_KEY_CONFIG")); explicit != "" {
		resolved, err := filepath.Abs(explicit)
		if err != nil {
			return "", fmt.Errorf("resolve ORION_KEY_CONFIG: %w", err)
		}
		if _, err := os.Stat(resolved); err != nil {
			return "", fmt.Errorf("config file not found: %s", resolved)
		}
		return resolved, nil
	}

	candidates := []string{
		"config/app.yaml",
		"config/app.yml",
		"app.yaml",
		"../config/app.yaml",
		"../config/app.yml",
		"../../config/app.yaml",
		"../../config/app.yml",
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			resolved, absErr := filepath.Abs(candidate)
			if absErr != nil {
				return "", fmt.Errorf("resolve config path %s: %w", candidate, absErr)
			}
			return resolved, nil
		}
	}
	return "", nil
}

func applyFileConfig(cfg *Config, parsed fileConfig) {
	if value := strings.TrimSpace(parsed.Server.Port); value != "" {
		cfg.ServerPort = value
	}
	if value := strings.TrimSpace(parsed.Server.ContextPath); value != "" {
		cfg.ContextPath = value
	}
	if parsed.Server.TrustedProxies != nil {
		cfg.TrustedProxies = cleanStrings(parsed.Server.TrustedProxies)
	}

	if strings.TrimSpace(parsed.Database.DSN) != "" || strings.TrimSpace(parsed.Database.URL) != "" || strings.TrimSpace(parsed.Database.Username) != "" || strings.TrimSpace(parsed.Database.Password) != "" {
		cfg.DBDSN = normalizeDBSource(parsed.Database.DSN, parsed.Database.URL, parsed.Database.Username, parsed.Database.Password)
	}

	if value := strings.TrimSpace(parsed.JWT.Secret); value != "" {
		cfg.JWTSecret = value
	}
	if parsed.JWT.ExpirationMS != nil {
		cfg.JWTExpirationMS = *parsed.JWT.ExpirationMS
	}

	if parsed.Security.PasswordPlain != nil {
		cfg.PasswordPlain = *parsed.Security.PasswordPlain
	}

	if value := strings.TrimSpace(parsed.Upload.Path); value != "" {
		cfg.UploadPath = value
	}
	if value := strings.TrimSpace(parsed.Upload.URLPrefix); value != "" {
		cfg.UploadURLPrefix = value
	}
	if parsed.Upload.MaxSizeBytes != nil {
		cfg.UploadMaxSizeBytes = *parsed.Upload.MaxSizeBytes
	}

	if parsed.Mail.Enabled != nil {
		cfg.MailEnabled = *parsed.Mail.Enabled
	}
	if value := strings.TrimSpace(parsed.Mail.Host); value != "" {
		cfg.MailHost = value
	}
	if parsed.Mail.Port != nil {
		cfg.MailPort = *parsed.Mail.Port
	}
	if value := strings.TrimSpace(parsed.Mail.Username); value != "" {
		cfg.MailUsername = value
	}
	if value := strings.TrimSpace(parsed.Mail.Password); value != "" {
		cfg.MailPassword = value
	}
	if value := strings.TrimSpace(parsed.Mail.SiteURL); value != "" {
		cfg.MailSiteURL = value
	}

	if parsed.Seed.OnBoot != nil {
		cfg.SeedOnBoot = *parsed.Seed.OnBoot
	}
	if parsed.Seed.DemoData != nil {
		cfg.SeedDemoData = *parsed.Seed.DemoData
	}
	if value := strings.TrimSpace(parsed.Seed.AdminPassword); value != "" {
		cfg.SeedAdminPassword = value
	}

	if value := strings.TrimSpace(parsed.Turnstile.SecretKey); value != "" {
		cfg.TurnstileSecretKey = value
	}
	if value := strings.TrimSpace(parsed.Turnstile.SiteKey); value != "" {
		cfg.TurnstileSiteKey = value
	}

	if parsed.CORS.AllowedOrigins != nil {
		cfg.CORSAllowedOrigins = cleanStrings(parsed.CORS.AllowedOrigins)
	}
	if parsed.Webhook.AllowedIPs != nil {
		cfg.WebhookAllowedIPs = cleanStrings(parsed.Webhook.AllowedIPs)
	}
	if parsed.Webhook.AllowedHosts != nil {
		cfg.WebhookAllowedHosts = cleanStrings(parsed.Webhook.AllowedHosts)
	}
}

func cleanStrings(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func normalizeDBSource(dsn, rawURL, username, password string) string {
	if strings.TrimSpace(dsn) != "" {
		return normalizeDSN(dsn)
	}
	return normalizeDBURL(rawURL, username, password)
}

func normalizeDSN(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "postgres://postgres:postgres@localhost:5432/db?sslmode=disable"
	}
	if strings.HasPrefix(raw, "jdbc:postgresql://") {
		return normalizeDBURL(raw, "postgres", "postgres")
	}
	if strings.HasPrefix(raw, "postgres://") || strings.HasPrefix(raw, "postgresql://") {
		if strings.Contains(raw, "sslmode=") {
			return raw
		}
		separator := "?"
		if strings.Contains(raw, "?") {
			separator = "&"
		}
		return raw + separator + "sslmode=disable"
	}
	return raw
}

func normalizeDBURL(raw, username, password string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "postgres://postgres:postgres@localhost:5432/db?sslmode=disable"
	}
	if strings.HasPrefix(raw, "jdbc:postgresql://") {
		trimmed := strings.TrimPrefix(raw, "jdbc:postgresql://")
		user := defaultString(username, "postgres")
		pass := defaultString(password, "postgres")
		return "postgres://" + url.UserPassword(user, pass).String() + "@" + trimmed + "?sslmode=disable"
	}
	if strings.HasPrefix(raw, "postgres://") || strings.HasPrefix(raw, "postgresql://") {
		if strings.Contains(raw, "sslmode=") {
			return raw
		}
		separator := "?"
		if strings.Contains(raw, "?") {
			separator = "&"
		}
		return raw + separator + "sslmode=disable"
	}
	return raw
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
