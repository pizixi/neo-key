package service

import (
	"time"

	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/model"
	"github.com/shopspring/decimal"
)

type WebhookService struct {
	baseService
	payment *PaymentService
	txid    *TXIDService
}

func (s *WebhookService) ProcessEpayCallback(params map[string]string) string {
	tradeNo := params["trade_no"]
	outTradeNo := params["out_trade_no"]
	tradeStatus := params["trade_status"]
	money := params["money"]
	sign := params["sign"]

	eventID := "epay_" + defaultString(tradeNo, uuid.NewString())
	var existing model.WebhookEvent
	if err := s.db.Where("event_id = ?", eventID).Take(&existing).Error; err == nil {
		return "SUCCESS"
	}

	orderID, err := uuid.Parse(outTradeNo)
	if err != nil {
		return "FAIL"
	}
	merchantKey, err := s.resolveMerchantKey(orderID)
	if err != nil {
		return "FAIL"
	}
	if !s.payment.VerifyEpaySign(merchantKey, params, sign) {
		return "FAIL"
	}
	if tradeStatus != "TRADE_SUCCESS" {
		return "SUCCESS"
	}

	var order model.Order
	if err := s.db.Where("id = ?", orderID).Take(&order).Error; err != nil {
		s.saveWebhookEvent(eventID, "epay", uuid.Nil, params, "ORDER_NOT_FOUND")
		return "SUCCESS"
	}

	if stringsTrim(money) == "" {
		s.saveWebhookEvent(eventID, "epay", order.ID, params, "MISSING_AMOUNT")
		return "FAIL"
	}
	callbackAmount, err := decimal.NewFromString(money)
	if err != nil {
		s.saveWebhookEvent(eventID, "epay", order.ID, params, "INVALID_AMOUNT_FORMAT")
		return "FAIL"
	}
	if order.ActualAmount.Cmp(callbackAmount) != 0 {
		s.saveWebhookEvent(eventID, "epay", order.ID, params, "AMOUNT_MISMATCH")
		return "FAIL"
	}

	var channel model.PaymentChannel
	if err := s.db.Where("channel_code = ? AND is_deleted = 0", order.PaymentMethod).Take(&channel).Error; err == nil {
		cfg, err := s.payment.BuildChannelConfig(channel)
		if err == nil {
			queryResult := s.payment.QueryEpayOrder(cfg, outTradeNo)
			if queryResult == nil {
				return "FAIL"
			}
			if queryResult.TradeStatus != "TRADE_SUCCESS" && queryResult.TradeStatus != "1" {
				s.saveWebhookEvent(eventID, "epay", order.ID, params, "QUERY_STATUS_MISMATCH")
				return "FAIL"
			}
			if stringsTrim(queryResult.Money) != "" {
				queryAmount, err := decimal.NewFromString(queryResult.Money)
				if err == nil && order.ActualAmount.Cmp(queryAmount) != 0 {
					s.saveWebhookEvent(eventID, "epay", order.ID, params, "QUERY_AMOUNT_MISMATCH")
					return "FAIL"
				}
			}
		}
	}

	if order.Status == model.OrderStatusPending {
		now := time.Now()
		order.Status = model.OrderStatusPaid
		order.PaidAt = &now
		_ = s.db.Save(&order).Error
		s.saveWebhookEvent(eventID, "epay", order.ID, params, "SUCCESS")
		return "SUCCESS"
	}

	s.saveWebhookEvent(eventID, "epay", order.ID, params, "SKIPPED_"+order.Status)
	return "SUCCESS"
}

func (s *WebhookService) ProcessBepusdtCallback(payload map[string]any) string {
	signParams := map[string]string{}
	for key, value := range payload {
		if value != nil {
			signParams[key] = asString(value)
		}
	}
	tradeID := signParams["trade_id"]
	orderID := signParams["order_id"]
	status := signParams["status"]
	blockTxID := signParams["block_transaction_id"]
	signature := signParams["signature"]

	eventID := "bepusdt_" + tradeID
	var existing model.WebhookEvent
	if err := s.db.Where("event_id = ?", eventID).Take(&existing).Error; err == nil {
		return "ok"
	}

	orderUUID, err := uuid.Parse(orderID)
	if err != nil {
		return "ok"
	}
	var order model.Order
	if err := s.db.Where("id = ?", orderUUID).Take(&order).Error; err != nil {
		return "fail"
	}

	apiToken := s.resolveBepusdtAPIToken(order)
	if apiToken == "" {
		s.saveWebhookEvent(eventID, "usdt", order.ID, signParams, "NO_API_TOKEN")
		return "fail"
	}
	if !s.payment.VerifyBepusdtSign(apiToken, signParams, signature) {
		return "fail"
	}
	if status != "2" {
		return "ok"
	}
	actualAmount := signParams["actual_amount"]
	if actualAmount == "" || order.UsdtCryptoAmount == "" {
		s.saveWebhookEvent(eventID, "usdt", order.ID, signParams, "MISSING_AMOUNT")
		return "ok"
	}
	callbackAmount, err := decimal.NewFromString(actualAmount)
	if err != nil {
		s.saveWebhookEvent(eventID, "usdt", order.ID, signParams, "INVALID_AMOUNT_FORMAT")
		return "ok"
	}
	expectedAmount, err := decimal.NewFromString(order.UsdtCryptoAmount)
	if err != nil {
		s.saveWebhookEvent(eventID, "usdt", order.ID, signParams, "INVALID_ORDER_AMOUNT")
		return "ok"
	}
	if callbackAmount.Cmp(expectedAmount) != 0 {
		s.saveWebhookEvent(eventID, "usdt", order.ID, signParams, "AMOUNT_MISMATCH")
		return "ok"
	}
	if stringsTrim(blockTxID) == "" || blockTxID == tradeID {
		return "fail"
	}

	chain := order.UsdtChain
	if chain == "" {
		chain = order.PaymentMethod
	}
	verifyResult := s.txid.VerifyForWebhook(chain, blockTxID, order.UsdtWalletAddress, order.UsdtCryptoAmount, order.CreatedAt)
	if verifyResult == nil {
		return "fail"
	}
	if !verifyResult.Verified {
		s.saveWebhookEvent(eventID, "usdt", order.ID, signParams, "ONCHAIN_VERIFY_FAILED: "+verifyResult.Reason)
		return "ok"
	}

	var duplicate model.Order
	if err := s.db.Where("usdt_tx_id = ?", blockTxID).Take(&duplicate).Error; err == nil && duplicate.ID != order.ID {
		s.saveWebhookEvent(eventID, "usdt", order.ID, signParams, "TXID_ALREADY_USED")
		return "ok"
	}

	if order.Status == model.OrderStatusPending || order.Status == model.OrderStatusExpired {
		now := time.Now()
		order.Status = model.OrderStatusPaid
		order.PaidAt = &now
		order.UsdtTxID = nullableString(blockTxID)
		_ = s.db.Save(&order).Error
		s.saveWebhookEvent(eventID, "usdt", order.ID, signParams, "SUCCESS")
		return "ok"
	}

	s.saveWebhookEvent(eventID, "usdt", order.ID, signParams, "SKIPPED_"+order.Status)
	return "ok"
}

func (s *WebhookService) saveWebhookEvent(eventID, channelCode string, orderID uuid.UUID, payload any, result string) {
	entry := model.WebhookEvent{
		EventID:       eventID,
		ChannelCode:   channelCode,
		OrderID:       orderID,
		Payload:       toJSONString(payload),
		ProcessResult: result,
	}
	_ = s.db.Create(&entry).Error
}

func (s *WebhookService) resolveMerchantKey(orderID uuid.UUID) (string, error) {
	var order model.Order
	if err := s.db.Where("id = ?", orderID).Take(&order).Error; err != nil {
		return "", err
	}
	var channel model.PaymentChannel
	if err := s.db.Where("channel_code = ? AND is_deleted = 0", order.PaymentMethod).Take(&channel).Error; err != nil {
		return "", err
	}
	cfg := s.payment.parseStringConfig(channel.ConfigData)
	return cfg["key"], nil
}

func (s *WebhookService) resolveBepusdtAPIToken(order model.Order) string {
	var channel model.PaymentChannel
	if err := s.db.Where("channel_code = ? AND is_deleted = 0", order.PaymentMethod).Take(&channel).Error; err != nil {
		return ""
	}
	cfg := s.payment.parseStringConfig(channel.ConfigData)
	return cfg["api_token"]
}
