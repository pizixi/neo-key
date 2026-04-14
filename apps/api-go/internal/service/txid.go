package service

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/neo-key/api-go/internal/common"
	"github.com/neo-key/api-go/internal/model"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type TXIDService struct {
	baseService
}

type VerifyDetail struct {
	Result        string `json:"result"`
	Reason        string `json:"reason"`
	OnChainFrom   string `json:"on_chain_from,omitempty"`
	OnChainTo     string `json:"on_chain_to,omitempty"`
	OnChainAmount string `json:"on_chain_amount,omitempty"`
	Confirmed     bool   `json:"confirmed"`
}

type ChainVerifyResult struct {
	Verified bool
	Reason   string
}

type chainTransaction struct {
	From            string
	To              string
	Amount          string
	ContractAddress string
	Confirmed       bool
	BlockTimestamp  *int64
}

const (
	verifyAutoApproved = "AUTO_APPROVED"
	verifyAutoRejected = "AUTO_REJECTED"
	verifyPending      = "PENDING_REVIEW"
)

var usdtContracts = map[string]struct{}{
	"tr7nhqjekqxgtci8q8zy4pl8otszgjlj6t":         {},
	"0x55d398326f99059ff775485246999027b3197955": {},
}

func (s *TXIDService) VerifyAndProcess(order model.Order, txid string) (VerifyDetail, error) {
	tx, err := s.queryTransaction(order.UsdtChain, txid, true)
	if err != nil {
		s.saveUnmatched(order, txid, order.UsdtChain, verifyPending, "CHAIN_API_ERROR", nil)
		return VerifyDetail{Result: verifyPending, Reason: "CHAIN_API_ERROR"}, nil
	}
	if tx == nil || !tx.Confirmed {
		s.saveUnmatched(order, txid, order.UsdtChain, verifyAutoRejected, "TX_NOT_FOUND_OR_UNCONFIRMED", tx)
		return VerifyDetail{Result: verifyAutoRejected, Reason: "TX_NOT_FOUND_OR_UNCONFIRMED", Confirmed: false, OnChainFrom: txValue(tx, "from"), OnChainTo: txValue(tx, "to"), OnChainAmount: txValue(tx, "amount")}, nil
	}
	if !strings.EqualFold(tx.To, order.UsdtWalletAddress) {
		s.saveUnmatched(order, txid, order.UsdtChain, verifyAutoRejected, "ADDRESS_MISMATCH", tx)
		return VerifyDetail{Result: verifyAutoRejected, Reason: "ADDRESS_MISMATCH", Confirmed: true, OnChainFrom: tx.From, OnChainTo: tx.To, OnChainAmount: tx.Amount}, nil
	}
	if tx.ContractAddress == "" {
		s.saveUnmatched(order, txid, order.UsdtChain, verifyAutoRejected, "NOT_USDT", tx)
		return VerifyDetail{Result: verifyAutoRejected, Reason: "NOT_USDT", Confirmed: true, OnChainFrom: tx.From, OnChainTo: tx.To, OnChainAmount: tx.Amount}, nil
	}
	if _, ok := usdtContracts[strings.ToLower(tx.ContractAddress)]; !ok {
		s.saveUnmatched(order, txid, order.UsdtChain, verifyAutoRejected, "NOT_USDT", tx)
		return VerifyDetail{Result: verifyAutoRejected, Reason: "NOT_USDT", Confirmed: true, OnChainFrom: tx.From, OnChainTo: tx.To, OnChainAmount: tx.Amount}, nil
	}
	if tx.BlockTimestamp == nil {
		s.saveUnmatched(order, txid, order.UsdtChain, verifyPending, "BLOCK_TIME_UNAVAILABLE", tx)
		return VerifyDetail{Result: verifyPending, Reason: "BLOCK_TIME_UNAVAILABLE", Confirmed: true, OnChainFrom: tx.From, OnChainTo: tx.To, OnChainAmount: tx.Amount}, nil
	}
	orderCreated := order.CreatedAt.Unix()
	if *tx.BlockTimestamp < orderCreated-120 {
		s.saveUnmatched(order, txid, order.UsdtChain, verifyAutoRejected, "TX_TOO_OLD", tx)
		return VerifyDetail{Result: verifyAutoRejected, Reason: "TX_TOO_OLD", Confirmed: true, OnChainFrom: tx.From, OnChainTo: tx.To, OnChainAmount: tx.Amount}, nil
	}

	expected, err := decimal.NewFromString(order.UsdtCryptoAmount)
	if err != nil {
		return VerifyDetail{}, common.NewError(model.ErrorTxidVerifyFailed, "订单金额异常")
	}
	actual, err := decimal.NewFromString(tx.Amount)
	if err != nil {
		s.saveUnmatched(order, txid, order.UsdtChain, verifyPending, "AMOUNT_FORMAT_INVALID", tx)
		return VerifyDetail{Result: verifyPending, Reason: "AMOUNT_FORMAT_INVALID", Confirmed: true, OnChainFrom: tx.From, OnChainTo: tx.To, OnChainAmount: tx.Amount}, nil
	}
	diff := expected.Sub(actual).Abs()
	if diff.IsZero() {
		err = s.db.Transaction(func(txDB *gorm.DB) error {
			var duplicate model.Order
			if err := txDB.Where("usdt_tx_id = ?", txid).Take(&duplicate).Error; err == nil && duplicate.ID != order.ID {
				return common.NewError(model.ErrorTxidAlreadyUsed, "该交易哈希已被其他订单使用")
			}
			now := time.Now()
			order.Status = model.OrderStatusPaid
			order.PaidAt = &now
			order.UsdtTxID = nullableString(txid)
			if err := txDB.Save(&order).Error; err != nil {
				if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
					return common.NewError(model.ErrorTxidAlreadyUsed, "该交易哈希已被其他订单使用")
				}
				return err
			}
			return s.saveUnmatchedTx(txDB, order, txid, order.UsdtChain, verifyAutoApproved, "AUTO_APPROVED", tx)
		})
		if err != nil {
			return VerifyDetail{}, err
		}
		return VerifyDetail{Result: verifyAutoApproved, Reason: "AUTO_APPROVED", Confirmed: true, OnChainFrom: tx.From, OnChainTo: tx.To, OnChainAmount: tx.Amount}, nil
	}

	reason := "AMOUNT_MISMATCH:" + diff.String()
	s.saveUnmatched(order, txid, order.UsdtChain, verifyPending, reason, tx)
	return VerifyDetail{Result: verifyPending, Reason: reason, Confirmed: true, OnChainFrom: tx.From, OnChainTo: tx.To, OnChainAmount: tx.Amount}, nil
}

func (s *TXIDService) VerifyForWebhook(chain, txid, expectedWalletAddress, expectedCryptoAmount string, orderCreatedAt time.Time) *ChainVerifyResult {
	tx, err := s.queryTransaction(chain, txid, false)
	if err != nil {
		return nil
	}
	if tx == nil {
		return &ChainVerifyResult{Verified: false, Reason: "交易不存在"}
	}
	if !strings.EqualFold(tx.To, expectedWalletAddress) {
		return &ChainVerifyResult{Verified: false, Reason: "收款地址不匹配: expected=" + expectedWalletAddress + ", actual=" + tx.To}
	}
	if _, ok := usdtContracts[strings.ToLower(tx.ContractAddress)]; !ok {
		return &ChainVerifyResult{Verified: false, Reason: "非 USDT 合约交易"}
	}
	if tx.BlockTimestamp == nil {
		return nil
	}
	if *tx.BlockTimestamp < orderCreatedAt.Unix()-120 {
		return &ChainVerifyResult{Verified: false, Reason: "交易时间早于订单创建"}
	}
	expected, err := decimal.NewFromString(expectedCryptoAmount)
	if err != nil {
		return &ChainVerifyResult{Verified: false, Reason: "金额格式异常"}
	}
	actual, err := decimal.NewFromString(tx.Amount)
	if err != nil {
		return &ChainVerifyResult{Verified: false, Reason: "金额格式异常"}
	}
	if expected.Sub(actual).Abs().GreaterThan(decimal.RequireFromString("0.001")) {
		return &ChainVerifyResult{Verified: false, Reason: "金额不匹配: expected=" + expectedCryptoAmount + ", actual=" + tx.Amount}
	}
	return &ChainVerifyResult{Verified: true, Reason: "链上验证通过"}
}

func (s *TXIDService) queryTransaction(chain, txid string, requireSolidified bool) (*chainTransaction, error) {
	if strings.Contains(strings.ToLower(chain), "trc20") {
		return s.queryTronTransaction(txid, requireSolidified)
	}
	if strings.Contains(strings.ToLower(chain), "bep20") {
		return s.queryBSCTransaction(txid)
	}
	return nil, common.NewError(model.ErrorTxidVerifyFailed, "不支持的链类型: "+chain)
}

func (s *TXIDService) queryTronTransaction(txid string, requireSolidified bool) (*chainTransaction, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get("https://api.trongrid.io/v1/transactions/" + txid + "/events")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var parsed map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	if !asBool(parsed["success"]) {
		return nil, nil
	}
	data, _ := parsed["data"].([]any)
	for _, item := range data {
		event, _ := item.(map[string]any)
		if asString(event["event_name"]) != "Transfer" {
			continue
		}
		resultMap, _ := event["result"].(map[string]any)
		if resultMap == nil {
			continue
		}
		rawAmount, _ := decimal.NewFromString(asString(resultMap["value"]))
		amount := rawAmount.Shift(-6)
		var blockTimestamp *int64
		if blockTs := asInt64(event["block_timestamp"]); blockTs > 0 {
			value := blockTs / 1000
			blockTimestamp = &value
		}
		confirmed := !requireSolidified || s.checkTronConfirmed(txid)
		return &chainTransaction{
			From:            s.hexToTronBase58(asString(resultMap["from"])),
			To:              s.hexToTronBase58(asString(resultMap["to"])),
			Amount:          amount.String(),
			ContractAddress: asString(event["contract_address"]),
			Confirmed:       confirmed,
			BlockTimestamp:  blockTimestamp,
		}, nil
	}
	return nil, nil
}

func (s *TXIDService) checkTronConfirmed(txid string) bool {
	body, _ := json.Marshal(map[string]string{"value": txid})
	req, _ := http.NewRequest(http.MethodPost, "https://api.trongrid.io/walletsolidity/gettransactioninfobyid", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var parsed map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return false
	}
	if parsed["id"] == nil {
		return false
	}
	receipt, _ := parsed["receipt"].(map[string]any)
	if receipt == nil {
		return true
	}
	result := asString(receipt["result"])
	return result == "" || result == "SUCCESS" || result == "DEFAULT"
}

func (s *TXIDService) queryBSCTransaction(txid string) (*chainTransaction, error) {
	requestBody := map[string]any{
		"jsonrpc": "2.0",
		"method":  "eth_getTransactionReceipt",
		"params":  []any{txid},
		"id":      1,
	}
	payload, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest(http.MethodPost, "https://bsc-dataseed.bnbchain.org/", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var parsed map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	result, _ := parsed["result"].(map[string]any)
	if result == nil {
		return nil, nil
	}
	blockTimestamp := s.queryBSCBlockTimestamp(asString(result["blockNumber"]))
	confirmed := asString(result["status"]) == "0x1"
	logs, _ := result["logs"].([]any)
	transferSig := "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"
	for _, entry := range logs {
		logMap, _ := entry.(map[string]any)
		topicsAny, _ := logMap["topics"].([]any)
		if len(topicsAny) < 3 {
			continue
		}
		topics := make([]string, 0, len(topicsAny))
		for _, topic := range topicsAny {
			topics = append(topics, asString(topic))
		}
		if topics[0] != transferSig {
			continue
		}
		from := "0x" + topics[1][26:]
		to := "0x" + topics[2][26:]
		raw := strings.TrimPrefix(asString(logMap["data"]), "0x")
		value := new(big.Int)
		value.SetString(raw, 16)
		amount := decimal.NewFromBigInt(value, -18)
		return &chainTransaction{
			From:            from,
			To:              to,
			Amount:          amount.String(),
			ContractAddress: asString(logMap["address"]),
			Confirmed:       confirmed,
			BlockTimestamp:  blockTimestamp,
		}, nil
	}
	return &chainTransaction{Confirmed: confirmed, BlockTimestamp: blockTimestamp, Amount: "0"}, nil
}

func (s *TXIDService) queryBSCBlockTimestamp(blockNumberHex string) *int64 {
	if blockNumberHex == "" {
		return nil
	}
	requestBody := map[string]any{
		"jsonrpc": "2.0",
		"method":  "eth_getBlockByNumber",
		"params":  []any{blockNumberHex, false},
		"id":      2,
	}
	payload, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest(http.MethodPost, "https://bsc-dataseed.bnbchain.org/", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var parsed map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil
	}
	result, _ := parsed["result"].(map[string]any)
	if result == nil {
		return nil
	}
	tsHex := strings.TrimPrefix(asString(result["timestamp"]), "0x")
	if tsHex == "" {
		return nil
	}
	value := new(big.Int)
	value.SetString(tsHex, 16)
	ts := value.Int64()
	return &ts
}

func (s *TXIDService) saveUnmatched(order model.Order, txid, chain, status, reason string, tx *chainTransaction) {
	_ = s.db.Transaction(func(txDB *gorm.DB) error {
		return s.saveUnmatchedTx(txDB, order, txid, chain, status, reason, tx)
	})
}

func (s *TXIDService) saveUnmatchedTx(txDB *gorm.DB, order model.Order, txid, chain, status, reason string, tx *chainTransaction) error {
	entry := model.UnmatchedTransaction{
		OrderID:        &order.ID,
		TxID:           txid,
		Chain:          chain,
		ExpectedAmount: order.UsdtCryptoAmount,
		Source:         "USER_SUBMIT",
		Status:         status,
		VerifyReason:   reason,
		SubmittedAt:    time.Now(),
	}
	if tx != nil {
		entry.OnChainFrom = tx.From
		entry.OnChainTo = tx.To
		entry.OnChainAmount = tx.Amount
		if tx.Amount != "" && order.UsdtCryptoAmount != "" {
			expected, err1 := decimal.NewFromString(order.UsdtCryptoAmount)
			actual, err2 := decimal.NewFromString(tx.Amount)
			if err1 == nil && err2 == nil {
				entry.AmountDiff = expected.Sub(actual).Abs().String()
			}
		}
	}
	return txDB.Create(&entry).Error
}

func txValue(tx *chainTransaction, field string) string {
	if tx == nil {
		return ""
	}
	switch field {
	case "from":
		return tx.From
	case "to":
		return tx.To
	case "amount":
		return tx.Amount
	default:
		return ""
	}
}

func asInt64(value any) int64 {
	switch v := value.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	case json.Number:
		i, _ := v.Int64()
		return i
	default:
		return 0
	}
}

func (s *TXIDService) hexToTronBase58(raw string) string {
	if raw == "" || strings.HasPrefix(raw, "T") {
		return raw
	}
	hexAddress := strings.TrimPrefix(raw, "0x")
	address, err := hex.DecodeString("41" + hexAddress)
	if err != nil {
		return raw
	}
	first := sha256.Sum256(address)
	second := sha256.Sum256(first[:])
	full := append(address, second[:4]...)
	return base58Encode(full)
}

const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

func base58Encode(data []byte) string {
	value := new(big.Int).SetBytes(data)
	base := big.NewInt(58)
	zero := big.NewInt(0)
	mod := &big.Int{}
	result := make([]byte, 0)
	for value.Cmp(zero) > 0 {
		value.DivMod(value, base, mod)
		result = append(result, base58Alphabet[mod.Int64()])
	}
	for _, b := range data {
		if b != 0 {
			break
		}
		result = append(result, base58Alphabet[0])
	}
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return string(result)
}
