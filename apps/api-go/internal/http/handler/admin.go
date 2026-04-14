package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/model"
)

func (h *Handler) logAdminAction(c *gin.Context, action, targetType, targetID, detail string) {
	user := currentUser(c)
	if user == nil {
		return
	}
	h.Services.OperationLog.Log(nil, user.UserID, user.Username, action, targetType, targetID, detail, c.ClientIP())
}

func (h *Handler) AdminDashboard(c *gin.Context) (any, error) {
	return h.Services.Dashboard.Stats()
}

func (h *Handler) AdminSalesTrend(c *gin.Context) (any, error) {
	return h.Services.Dashboard.SalesTrend(c.DefaultQuery("period", "7d"), c.Query("start_date"), c.Query("end_date"))
}

func (h *Handler) AdminCategories(c *gin.Context) (any, error) {
	return h.Services.Category.List()
}

func (h *Handler) AdminCreateCategory(c *gin.Context) (any, error) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	if err := h.Services.Category.Create(payload); err != nil {
		return nil, err
	}
	h.logAdminAction(c, "category.create", "CATEGORY", "", "创建分类")
	return nil, nil
}

func (h *Handler) AdminUpdateCategory(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "分类参数错误")
	}
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	if err := h.Services.Category.Update(id, payload); err != nil {
		return nil, err
	}
	h.logAdminAction(c, "category.update", "CATEGORY", id.String(), "修改分类")
	return nil, nil
}

func (h *Handler) AdminDeleteCategory(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "分类参数错误")
	}
	if err := h.Services.Category.Delete(id); err != nil {
		return nil, err
	}
	h.logAdminAction(c, "category.delete", "CATEGORY", id.String(), "删除分类")
	return nil, nil
}

func (h *Handler) AdminProducts(c *gin.Context) (any, error) {
	page, pageSize := parsePage(c)
	categoryID, err := parseOptionalUUIDQuery(c, "category_id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "分类参数错误")
	}
	var enabled *bool
	if c.Query("is_enabled") != "" {
		value := c.Query("is_enabled") == "1" || c.Query("is_enabled") == "true"
		enabled = &value
	}
	return h.Services.Product.ListAdmin(categoryID, c.Query("keyword"), enabled, page, pageSize)
}

func (h *Handler) AdminProductDetail(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	return h.Services.Product.GetAdmin(id)
}

func (h *Handler) AdminCreateProduct(c *gin.Context) (any, error) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	result, err := h.Services.Product.Create(payload)
	if err != nil {
		return nil, err
	}
	h.logAdminAction(c, "product.create", "PRODUCT", "", "创建商品")
	return result, nil
}

func (h *Handler) AdminUpdateProduct(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	if err := h.Services.Product.Update(id, payload); err != nil {
		return nil, err
	}
	h.logAdminAction(c, "product.update", "PRODUCT", id.String(), "修改商品")
	return nil, nil
}

func (h *Handler) AdminDeleteProduct(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	if err := h.Services.Product.Delete(id); err != nil {
		return nil, err
	}
	h.logAdminAction(c, "product.delete", "PRODUCT", id.String(), "删除商品")
	return nil, nil
}

func (h *Handler) AdminProductSpecs(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	return h.Services.Product.ListSpecs(id)
}

func (h *Handler) AdminCreateProductSpec(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	return nil, h.Services.Product.CreateSpec(id, payload)
}

func (h *Handler) AdminUpdateProductSpec(c *gin.Context) (any, error) {
	productID, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	specID, err := parseUUIDParam(c, "specId")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "规格参数错误")
	}
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	return nil, h.Services.Product.UpdateSpec(productID, specID, payload)
}

func (h *Handler) AdminDeleteProductSpec(c *gin.Context) (any, error) {
	productID, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	specID, err := parseUUIDParam(c, "specId")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "规格参数错误")
	}
	return nil, h.Services.Product.DeleteSpec(productID, specID)
}

func (h *Handler) AdminWholesaleRules(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	return h.Services.Product.ListWholesaleRules(id)
}

func (h *Handler) AdminSetWholesaleRules(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	return nil, h.Services.Product.SetWholesaleRules(id, payload)
}

func (h *Handler) AdminCardKeyList(c *gin.Context) (any, error) {
	page, pageSize := parsePage(c)
	productID, err := parseOptionalUUIDQuery(c, "product_id")
	if err != nil || productID == nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	specID, err := parseOptionalUUIDQuery(c, "spec_id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "规格参数错误")
	}
	return h.Services.AdminCardKey.List(*productID, specID, page, pageSize)
}

func (h *Handler) AdminCardKeyStock(c *gin.Context) (any, error) {
	productID, err := parseOptionalUUIDQuery(c, "product_id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	specID, err := parseOptionalUUIDQuery(c, "spec_id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "规格参数错误")
	}
	return h.Services.AdminCardKey.StockSummary(productID, specID)
}

func (h *Handler) AdminImportCardKeys(c *gin.Context) (any, error) {
	user := currentUser(c)
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	result, err := h.Services.AdminCardKey.Import(payload, user.UserID)
	if err != nil {
		return nil, err
	}
	h.logAdminAction(c, "cardkey.import", "CARD_KEY", "", "导入卡密")
	return result, nil
}

func (h *Handler) AdminCardKeyImportBatches(c *gin.Context) (any, error) {
	page, pageSize := parsePage(c)
	productID, err := parseOptionalUUIDQuery(c, "product_id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	return h.Services.AdminCardKey.ImportBatches(productID, page, pageSize)
}

func (h *Handler) AdminInvalidateCardKey(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "卡密参数错误")
	}
	if err := h.Services.AdminCardKey.Invalidate(id); err != nil {
		return nil, err
	}
	h.logAdminAction(c, "cardkey.invalidate", "CARD_KEY", id.String(), "作废卡密")
	return nil, nil
}

func (h *Handler) AdminBatchInvalidateCardKey(c *gin.Context) (any, error) {
	productID, err := parseOptionalUUIDQuery(c, "product_id")
	if err != nil || productID == nil {
		return nil, common.NewError(model.ErrorBadRequest, "商品参数错误")
	}
	specID, err := parseOptionalUUIDQuery(c, "spec_id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "规格参数错误")
	}
	count, err := h.Services.AdminCardKey.BatchInvalidate(*productID, specID)
	if err != nil {
		return nil, err
	}
	h.logAdminAction(c, "cardkey.invalidate", "CARD_KEY", "", "批量作废")
	return map[string]any{"invalidated_count": count}, nil
}

func (h *Handler) AdminCardKeysByOrder(c *gin.Context) (any, error) {
	orderID, err := parseUUIDParam(c, "orderId")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "订单参数错误")
	}
	return h.Services.AdminCardKey.ByOrder(orderID)
}

func (h *Handler) AdminOrders(c *gin.Context) (any, error) {
	page, pageSize := parsePage(c)
	var risk *bool
	if c.Query("is_risk_flagged") != "" {
		value := c.Query("is_risk_flagged") == "1" || c.Query("is_risk_flagged") == "true"
		risk = &value
	}
	return h.Services.AdminOrder.List(c.Query("status"), c.Query("order_type"), c.Query("payment_method"), risk, c.Query("keyword"), page, pageSize)
}

func (h *Handler) AdminOrderDetail(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "订单参数错误")
	}
	return h.Services.AdminOrder.Detail(id)
}

func (h *Handler) AdminOrderMarkPaid(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "订单参数错误")
	}
	if err := h.Services.AdminOrder.MarkPaid(id); err != nil {
		return nil, err
	}
	h.logAdminAction(c, "order.mark_paid", "ORDER", id.String(), "手动标记已付")
	return nil, nil
}

func (h *Handler) AdminUsers(c *gin.Context) (any, error) {
	page, pageSize := parsePage(c)
	return h.Services.AdminUser.List(c.Query("keyword"), page, pageSize)
}

func (h *Handler) AdminToggleUser(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "用户参数错误")
	}
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	if err := h.Services.AdminUser.Toggle(id, asInt(payload["is_deleted"])); err != nil {
		return nil, err
	}
	h.logAdminAction(c, "user.toggle", "USER", id.String(), "切换用户状态")
	return nil, nil
}

func (h *Handler) AdminPaymentChannels(c *gin.Context) (any, error) {
	return h.Services.AdminPayment.List()
}

func (h *Handler) AdminCreatePaymentChannel(c *gin.Context) (any, error) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	if err := h.Services.AdminPayment.Create(payload); err != nil {
		return nil, err
	}
	h.logAdminAction(c, "payment.create", "PAYMENT_CHANNEL", "", "创建支付渠道")
	return nil, nil
}

func (h *Handler) AdminUpdatePaymentChannel(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "支付渠道参数错误")
	}
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	if err := h.Services.AdminPayment.Update(id, payload); err != nil {
		return nil, err
	}
	h.logAdminAction(c, "payment.update", "PAYMENT_CHANNEL", id.String(), "修改支付渠道")
	return nil, nil
}

func (h *Handler) AdminDeletePaymentChannel(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "支付渠道参数错误")
	}
	if err := h.Services.AdminPayment.Delete(id); err != nil {
		return nil, err
	}
	h.logAdminAction(c, "payment.delete", "PAYMENT_CHANNEL", id.String(), "删除支付渠道")
	return nil, nil
}

func (h *Handler) AdminSiteConfig(c *gin.Context) (any, error) {
	return h.Services.SiteConfig.GetAll()
}

func (h *Handler) AdminUpdateSiteConfig(c *gin.Context) (any, error) {
	var payload struct {
		Configs []map[string]string `json:"configs"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	if err := h.Services.SiteConfig.Update(payload.Configs); err != nil {
		return nil, err
	}
	h.logAdminAction(c, "config.update", "SITE_CONFIG", "", "更新配置")
	return nil, nil
}

func (h *Handler) AdminToggleMaintenance(c *gin.Context) (any, error) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	if err := h.Services.SiteConfig.ToggleMaintenance(payload["enabled"] == true); err != nil {
		return nil, err
	}
	h.logAdminAction(c, "config.update", "SITE_CONFIG", "", "切换维护模式")
	return nil, nil
}

func (h *Handler) AdminRiskConfig(c *gin.Context) (any, error) {
	return h.Services.Risk.GetConfig()
}

func (h *Handler) AdminUpdateRiskConfig(c *gin.Context) (any, error) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "请求参数错误")
	}
	if err := h.Services.Risk.UpdateConfig(payload); err != nil {
		return nil, err
	}
	h.logAdminAction(c, "config.update", "RISK_CONFIG", "", "更新风控配置")
	return nil, nil
}

func (h *Handler) AdminFlaggedOrders(c *gin.Context) (any, error) {
	page, pageSize := parsePage(c)
	return h.Services.Risk.GetFlaggedOrders(page, pageSize)
}

func (h *Handler) AdminOperationLogs(c *gin.Context) (any, error) {
	page, pageSize := parsePage(c)
	userID, err := parseOptionalUUIDQuery(c, "user_id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "用户参数错误")
	}
	return h.Services.OperationLog.List(userID, c.Query("action"), c.Query("target_type"), c.Query("start_date"), c.Query("end_date"), page, pageSize)
}

func (h *Handler) AdminTXIDReviews(c *gin.Context) (any, error) {
	page, pageSize := parsePage(c)
	query := h.DB.Model(&model.UnmatchedTransaction{})
	if c.Query("status") != "" {
		query = query.Where("status = ?", c.Query("status"))
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.UnmatchedTransaction
	if err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, err
	}
	result := make([]any, 0, len(items))
	for _, item := range items {
		result = append(result, map[string]any{
			"id":              item.ID,
			"order_id":        item.OrderID,
			"txid":            item.TxID,
			"chain":           item.Chain,
			"on_chain_from":   item.OnChainFrom,
			"on_chain_to":     item.OnChainTo,
			"on_chain_amount": item.OnChainAmount,
			"expected_amount": item.ExpectedAmount,
			"amount_diff":     item.AmountDiff,
			"source":          item.Source,
			"status":          item.Status,
			"verify_reason":   item.VerifyReason,
			"submitted_at":    item.SubmittedAt,
			"reviewed_at":     item.ReviewedAt,
		})
	}
	return common.NewPageResult(result, page, pageSize, total), nil
}

func (h *Handler) AdminApproveTXIDReview(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "审核记录参数错误")
	}
	var item model.UnmatchedTransaction
	if err := h.DB.Where("id = ?", id).Take(&item).Error; err != nil {
		return nil, common.NewError(model.ErrorNotFound, "审核记录不存在")
	}
	if item.Status != "PENDING_REVIEW" {
		return nil, common.NewError(model.ErrorBadRequest, "该记录状态不允许审核")
	}
	if item.OrderID != nil {
		var duplicate model.Order
		if err := h.DB.Where("usdt_tx_id = ?", item.TxID).Take(&duplicate).Error; err == nil && duplicate.ID != *item.OrderID {
			return nil, common.NewError(model.ErrorTxidAlreadyUsed, "该 TXID 已被其他订单使用，无法审批")
		}
	}
	user := currentUser(c)
	now := time.Now()
	item.Status = "APPROVED"
	item.VerifyReason = "人工审核通过"
	item.ReviewerID = &user.UserID
	item.ReviewedAt = &now
	if err := h.DB.Save(&item).Error; err != nil {
		return nil, err
	}
	if item.OrderID != nil {
		var order model.Order
		if err := h.DB.Where("id = ?", *item.OrderID).Take(&order).Error; err == nil && (order.Status == model.OrderStatusPending || order.Status == model.OrderStatusExpired) {
			order.Status = model.OrderStatusPaid
			order.PaidAt = &now
			order.UsdtTxID = &item.TxID
			_ = h.DB.Save(&order).Error
		}
	}
	h.logAdminAction(c, "txid.approve", "TXID_REVIEW", id.String(), "通过TXID审核")
	return nil, nil
}

func (h *Handler) AdminRejectTXIDReview(c *gin.Context) (any, error) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil, common.NewError(model.ErrorBadRequest, "审核记录参数错误")
	}
	var item model.UnmatchedTransaction
	if err := h.DB.Where("id = ?", id).Take(&item).Error; err != nil {
		return nil, common.NewError(model.ErrorNotFound, "审核记录不存在")
	}
	if item.Status != "PENDING_REVIEW" {
		return nil, common.NewError(model.ErrorBadRequest, "该记录状态不允许审核")
	}
	var payload map[string]any
	_ = c.ShouldBindJSON(&payload)
	user := currentUser(c)
	now := time.Now()
	item.Status = "REJECTED"
	item.VerifyReason = defaultString(asString(payload["reason"]), "人工审核拒绝")
	item.ReviewerID = &user.UserID
	item.ReviewedAt = &now
	if err := h.DB.Save(&item).Error; err != nil {
		return nil, err
	}
	h.logAdminAction(c, "txid.reject", "TXID_REVIEW", id.String(), "拒绝TXID审核")
	return nil, nil
}
