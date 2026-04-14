package router

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/config"
	"github.com/neo-key/api-go/internal/http/frontend"
	"github.com/neo-key/api-go/internal/http/handler"
	"github.com/neo-key/api-go/internal/http/middleware"
	"github.com/neo-key/api-go/internal/model"
	"github.com/neo-key/api-go/internal/util"
	"gorm.io/gorm"
)

func New(cfg config.Config, db *gorm.DB, h *handler.Handler, jwtUtil *util.JWTUtil) (*gin.Engine, error) {
	engine := gin.New()
	engine.MaxMultipartMemory = cfg.UploadMaxSizeBytes
	engine.Use(gin.Logger())
	engine.Use(middleware.Recovery())
	engine.Use(middleware.SecurityHeaders())
	engine.Use(middleware.Cors(cfg))

	if err := engine.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, err
	}

	uploadsDir, err := filepath.Abs(cfg.UploadPath)
	if err != nil {
		return nil, err
	}
	engine.Static(cfg.UploadURLPrefix, uploadsDir)

	api := engine.Group(cfg.ContextPath)
	api.Use(middleware.WebhookIPFilter(cfg))
	api.Use(middleware.JWTAuth(db, jwtUtil))
	api.Use(middleware.Maintenance(db, jwtUtil))
	api.Use(middleware.RateLimit(db, cfg))
	api.Use(middleware.DeviceRateLimit(db, cfg))
	api.Use(middleware.Turnstile(db, cfg))

	auth := api.Group("/auth")
	auth.GET("/captcha", handler.Wrap(h.GetCaptcha))
	auth.POST("/register", handler.Wrap(h.Register))
	auth.POST("/login", handler.Wrap(h.Login))
	auth.POST("/logout", middleware.RequireAuth(), handler.Wrap(h.Logout))

	user := api.Group("/user", middleware.RequireAuth())
	user.GET("/profile", handler.Wrap(h.UserProfile))
	user.PUT("/password", handler.Wrap(h.ChangePassword))
	user.GET("/orders", handler.Wrap(h.UserOrders))
	user.GET("/points", handler.Wrap(h.UserPoints))

	api.GET("/categories", handler.Wrap(h.Categories))
	api.GET("/products", handler.Wrap(h.Products))
	api.GET("/products/:id", handler.Wrap(h.ProductDetail))
	api.GET("/currencies", handler.Wrap(h.PublicCurrencies))
	api.GET("/site/config", handler.Wrap(h.PublicSiteConfig))
	api.GET("/payment-channels", handler.Wrap(h.PublicPaymentChannels))

	cart := api.Group("/cart")
	cart.GET("", handler.Wrap(h.CartGet))
	cart.POST("/items", handler.Wrap(h.CartAdd))
	cart.PUT("/items/:id", handler.Wrap(h.CartUpdate))
	cart.DELETE("/items/:id", handler.Wrap(h.CartDelete))

	orders := api.Group("/orders")
	orders.POST("", handler.Wrap(h.CreateOrder))
	orders.POST("/from-cart", handler.Wrap(h.CreateCartOrder))
	orders.GET("/:id/status", handler.Wrap(h.OrderStatus))
	orders.POST("/:id/refresh", handler.Wrap(h.RefreshOrderStatus))
	orders.POST("/query", handler.Wrap(h.QueryOrders))
	orders.POST("/deliver", handler.Wrap(h.DeliverOrders))
	orders.GET("/:id/export", h.ExportOrderKeys)
	orders.POST("/:id/repay", handler.Wrap(h.RepayOrder))
	orders.POST("/:id/txid-verify", handler.Wrap(h.SubmitTXID))

	api.POST("/visit/track", h.TrackVisit)

	webhook := api.Group("/payments/webhook")
	webhook.GET("/epay", h.WebhookEpay)
	webhook.POST("/usdt", h.WebhookUSDT)

	api.POST("/upload/image", middleware.RequireAdmin(), h.UploadImage)

	admin := api.Group("/admin", middleware.RequireAdmin())
	admin.GET("/dashboard", handler.Wrap(h.AdminDashboard))
	admin.GET("/dashboard/sales-trend", handler.Wrap(h.AdminSalesTrend))

	admin.GET("/categories", handler.Wrap(h.AdminCategories))
	admin.POST("/categories", handler.Wrap(h.AdminCreateCategory))
	admin.PUT("/categories/:id", handler.Wrap(h.AdminUpdateCategory))
	admin.DELETE("/categories/:id", handler.Wrap(h.AdminDeleteCategory))

	admin.GET("/products", handler.Wrap(h.AdminProducts))
	admin.POST("/products", handler.Wrap(h.AdminCreateProduct))
	admin.GET("/products/:id", handler.Wrap(h.AdminProductDetail))
	admin.PUT("/products/:id", handler.Wrap(h.AdminUpdateProduct))
	admin.DELETE("/products/:id", handler.Wrap(h.AdminDeleteProduct))
	admin.GET("/products/:id/specs", handler.Wrap(h.AdminProductSpecs))
	admin.POST("/products/:id/specs", handler.Wrap(h.AdminCreateProductSpec))
	admin.PUT("/products/:id/specs/:specId", handler.Wrap(h.AdminUpdateProductSpec))
	admin.DELETE("/products/:id/specs/:specId", handler.Wrap(h.AdminDeleteProductSpec))
	admin.GET("/products/:id/wholesale-rules", handler.Wrap(h.AdminWholesaleRules))
	admin.POST("/products/:id/wholesale-rules", handler.Wrap(h.AdminSetWholesaleRules))

	admin.GET("/card-keys/list", handler.Wrap(h.AdminCardKeyList))
	admin.GET("/card-keys/stock", handler.Wrap(h.AdminCardKeyStock))
	admin.POST("/card-keys/import", handler.Wrap(h.AdminImportCardKeys))
	admin.GET("/card-keys/import-batches", handler.Wrap(h.AdminCardKeyImportBatches))
	admin.POST("/card-keys/:id/invalidate", handler.Wrap(h.AdminInvalidateCardKey))
	admin.POST("/card-keys/batch-invalidate", handler.Wrap(h.AdminBatchInvalidateCardKey))
	admin.GET("/card-keys/by-order/:orderId", handler.Wrap(h.AdminCardKeysByOrder))

	admin.GET("/orders", handler.Wrap(h.AdminOrders))
	admin.GET("/orders/:id", handler.Wrap(h.AdminOrderDetail))
	admin.POST("/orders/:id/mark-paid", handler.Wrap(h.AdminOrderMarkPaid))

	admin.GET("/payment-channels", handler.Wrap(h.AdminPaymentChannels))
	admin.POST("/payment-channels", handler.Wrap(h.AdminCreatePaymentChannel))
	admin.PUT("/payment-channels/:id", handler.Wrap(h.AdminUpdatePaymentChannel))
	admin.DELETE("/payment-channels/:id", handler.Wrap(h.AdminDeletePaymentChannel))

	admin.GET("/site-config", handler.Wrap(h.AdminSiteConfig))
	admin.PUT("/site-config", handler.Wrap(h.AdminUpdateSiteConfig))
	admin.POST("/site-config/maintenance", handler.Wrap(h.AdminToggleMaintenance))

	admin.GET("/users", handler.Wrap(h.AdminUsers))
	admin.POST("/users/:id/toggle", handler.Wrap(h.AdminToggleUser))

	admin.GET("/operation-logs", handler.Wrap(h.AdminOperationLogs))
	admin.GET("/risk-config", handler.Wrap(h.AdminRiskConfig))
	admin.PUT("/risk-config", handler.Wrap(h.AdminUpdateRiskConfig))
	admin.GET("/risk/flagged-orders", handler.Wrap(h.AdminFlaggedOrders))

	admin.GET("/txid-reviews", handler.Wrap(h.AdminTXIDReviews))
	admin.POST("/txid-reviews/:id/approve", handler.Wrap(h.AdminApproveTXIDReview))
	admin.POST("/txid-reviews/:id/reject", handler.Wrap(h.AdminRejectTXIDReview))

	engine.NoRoute(func(c *gin.Context) {
		if c.Request.URL.Path == cfg.ContextPath || strings.HasPrefix(c.Request.URL.Path, cfg.ContextPath+"/") {
			c.AbortWithStatusJSON(http.StatusNotFound, common.ErrorResponse(model.ErrorNotFound, "资源不存在", nil))
			return
		}
		frontend.Serve(c)
	})

	return engine, nil
}
