package handler

import (
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/model"
)

func (h *Handler) Categories(c *gin.Context) (any, error) {
	return h.Services.Category.List()
}

func (h *Handler) Products(c *gin.Context) (any, error) {
	page, pageSize := parsePage(c)
	categoryID, err := parseOptionalUUIDQuery(c, "category_id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "分类参数错误")
	}
	return h.Services.Product.ListPublic(categoryID, c.Query("keyword"), page, pageSize)
}

func (h *Handler) ProductDetail(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	return h.Services.Product.GetPublic(id)
}

func (h *Handler) PublicCurrencies(c *gin.Context) (any, error) {
	var currencies []model.Currency
	if err := h.DB.Where("is_enabled = true").Order("sort_order ASC").Find(&currencies).Error; err != nil {
		return nil, err
	}
	result := make([]any, 0, len(currencies))
	for _, currency := range currencies {
		result = append(result, map[string]any{
			"code":   currency.Code,
			"name":   currency.Name,
			"symbol": currency.Symbol,
		})
	}
	return result, nil
}

func (h *Handler) PublicSiteConfig(c *gin.Context) (any, error) {
	return h.Services.SiteConfig.GetPublicConfig()
}

func (h *Handler) PublicPaymentChannels(c *gin.Context) (any, error) {
	var channels []model.PaymentChannel
	if err := h.DB.Where("is_enabled = true AND is_deleted = 0").Order("sort_order ASC").Find(&channels).Error; err != nil {
		return nil, err
	}
	result := make([]any, 0, len(channels))
	for _, channel := range channels {
		result = append(result, map[string]any{
			"id":           channel.ID,
			"channel_code": channel.ChannelCode,
			"channel_name": channel.ChannelName,
			"is_enabled":   channel.Enabled,
			"sort_order":   channel.SortOrder,
			"created_at":   channel.CreatedAt,
		})
	}
	return result, nil
}

func (h *Handler) CartGet(c *gin.Context) (any, error) {
	user := currentUser(c)
	var userID *uuid.UUID
	if user != nil {
		userID = &user.UserID
	}
	return h.Services.Cart.Get(userID, c.GetHeader("X-Session-Token"))
}

func (h *Handler) CartAdd(c *gin.Context) (any, error) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	user := currentUser(c)
	var userID *uuid.UUID
	if user != nil {
		userID = &user.UserID
	}
	sessionToken, err := h.Services.Cart.Add(userID, c.GetHeader("X-Session-Token"), payload)
	if err != nil {
		return nil, err
	}
	if sessionToken != "" {
		c.Header("X-Session-Token", sessionToken)
	}
	return nil, nil
}

func (h *Handler) CartUpdate(c *gin.Context) (any, error) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	itemID, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "购物车项参数错误")
	}
	user := currentUser(c)
	var userID *uuid.UUID
	if user != nil {
		userID = &user.UserID
	}
	return nil, h.Services.Cart.Update(userID, c.GetHeader("X-Session-Token"), itemID, asInt(payload["quantity"]))
}

func (h *Handler) CartDelete(c *gin.Context) (any, error) {
	itemID, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "购物车项参数错误")
	}
	user := currentUser(c)
	var userID *uuid.UUID
	if user != nil {
		userID = &user.UserID
	}
	return nil, h.Services.Cart.Delete(userID, c.GetHeader("X-Session-Token"), itemID)
}

func (h *Handler) CreateOrder(c *gin.Context) (any, error) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	user := currentUser(c)
	var userID *uuid.UUID
	if user != nil {
		userID = &user.UserID
	}
	return h.Services.Order.CreateDirect(payload, userID, c.ClientIP(), c.GetHeader("X-Session-Token"))
}

func (h *Handler) CreateCartOrder(c *gin.Context) (any, error) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	user := currentUser(c)
	var userID *uuid.UUID
	if user != nil {
		userID = &user.UserID
	}
	return h.Services.Order.CreateFromCart(payload, userID, c.ClientIP(), c.GetHeader("X-Session-Token"))
}

func (h *Handler) OrderStatus(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "订单参数错误")
	}
	return h.Services.Order.GetStatus(id)
}

func (h *Handler) RefreshOrderStatus(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "订单参数错误")
	}
	return h.Services.Order.RefreshStatus(id)
}

func (h *Handler) QueryOrders(c *gin.Context) (any, error) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	return h.Services.Delivery.QueryOrders(payload)
}

func (h *Handler) DeliverOrders(c *gin.Context) (any, error) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	return h.Services.Delivery.DeliverOrders(payload)
}

func (h *Handler) ExportOrderKeys(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		RespondError(c, common.NewError(model.ErrorBadRequest, "订单参数错误"))
		return
	}
	content, err := h.Services.Delivery.ExportCardKeys(id)
	if err != nil {
		RespondError(c, err)
		return
	}
	c.Header("Content-Type", "text/plain; charset=UTF-8")
	c.Header("Content-Disposition", "attachment; filename=card-keys-"+id.String()+".txt")
	c.String(http.StatusOK, content)
}

func (h *Handler) RepayOrder(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "订单参数错误")
	}
	var payload map[string]any
	_ = c.ShouldBindJSON(&payload)
	user := currentUser(c)
	var userID *uuid.UUID
	if user != nil {
		userID = &user.UserID
	}
	return h.Services.Payment.Repay(id, asString(payload["device"]), userID)
}

func (h *Handler) SubmitTXID(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "订单参数错误")
	}
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	txid := strings.TrimSpace(asString(payload["txid"]))
	if txid == "" {
		return nil, common.NewError(model.ErrorBadRequest, "请提供交易哈希（TXID）")
	}
	var order model.Order
	if err := h.DB.Where("id = ?", id).Take(&order).Error; err != nil {
		return nil, common.NewError(model.ErrorOrderNotFound, "订单不存在")
	}
	if order.Status != model.OrderStatusPending && order.Status != model.OrderStatusExpired {
		return nil, common.NewError(model.ErrorBadRequest, "该订单状态不允许提交 TXID 验证")
	}
	if !strings.HasPrefix(order.PaymentMethod, "usdt_") {
		return nil, common.NewError(model.ErrorOrderNotUSDT, "该订单非 USDT 支付方式")
	}
	if strings.Contains(order.UsdtChain, "trc20") && !regexp.MustCompile(`^[a-fA-F0-9]{64}$`).MatchString(txid) {
		return nil, common.NewError(model.ErrorTxidInvalidFormat, "TXID 格式不正确，TRC-20 交易哈希应为 64 位十六进制字符")
	}
	if strings.Contains(order.UsdtChain, "bep20") && !regexp.MustCompile(`^0x[a-fA-F0-9]{64}$`).MatchString(txid) {
		return nil, common.NewError(model.ErrorTxidInvalidFormat, "TXID 格式不正确，BEP-20 交易哈希应为 0x 开头的 66 位十六进制字符")
	}
	var duplicate model.UnmatchedTransaction
	if err := h.DB.Where("txid = ?", txid).Take(&duplicate).Error; err == nil {
		return nil, common.NewError(model.ErrorTxidAlreadyUsed, "该交易哈希已被提交过")
	}
	var existingOrder model.Order
	if err := h.DB.Where("usdt_tx_id = ?", txid).Take(&existingOrder).Error; err == nil {
		return nil, common.NewError(model.ErrorTxidAlreadyUsed, "该交易哈希已关联到其他订单")
	}
	detail, err := h.Services.TXID.VerifyAndProcess(order, txid)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"result": detail.Result,
		"reason": detail.Reason,
	}, nil
}

func (h *Handler) TrackVisit(c *gin.Context) {
	if err := h.Services.Visit.Track(c.ClientIP()); err != nil {
		RespondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) WebhookEpay(c *gin.Context) {
	params := map[string]string{}
	for key, values := range c.Request.URL.Query() {
		if len(values) > 0 {
			params[key] = values[0]
		}
	}
	c.String(http.StatusOK, h.Services.Webhook.ProcessEpayCallback(params))
}

func (h *Handler) WebhookUSDT(c *gin.Context) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.String(http.StatusOK, "fail")
		return
	}
	c.String(http.StatusOK, h.Services.Webhook.ProcessBepusdtCallback(payload))
}

func (h *Handler) UploadImage(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.Config.UploadMaxSizeBytes)
	file, err := c.FormFile("file")
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) || strings.Contains(err.Error(), "request body too large") {
			RespondError(c, common.NewError(model.ErrorBadRequest, "文件大小超出限制，最大允许 "+uploadLimitLabel(h.Config.UploadMaxSizeBytes)))
			return
		}
		RespondError(c, common.NewError(model.ErrorBadRequest, "文件不能为空"))
		return
	}
	if file.Size > h.Config.UploadMaxSizeBytes {
		RespondError(c, common.NewError(model.ErrorBadRequest, "文件大小超出限制，最大允许 "+uploadLimitLabel(h.Config.UploadMaxSizeBytes)))
		return
	}
	contentType := normalizeContentType(file.Header.Get("Content-Type"))
	if !allowedImageContentTypes[contentType] {
		RespondError(c, common.NewError(model.ErrorBadRequest, "不支持的图片格式，仅支持 JPG/PNG/GIF/WebP/BMP"))
		return
	}
	src, err := file.Open()
	if err != nil {
		RespondError(c, common.NewError(model.ErrorServerError, "文件上传失败"))
		return
	}
	defer src.Close()
	head := make([]byte, 8)
	n, _ := io.ReadFull(src, head)
	head = head[:n]
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedImageExt[ext] {
		RespondError(c, common.NewError(model.ErrorBadRequest, "不支持的文件扩展名，仅支持 jpg/png/gif/webp/bmp"))
		return
	}
	if !verifyMagicBytes(ext, head) {
		RespondError(c, common.NewError(model.ErrorBadRequest, "文件内容与扩展名不匹配，疑似伪造文件"))
		return
	}
	if err := ensureDir(h.Config.UploadPath); err != nil {
		RespondError(c, common.NewError(model.ErrorServerError, "文件上传失败"))
		return
	}
	filename := uuid.NewString() + ext
	target := filepath.Join(h.Config.UploadPath, filename)
	if err := c.SaveUploadedFile(file, target); err != nil {
		RespondError(c, common.NewError(model.ErrorServerError, "文件上传失败"))
		return
	}
	c.JSON(http.StatusOK, common.Success(map[string]any{"url": h.Config.UploadURLPrefix + "/" + filename}))
}
