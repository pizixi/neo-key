package service

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/model"
	"github.com/shopspring/decimal"
)

type PaymentService struct {
	baseService
	email   *EmailService
	product *ProductService
	order   *OrderService
	txid    *TXIDService
}

type EpayChannelConfig struct {
	PID       string
	Key       string
	APIURL    string
	NotifyURL string
	ReturnURL string
}

type EpayResult struct {
	Code      int
	Msg       string
	TradeNo   string
	PayURL    string
	QRCodeURL string
}

type EpayOrderQuery struct {
	TradeStatus string
	Money       string
	TradeNo     string
}

type BepusdtConfig struct {
	APIURL      string
	APIToken    string
	NotifyURL   string
	RedirectURL string
	TradeType   string
	Fiat        string
	Timeout     int
	FixedRate   string
}

type BepusdtResult struct {
	TradeID       string
	WalletAddress string
	CryptoAmount  string
	PaymentURL    string
	Expiration    int
}

func (s *PaymentService) CreatePayment(orderID uuid.UUID, paymentMethod string, amount decimal.Decimal, device string) (map[string]any, error) {
	var channel model.PaymentChannel
	if err := s.db.Where("channel_code = ? AND is_deleted = 0 AND is_enabled = true", paymentMethod).Take(&channel).Error; err != nil {
		return nil, common.NewError(model.ErrorChannelUnavailable, "支付渠道不可用")
	}

	var order model.Order
	if err := s.db.Where("id = ?", orderID).Take(&order).Error; err != nil {
		return nil, common.NewError(model.ErrorOrderNotFound, "订单不存在")
	}

	if stringsTrim(order.PaymentURL) != "" || stringsTrim(order.QrcodeURL) != "" {
		return s.buildResult(order), nil
	}

	switch channel.ProviderType {
	case "epay":
		if err := s.createEpayPayment(&channel, &order, paymentMethod, amount, device); err != nil {
			return nil, err
		}
	case "usdt":
		if err := s.createBepusdtPayment(&channel, &order, amount); err != nil {
			return nil, err
		}
	case "native_alipay":
		return nil, common.NewError(model.ErrorChannelUnavailable, "原生支付宝支付尚未实现，请使用易支付渠道")
	case "native_wxpay":
		return nil, common.NewError(model.ErrorChannelUnavailable, "原生微信支付尚未实现，请使用易支付渠道")
	default:
		return nil, common.NewError(model.ErrorChannelUnavailable, "不支持的支付提供商类型: "+channel.ProviderType)
	}
	return s.buildResult(order), nil
}

func (s *PaymentService) Repay(orderID uuid.UUID, device string, requestUserID *uuid.UUID) (map[string]any, error) {
	var order model.Order
	if err := s.db.Where("id = ?", orderID).Take(&order).Error; err != nil {
		return nil, common.NewError(model.ErrorOrderNotFound, "订单不存在")
	}
	if order.UserID != nil && requestUserID != nil && *order.UserID != *requestUserID {
		return nil, common.NewHTTPError(model.ErrorForbidden, "无权操作此订单", 403)
	}
	if order.Status != model.OrderStatusPending {
		return nil, common.NewError(model.ErrorOrderExpired, "订单状态不允许重新支付")
	}
	if order.ExpiresAt != nil && order.ExpiresAt.Before(time.Now()) {
		order.Status = model.OrderStatusExpired
		_ = s.db.Save(&order).Error
		return nil, common.NewError(model.ErrorOrderExpired, "订单已过期")
	}
	if !order.UpdatedAt.IsZero() && order.UpdatedAt.Add(10*time.Second).After(time.Now()) {
		return nil, common.NewError(model.ErrorBadRequest, "操作过于频繁，请稍后再试")
	}

	order.PaymentURL = ""
	order.QrcodeURL = ""
	order.EpayTradeNo = ""
	if err := s.db.Save(&order).Error; err != nil {
		return nil, err
	}
	return s.CreatePayment(order.ID, order.PaymentMethod, order.ActualAmount, device)
}

func (s *PaymentService) BuildChannelConfig(channel model.PaymentChannel) (EpayChannelConfig, error) {
	cfg := s.parseStringConfig(channel.ConfigData)
	pid, err := requireConfig(cfg, "pid", channel.ChannelCode)
	if err != nil {
		return EpayChannelConfig{}, err
	}
	key, err := requireConfig(cfg, "key", channel.ChannelCode)
	if err != nil {
		return EpayChannelConfig{}, err
	}
	apiURL, err := requireConfig(cfg, "api_url", channel.ChannelCode)
	if err != nil {
		return EpayChannelConfig{}, err
	}
	notifyURL, err := requireConfig(cfg, "notify_url", channel.ChannelCode)
	if err != nil {
		return EpayChannelConfig{}, err
	}
	returnURL, err := requireConfig(cfg, "return_url", channel.ChannelCode)
	if err != nil {
		return EpayChannelConfig{}, err
	}
	result := EpayChannelConfig{
		PID:       pid,
		Key:       key,
		APIURL:    apiURL,
		NotifyURL: notifyURL,
		ReturnURL: returnURL,
	}
	return result, nil
}

func (s *PaymentService) BuildBepusdtConfig(channel model.PaymentChannel) (BepusdtConfig, error) {
	cfg := s.parseStringConfig(channel.ConfigData)
	timeout, _ := strconv.Atoi(defaultString(cfg["timeout"], "900"))
	apiURL, err := requireConfig(cfg, "api_url", channel.ChannelCode)
	if err != nil {
		return BepusdtConfig{}, err
	}
	apiToken, err := requireConfig(cfg, "api_token", channel.ChannelCode)
	if err != nil {
		return BepusdtConfig{}, err
	}
	notifyURL, err := requireConfig(cfg, "notify_url", channel.ChannelCode)
	if err != nil {
		return BepusdtConfig{}, err
	}
	return BepusdtConfig{
		APIURL:      apiURL,
		APIToken:    apiToken,
		NotifyURL:   notifyURL,
		RedirectURL: cfg["redirect_url"],
		TradeType:   defaultString(cfg["trade_type"], "usdt.trc20"),
		Fiat:        defaultString(cfg["fiat"], "CNY"),
		Timeout:     timeout,
		FixedRate:   cfg["fixed_rate"],
	}, nil
}

func (s *PaymentService) createEpayPayment(channel *model.PaymentChannel, order *model.Order, paymentMethod string, amount decimal.Decimal, device string) error {
	epayTypeMap := map[string]string{"alipay": "alipay", "wechat": "wxpay"}
	epayType := epayTypeMap[strings.ToLower(paymentMethod)]
	if epayType == "" {
		return common.NewError(model.ErrorChannelUnavailable, "该渠道不支持易支付")
	}
	cfg, err := s.BuildChannelConfig(*channel)
	if err != nil {
		return err
	}
	result, err := s.createEpay(cfg, order.ID.String(), epayType, s.buildProductName(order.ID), amount, order.ClientIP, device)
	if err != nil {
		return err
	}
	order.PaymentURL = result.PayURL
	order.QrcodeURL = result.QRCodeURL
	order.EpayTradeNo = result.TradeNo
	return s.db.Save(order).Error
}

func (s *PaymentService) createBepusdtPayment(channel *model.PaymentChannel, order *model.Order, amount decimal.Decimal) error {
	cfg, err := s.BuildBepusdtConfig(*channel)
	if err != nil {
		return err
	}
	result, err := s.createBepusdt(cfg, order.ID.String(), amount, s.buildProductName(order.ID))
	if err != nil {
		return err
	}
	order.PaymentURL = result.PaymentURL
	order.UsdtWalletAddress = result.WalletAddress
	order.UsdtCryptoAmount = result.CryptoAmount
	order.UsdtTradeID = result.TradeID
	order.UsdtChain = channel.ChannelCode
	return s.db.Save(order).Error
}

func (s *PaymentService) buildResult(order model.Order) map[string]any {
	effectiveURL := order.QrcodeURL
	if effectiveURL == "" {
		effectiveURL = order.PaymentURL
	}
	result := map[string]any{
		"order_id":    order.ID,
		"payment_url": effectiveURL,
		"qrcode_url":  order.QrcodeURL,
		"pay_url":     order.PaymentURL,
		"expires_at":  order.ExpiresAt,
	}
	if order.UsdtWalletAddress != "" {
		result["wallet_address"] = order.UsdtWalletAddress
		result["crypto_amount"] = order.UsdtCryptoAmount
		result["chain"] = order.UsdtChain
	}
	return result
}

func (s *PaymentService) buildProductName(orderID uuid.UUID) string {
	var items []model.OrderItem
	_ = s.db.Where("order_id = ?", orderID).Find(&items).Error
	if len(items) == 0 {
		return "Neo Key 订单"
	}
	if len(items) == 1 {
		return items[0].ProductTitle
	}
	return items[0].ProductTitle + " 等" + strconv.Itoa(len(items)) + "件商品"
}

func (s *PaymentService) parseStringConfig(raw string) map[string]string {
	result := map[string]string{}
	if stringsTrim(raw) == "" {
		return result
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return result
	}
	for key, value := range parsed {
		result[key] = asString(value)
	}
	return result
}

func (s *PaymentService) createEpay(cfg EpayChannelConfig, outTradeNo, payType, name string, money decimal.Decimal, clientIP, device string) (EpayResult, error) {
	baseReturnURL := cfg.ReturnURL
	dynamicReturnURL := baseReturnURL
	if strings.Contains(baseReturnURL, "?") {
		dynamicReturnURL += "&orderId=" + outTradeNo
	} else {
		dynamicReturnURL += "?orderId=" + outTradeNo
	}

	params := map[string]string{
		"pid":          cfg.PID,
		"type":         payType,
		"out_trade_no": outTradeNo,
		"notify_url":   cfg.NotifyURL,
		"return_url":   dynamicReturnURL,
		"name":         name,
		"money":        money.StringFixedBank(2),
		"clientip":     defaultString(clientIP, "127.0.0.1"),
		"device":       defaultString(device, "pc"),
	}
	params["sign"] = s.BuildSign(cfg.Key, params)
	params["sign_type"] = "MD5"

	form := url.Values{}
	for key, value := range params {
		form.Set(key, value)
	}
	urlStr := strings.TrimRight(cfg.APIURL, "/") + "/mapi.php"
	client := &http.Client{Timeout: 15 * time.Second}

	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Second)
		}
		resp, err := client.PostForm(urlStr, form)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		var parsed map[string]any
		if err := json.Unmarshal(body, &parsed); err != nil {
			return EpayResult{}, common.NewError(model.ErrorWebhookVerifyFail, "支付创建失败：响应格式异常")
		}
		code := asInt(parsed["code"])
		if code != 1 {
			return EpayResult{}, common.NewError(model.ErrorWebhookVerifyFail, "支付创建失败："+asString(parsed["msg"]))
		}
		qrcode := asString(parsed["qrcode"])
		payURL := asString(parsed["payurl"])
		if payURL == "" && device != "" && device != "pc" && qrcode != "" {
			payURL = qrcode
		}
		return EpayResult{
			Code:      code,
			Msg:       asString(parsed["msg"]),
			TradeNo:   asString(parsed["trade_no"]),
			PayURL:    payURL,
			QRCodeURL: defaultString(qrcode, asString(parsed["urlscheme"])),
		}, nil
	}
	if lastErr == nil {
		lastErr = errors.New("unknown epay error")
	}
	return EpayResult{}, common.NewError(model.ErrorWebhookVerifyFail, "支付创建失败：网络超时，请重试")
}

func (s *PaymentService) createBepusdt(cfg BepusdtConfig, orderID string, amount decimal.Decimal, productName string) (BepusdtResult, error) {
	signParams := map[string]string{
		"order_id":     orderID,
		"amount":       amount.String(),
		"notify_url":   cfg.NotifyURL,
		"redirect_url": cfg.RedirectURL,
		"trade_type":   cfg.TradeType,
		"fiat":         cfg.Fiat,
		"name":         productName,
		"timeout":      strconv.Itoa(cfg.Timeout),
	}
	if stringsTrim(cfg.FixedRate) != "" {
		signParams["rate"] = cfg.FixedRate
	}
	requestBody := map[string]any{
		"order_id":     orderID,
		"amount":       mustFloat(amount),
		"notify_url":   cfg.NotifyURL,
		"redirect_url": cfg.RedirectURL,
		"trade_type":   cfg.TradeType,
		"fiat":         cfg.Fiat,
		"name":         productName,
		"timeout":      int64(cfg.Timeout),
		"signature":    s.BuildSign(cfg.APIToken, signParams),
	}
	if stringsTrim(cfg.FixedRate) != "" {
		requestBody["rate"] = cfg.FixedRate
	}
	client := &http.Client{Timeout: 15 * time.Second}
	endpoint := strings.TrimRight(cfg.APIURL, "/") + "/api/v1/order/create-transaction"
	payload, _ := json.Marshal(requestBody)

	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Second)
		}
		req, _ := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		var parsed map[string]any
		if err := json.Unmarshal(body, &parsed); err != nil {
			return BepusdtResult{}, common.NewError(model.ErrorChannelUnavailable, "USDT 支付创建失败：响应格式异常")
		}
		if asInt(parsed["status_code"]) != 200 {
			return BepusdtResult{}, common.NewError(model.ErrorChannelUnavailable, "USDT 支付创建失败："+asString(parsed["message"]))
		}
		data, _ := parsed["data"].(map[string]any)
		if data == nil {
			return BepusdtResult{}, common.NewError(model.ErrorChannelUnavailable, "USDT 支付创建失败：响应缺少 data")
		}
		return BepusdtResult{
			TradeID:       asString(data["trade_id"]),
			WalletAddress: asString(data["token"]),
			CryptoAmount:  asString(data["actual_amount"]),
			PaymentURL:    asString(data["payment_url"]),
			Expiration:    defaultInt(asInt(data["expiration_time"]), cfg.Timeout),
		}, nil
	}
	if lastErr == nil {
		lastErr = errors.New("unknown bepusdt error")
	}
	return BepusdtResult{}, common.NewError(model.ErrorChannelUnavailable, "USDT 支付创建失败：网络超时，请重试")
}

func (s *PaymentService) BuildSign(secret string, params map[string]string) string {
	keys := make([]string, 0, len(params))
	for key, value := range params {
		if key == "sign" || key == "sign_type" || key == "signature" || value == "" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+params[key])
	}
	sum := md5.Sum([]byte(strings.Join(parts, "&") + secret))
	return hex.EncodeToString(sum[:])
}

func (s *PaymentService) VerifyEpaySign(secret string, params map[string]string, sign string) bool {
	if sign == "" {
		return false
	}
	return strings.EqualFold(s.BuildSign(secret, params), sign)
}

func (s *PaymentService) VerifyBepusdtSign(secret string, params map[string]string, signature string) bool {
	if signature == "" {
		return false
	}
	return strings.EqualFold(s.BuildSign(secret, params), signature)
}

func (s *PaymentService) QueryEpayOrder(cfg EpayChannelConfig, outTradeNo string) *EpayOrderQuery {
	endpoint := strings.TrimRight(cfg.APIURL, "/") + "/api.php?act=order&pid=" + url.QueryEscape(cfg.PID) + "&key=" + url.QueryEscape(cfg.Key) + "&out_trade_no=" + url.QueryEscape(outTradeNo)
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(endpoint)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil || len(body) == 0 {
		return nil
	}
	var parsed map[string]any
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil
	}
	if code, ok := parsed["code"]; ok && asInt(code) != 1 {
		return nil
	}
	return &EpayOrderQuery{
		TradeStatus: asString(parsed["status"]),
		Money:       asString(parsed["money"]),
		TradeNo:     asString(parsed["trade_no"]),
	}
}

func requireConfig(cfg map[string]string, field, channelCode string) (string, error) {
	value := stringsTrim(cfg[field])
	if value == "" {
		return "", common.NewError(model.ErrorChannelUnavailable, "支付渠道 ["+channelCode+"] 缺少必填配置项: "+field+"，请在后台「支付渠道管理」中完善配置")
	}
	return value, nil
}

func mustFloat(amount decimal.Decimal) float64 {
	value, _ := amount.Float64()
	return value
}
