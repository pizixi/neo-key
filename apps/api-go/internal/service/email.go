package service

import (
	"bytes"
	"html/template"

	"github.com/google/uuid"
	"github.com/neo-key/api-go/internal/model"
	gomail "gopkg.in/mail.v2"
)

type EmailService struct {
	baseService
	enabled bool
	siteURL string
	from    string
}

type emailItem struct {
	Title    string
	SpecName string
	Keys     []string
}

func (s *EmailService) SendDelivery(orderID uuid.UUID) {
	if !s.enabled {
		return
	}

	var order model.Order
	if err := s.db.Where("id = ?", orderID).Take(&order).Error; err != nil || stringsTrim(order.Email) == "" {
		return
	}
	var orderItems []model.OrderItem
	var cardKeys []model.CardKey
	_ = s.db.Where("order_id = ?", orderID).Find(&orderItems).Error
	_ = s.db.Where("order_id = ?", orderID).Find(&cardKeys).Error

	itemMap := make(map[uuid.UUID]model.OrderItem, len(orderItems))
	for _, item := range orderItems {
		itemMap[item.ID] = item
	}
	groups := map[uuid.UUID][]string{}
	for _, key := range cardKeys {
		if key.OrderItemID != nil {
			groups[*key.OrderItemID] = append(groups[*key.OrderItemID], key.Content)
		}
	}

	items := make([]emailItem, 0, len(groups))
	for orderItemID, keys := range groups {
		item, ok := itemMap[orderItemID]
		if !ok {
			continue
		}
		items = append(items, emailItem{
			Title:    item.ProductTitle,
			SpecName: item.SpecName,
			Keys:     keys,
		})
	}

	siteName, _ := s.getConfig("site_name")
	if siteName == "" {
		siteName = "Neo Key"
	}
	html, err := s.buildHTML(order, siteName, items)
	if err != nil {
		return
	}

	message := gomail.NewMessage()
	message.SetHeader("From", s.from)
	message.SetHeader("To", order.Email)
	message.SetHeader("Subject", "【"+siteName+"】订单发货通知 - "+order.ID.String()[:8])
	message.SetBody("text/html", html)

	dialer := gomail.NewDialer(s.cfg.MailHost, s.cfg.MailPort, s.cfg.MailUsername, s.cfg.MailPassword)
	dialer.SSL = s.cfg.MailPort == 465
	if err := dialer.DialAndSend(message); err != nil {
		logWarn("send email failed: order=%s err=%v", orderID, err)
	}
}

func (s *EmailService) buildHTML(order model.Order, siteName string, items []emailItem) (string, error) {
	const tpl = `
<!DOCTYPE html>
<html lang="zh-CN">
<body style="margin:0;padding:0;background:#f4f4f7;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,'Helvetica Neue',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background:#f4f4f7;padding:24px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="max-width:600px;width:100%;background:#fff;border-radius:8px;overflow:hidden;">
<tr><td style="background:linear-gradient(135deg,#667eea 0%,#764ba2 100%);padding:32px 40px;text-align:center;color:#fff;font-size:24px;font-weight:600;">{{.SiteName}}</td></tr>
<tr><td style="padding:32px 40px 0;"><h2 style="margin:0 0 8px;">订单发货通知</h2><p style="margin:0;color:#666;">您的订单已完成发货，以下是您购买的卡密信息：</p></td></tr>
<tr><td style="padding:24px 40px;">
<table width="100%" cellpadding="0" cellspacing="0" style="background:#f8f9fa;border-radius:6px;padding:16px;">
<tr><td style="padding:4px 16px;color:#888;">订单编号</td><td style="padding:4px 16px;text-align:right;font-family:monospace;">{{.OrderID}}</td></tr>
<tr><td style="padding:4px 16px;color:#888;">支付金额</td><td style="padding:4px 16px;text-align:right;font-weight:600;">¥{{.Amount}}</td></tr>
<tr><td style="padding:4px 16px;color:#888;">下单时间</td><td style="padding:4px 16px;text-align:right;">{{.CreatedAt}}</td></tr>
</table></td></tr>
<tr><td style="padding:0 40px 24px;">
{{range .Items}}
<div style="margin-bottom:16px;border:1px solid #e8e8e8;border-radius:6px;overflow:hidden;">
<div style="background:#f0f0f5;padding:10px 16px;font-size:14px;font-weight:600;">{{.Title}}{{if .SpecName}} [{{.SpecName}}]{{end}}</div>
<div style="padding:12px 16px;">
{{range .Keys}}
<div style="background:#fafafa;border:1px solid #eee;border-radius:4px;padding:8px 12px;margin-bottom:6px;font-family:'Courier New',Courier,monospace;">{{.}}</div>
{{end}}
</div></div>
{{end}}
</td></tr>
<tr><td style="padding:0 40px 24px;"><div style="background:#fff8e1;border:1px solid #ffe082;border-radius:6px;padding:12px 16px;color:#f57f17;">请妥善保管卡密信息，切勿泄露给他人。如有任何问题，请联系客服。</div></td></tr>
<tr><td style="padding:0 40px 32px;text-align:center;"><a href="{{.OrderURL}}" style="display:inline-block;background:linear-gradient(135deg,#667eea 0%,#764ba2 100%);color:#fff;text-decoration:none;padding:12px 32px;border-radius:6px;">查看订单详情</a></td></tr>
<tr><td style="background:#f8f9fa;padding:20px 40px;text-align:center;border-top:1px solid #eee;color:#999;">此邮件由系统自动发送，请勿直接回复</td></tr>
</table></td></tr>
</table>
</body></html>`

	data := map[string]any{
		"SiteName":  siteName,
		"OrderID":   order.ID,
		"Amount":    order.ActualAmount,
		"CreatedAt": order.CreatedAt.Format("2006-01-02 15:04:05"),
		"OrderURL":  stringsTrim(s.siteURL) + "/order/query?orderId=" + order.ID.String(),
		"Items":     items,
	}
	t, err := template.New("email").Parse(tpl)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
