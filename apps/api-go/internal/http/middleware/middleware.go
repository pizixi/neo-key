package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/config"
	"github.com/neo-key/api-go/internal/model"
	"github.com/neo-key/api-go/internal/util"
	"gorm.io/gorm"
)

const currentUserKey = "currentUser"

func Cors(cfg config.Config) gin.HandlerFunc {
	corsCfg := cors.DefaultConfig()
	corsCfg.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	corsCfg.AllowHeaders = []string{"Content-Type", "Authorization", "X-Session-Token", "X-Device-Id", "X-Turnstile-Token"}
	corsCfg.ExposeHeaders = []string{"X-Session-Token"}
	if len(cfg.CORSAllowedOrigins) == 0 {
		corsCfg.AllowOriginFunc = func(string) bool { return true }
		corsCfg.AllowCredentials = false
	} else {
		corsCfg.AllowOrigins = cfg.CORSAllowedOrigins
		corsCfg.AllowCredentials = true
	}
	return cors.New(corsCfg)
}

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-Content-Type-Options", "nosniff")
		if c.Request.TLS != nil || strings.EqualFold(strings.TrimSpace(c.GetHeader("X-Forwarded-Proto")), "https") {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		c.Next()
	}
}

func JWTAuth(db *gorm.DB, jwtUtil *util.JWTUtil) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := strings.TrimSpace(c.GetHeader("Authorization"))
		if !strings.HasPrefix(header, "Bearer ") {
			c.Next()
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		claims := jwtUtil.ParseTokenSafe(token)
		if claims == nil {
			c.Next()
			return
		}
		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			c.Next()
			return
		}
		if claims.Role == model.UserRoleAdmin && requiresAdminValidation(c.Request.URL.Path) {
			var user model.User
			if err := db.Where("id = ?", userID).Take(&user).Error; err != nil || user.IsDeleted == 1 || user.Role != claims.Role {
				abortJSON(c, http.StatusUnauthorized, common.ErrorResponse(model.ErrorUnauthorized, "身份验证失败，请重新登录", nil))
				return
			}
		}
		user := &common.UserInfo{UserID: userID, Username: claims.Username, Role: claims.Role}
		c.Set(currentUserKey, user)
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), currentUserKey, user))
		c.Next()
	}
}

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := c.Get(currentUserKey); !ok {
			abortJSON(c, http.StatusUnauthorized, common.ErrorResponse(model.ErrorUnauthorized, "未登录或会话已过期，请重新登录", nil))
			return
		}
		c.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		value, ok := c.Get(currentUserKey)
		if !ok {
			abortJSON(c, http.StatusUnauthorized, common.ErrorResponse(model.ErrorUnauthorized, "未登录或会话已过期，请重新登录", nil))
			return
		}
		user, _ := value.(*common.UserInfo)
		if user == nil || user.Role != model.UserRoleAdmin {
			abortJSON(c, http.StatusForbidden, common.ErrorResponse(model.ErrorForbidden, "无权限访问", nil))
			return
		}
		c.Next()
	}
}

func Maintenance(db *gorm.DB, jwtUtil *util.JWTUtil) gin.HandlerFunc {
	type cache struct {
		enabled bool
		message string
		expires time.Time
	}
	state := &cache{}
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api/admin") || strings.HasPrefix(path, "/api/payments/webhook") || path == "/api/site/config" || strings.HasPrefix(path, "/api/auth/") || strings.HasPrefix(path, "/api/captcha") {
			c.Next()
			return
		}
		if time.Now().After(state.expires) {
			values := readConfigStrings(db, "maintenance_enabled", "maintenance_message")
			state.enabled = parseConfigBool(values["maintenance_enabled"], false)
			state.message = parseConfigString(values["maintenance_message"], "系统维护中，请稍后访问")
			state.expires = time.Now().Add(30 * time.Second)
		}
		if !state.enabled {
			c.Next()
			return
		}
		if isAdminRequest(c.GetHeader("Authorization"), jwtUtil) {
			c.Next()
			return
		}
		abortJSON(c, http.StatusServiceUnavailable, common.ErrorResponse(model.ErrorMaintenance, state.message, nil))
	}
}

func WebhookIPFilter(cfg config.Config) gin.HandlerFunc {
	staticIPs := sliceToSet(cfg.WebhookAllowedIPs)
	trusted := sliceToSet(cfg.TrustedProxies)
	var (
		mu        sync.Mutex
		domainIPs = map[string]struct{}{}
		expires   time.Time
	)
	resolveDomains := func() map[string]struct{} {
		mu.Lock()
		defer mu.Unlock()
		if time.Now().Before(expires) {
			return domainIPs
		}
		domainIPs = map[string]struct{}{}
		for _, host := range cfg.WebhookAllowedHosts {
			addrs, err := net.LookupHost(host)
			if err != nil {
				continue
			}
			for _, addr := range addrs {
				domainIPs[addr] = struct{}{}
			}
		}
		expires = time.Now().Add(5 * time.Minute)
		return domainIPs
	}
	return func(c *gin.Context) {
		if !strings.HasPrefix(c.Request.URL.Path, "/api/payments/webhook") {
			c.Next()
			return
		}
		if len(staticIPs) == 0 && len(cfg.WebhookAllowedHosts) == 0 {
			c.Next()
			return
		}
		clientIP := resolveClientIP(c, trusted)
		_, staticOK := staticIPs[clientIP]
		_, domainOK := resolveDomains()[clientIP]
		if !staticOK && !domainOK {
			// 仅告警，不阻断
		}
		c.Next()
	}
}

func RateLimit(db *gorm.DB, cfg config.Config) gin.HandlerFunc {
	type tokenBucket struct {
		capacity   int
		interval   time.Duration
		tokens     int
		lastRefill time.Time
		lastAccess time.Time
	}
	var (
		mu           sync.Mutex
		buckets      = map[string]*tokenBucket{}
		loginBuckets = map[string]*tokenBucket{}
		trusted      = sliceToSet(cfg.TrustedProxies)
		cachedLimit  = 20
		cacheExpiry  time.Time
	)
	tryConsume := func(bucket *tokenBucket) bool {
		now := time.Now()
		elapsed := now.Sub(bucket.lastRefill)
		if elapsed >= bucket.interval {
			steps := int(elapsed / bucket.interval)
			bucket.tokens += steps * bucket.capacity
			if bucket.tokens > bucket.capacity {
				bucket.tokens = bucket.capacity
			}
			bucket.lastRefill = now
		}
		bucket.lastAccess = now
		if bucket.tokens <= 0 {
			return false
		}
		bucket.tokens--
		return true
	}
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api/uploads") {
			c.Next()
			return
		}
		clientIP := resolveClientIP(c, trusted)
		mu.Lock()
		if path == "/api/auth/login" || path == "/api/auth/register" {
			key := "login:" + clientIP
			bucket := loginBuckets[key]
			if bucket == nil {
				bucket = &tokenBucket{capacity: 5, interval: time.Minute, tokens: 5, lastRefill: time.Now(), lastAccess: time.Now()}
				loginBuckets[key] = bucket
			}
			if !tryConsume(bucket) {
				mu.Unlock()
				abortJSON(c, http.StatusTooManyRequests, common.ErrorResponse(model.ErrorTooManyRequests, "登录请求过于频繁，请稍后再试", nil))
				return
			}
		}
		if time.Now().After(cacheExpiry) {
			cachedLimit = readConfigInt(db, "rate_limit_per_second", 20)
			cacheExpiry = time.Now().Add(time.Minute)
		}
		bucket := buckets[clientIP]
		if bucket == nil {
			bucket = &tokenBucket{capacity: cachedLimit, interval: time.Second, tokens: cachedLimit, lastRefill: time.Now(), lastAccess: time.Now()}
			buckets[clientIP] = bucket
		}
		if bucket.capacity != cachedLimit {
			bucket.capacity = cachedLimit
			if bucket.tokens > cachedLimit {
				bucket.tokens = cachedLimit
			}
		}
		allowed := tryConsume(bucket)
		if len(buckets) > 10000 {
			for key, item := range buckets {
				if time.Since(item.lastAccess) > time.Minute {
					delete(buckets, key)
				}
			}
		}
		if len(loginBuckets) > 5000 {
			for key, item := range loginBuckets {
				if time.Since(item.lastAccess) > 2*time.Minute {
					delete(loginBuckets, key)
				}
			}
		}
		mu.Unlock()
		if !allowed {
			abortJSON(c, http.StatusTooManyRequests, common.ErrorResponse(model.ErrorTooManyRequests, "请求过于频繁，请稍后再试", nil))
			return
		}
		c.Next()
	}
}

func DeviceRateLimit(db *gorm.DB, cfg config.Config) gin.HandlerFunc {
	type counter struct {
		windowStart time.Time
		window      time.Duration
		count       int
		lastAccess  time.Time
	}
	var (
		mu              sync.Mutex
		deviceBuckets   = map[string]*counter{}
		orderBuckets    = map[string]*counter{}
		trusted         = sliceToSet(cfg.TrustedProxies)
		deviceIDPattern = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
	)
	tryIncrement := func(bucket *counter, limit int) bool {
		now := time.Now()
		bucket.lastAccess = now
		if now.Sub(bucket.windowStart) >= bucket.window {
			bucket.windowStart = now
			bucket.count = 0
		}
		if bucket.count >= limit {
			return false
		}
		bucket.count++
		return true
	}
	return func(c *gin.Context) {
		category := classifyDeviceRateLimit(c.Request.Method, c.Request.URL.Path)
		if category == "" || !readConfigBool(db, "device_rate_limit_enabled", false) {
			c.Next()
			return
		}
		key := c.GetHeader("X-Device-Id")
		if !deviceIDPattern.MatchString(key) {
			key = resolveClientIP(c, trusted)
		}
		mu.Lock()
		if category == "TXID" {
			parts := strings.Split(c.Request.URL.Path, "/")
			if len(parts) >= 4 {
				orderKey := "txid_order:" + parts[3]
				bucket := orderBuckets[orderKey]
				if bucket == nil {
					bucket = &counter{windowStart: time.Now(), window: 24 * time.Hour, lastAccess: time.Now()}
					orderBuckets[orderKey] = bucket
				}
				if !tryIncrement(bucket, readConfigInt(db, "txid_submit_limit_per_order", 3)) {
					mu.Unlock()
					abortJSON(c, http.StatusTooManyRequests, common.ErrorResponse(model.ErrorDeviceRateLimited, "操作过于频繁，请稍后再试", nil))
					return
				}
			}
		}
		limit := map[string]int{
			"ORDER":    readConfigInt(db, "device_order_limit_per_hour", 10),
			"TXID":     readConfigInt(db, "device_txid_limit_per_hour", 5),
			"QUERY":    readConfigInt(db, "device_query_limit_per_hour", 20),
			"LOGIN":    readConfigInt(db, "device_login_limit_per_hour", 10),
			"REGISTER": readConfigInt(db, "device_register_limit_per_hour", 5),
		}[category]
		bucketKey := "device:" + key + ":" + category
		bucket := deviceBuckets[bucketKey]
		if bucket == nil {
			bucket = &counter{windowStart: time.Now(), window: time.Hour, lastAccess: time.Now()}
			deviceBuckets[bucketKey] = bucket
		}
		allowed := tryIncrement(bucket, limit)
		if len(deviceBuckets) > 10000 {
			for key, item := range deviceBuckets {
				if time.Since(item.lastAccess) > time.Hour {
					delete(deviceBuckets, key)
				}
			}
		}
		if len(orderBuckets) > 5000 {
			for key, item := range orderBuckets {
				if time.Since(item.lastAccess) > 24*time.Hour {
					delete(orderBuckets, key)
				}
			}
		}
		mu.Unlock()
		if !allowed {
			abortJSON(c, http.StatusTooManyRequests, common.ErrorResponse(model.ErrorDeviceRateLimited, "操作过于频繁，请稍后再试", nil))
			return
		}
		c.Next()
	}
}

func Turnstile(db *gorm.DB, cfg config.Config) gin.HandlerFunc {
	client := &http.Client{Timeout: 3 * time.Second}
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if c.Request.Method != http.MethodPost || !(path == "/api/orders" || path == "/api/orders/from-cart" || path == "/api/auth/login" || path == "/api/auth/register") {
			c.Next()
			return
		}
		if !readConfigBool(db, "turnstile_enabled", false) {
			c.Next()
			return
		}
		if strings.TrimSpace(cfg.TurnstileSecretKey) == "" {
			c.Next()
			return
		}
		token := strings.TrimSpace(c.GetHeader("X-Turnstile-Token"))
		if token == "" {
			abortJSON(c, http.StatusBadRequest, common.ErrorResponse(model.ErrorTurnstileFailed, "人机验证失败，请刷新页面后重试", nil))
			return
		}
		form := url.Values{}
		form.Set("secret", cfg.TurnstileSecretKey)
		form.Set("response", token)
		form.Set("remoteip", c.ClientIP())
		req, _ := http.NewRequest(http.MethodPost, "https://challenges.cloudflare.com/turnstile/v0/siteverify", bytes.NewBufferString(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := client.Do(req)
		if err != nil {
			c.Next()
			return
		}
		defer resp.Body.Close()
		var parsed map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
			c.Next()
			return
		}
		if !asBool(parsed["success"]) {
			abortJSON(c, http.StatusBadRequest, common.ErrorResponse(model.ErrorTurnstileFailed, "人机验证失败，请刷新页面后重试", nil))
			return
		}
		c.Next()
	}
}

func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		abortJSON(c, http.StatusInternalServerError, common.ErrorResponse(model.ErrorServerError, "System error, please try again later", nil))
	})
}

func CurrentUser(c *gin.Context) *common.UserInfo {
	value, ok := c.Get(currentUserKey)
	if !ok {
		return nil
	}
	user, _ := value.(*common.UserInfo)
	return user
}

func abortJSON(c *gin.Context, status int, payload common.APIResponse) {
	c.AbortWithStatusJSON(status, payload)
}

func readConfigString(db *gorm.DB, key, fallback string) string {
	var cfg model.SiteConfig
	tx := db.Where("config_key = ?", key).Limit(1).Find(&cfg)
	if tx.Error != nil || tx.RowsAffected == 0 {
		return fallback
	}
	return parseConfigString(cfg.ConfigValue, fallback)
}

func readConfigStrings(db *gorm.DB, keys ...string) map[string]string {
	result := make(map[string]string, len(keys))
	if len(keys) == 0 {
		return result
	}

	var configs []model.SiteConfig
	if err := db.Where("config_key IN ?", keys).Find(&configs).Error; err != nil {
		return result
	}

	for _, cfg := range configs {
		result[cfg.ConfigKey] = cfg.ConfigValue
	}

	return result
}

func parseConfigString(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}

func readConfigBool(db *gorm.DB, key string, fallback bool) bool {
	return parseConfigBool(readConfigString(db, key, ""), fallback)
}

func readConfigInt(db *gorm.DB, key string, fallback int) int {
	value := strings.TrimSpace(readConfigString(db, key, ""))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func parseConfigBool(value string, fallback bool) bool {
	value = strings.TrimSpace(value)
	if value == "" {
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

func sliceToSet(values []string) map[string]struct{} {
	result := map[string]struct{}{}
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			result[trimmed] = struct{}{}
		}
	}
	return result
}

func resolveClientIP(c *gin.Context, trusted map[string]struct{}) string {
	remote := c.Request.RemoteAddr
	if host, _, err := net.SplitHostPort(remote); err == nil {
		remote = host
	}
	if _, ok := trusted[remote]; ok {
		if realIP := strings.TrimSpace(c.GetHeader("X-Real-IP")); realIP != "" {
			return realIP
		}
		if xff := strings.TrimSpace(c.GetHeader("X-Forwarded-For")); xff != "" {
			parts := strings.Split(xff, ",")
			for i := len(parts) - 1; i >= 0; i-- {
				candidate := strings.TrimSpace(parts[i])
				if _, isTrusted := trusted[candidate]; !isTrusted && candidate != "" {
					return candidate
				}
			}
			return strings.TrimSpace(parts[0])
		}
	}
	return c.ClientIP()
}

func isAdminRequest(header string, jwtUtil *util.JWTUtil) bool {
	if !strings.HasPrefix(strings.TrimSpace(header), "Bearer ") {
		return false
	}
	claims := jwtUtil.ParseTokenSafe(strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")))
	return claims != nil && claims.Role == model.UserRoleAdmin
}

func requiresAdminValidation(path string) bool {
	return strings.HasPrefix(path, "/api/admin") || strings.HasPrefix(path, "/api/upload/")
}

func classifyDeviceRateLimit(method, path string) string {
	if method == http.MethodPost {
		switch path {
		case "/api/orders", "/api/orders/from-cart":
			return "ORDER"
		case "/api/orders/query", "/api/orders/deliver":
			return "QUERY"
		case "/api/auth/login":
			return "LOGIN"
		case "/api/auth/register":
			return "REGISTER"
		}
		if regexp.MustCompile(`^/api/orders/[^/]+/txid-verify$`).MatchString(path) {
			return "TXID"
		}
	}
	if method == http.MethodGet && regexp.MustCompile(`^/api/orders/[^/]+/export$`).MatchString(path) {
		return "QUERY"
	}
	return ""
}

func asBool(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(v, "true")
	default:
		return false
	}
}
