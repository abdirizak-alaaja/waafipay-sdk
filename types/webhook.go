package types

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// WebhookID identifies a registered webhook. WaafiPay returns it as a number
// in some responses and as a string in others; both are accepted.
type WebhookID int64

// UnmarshalJSON implements json.Unmarshaler.
func (id *WebhookID) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	n, err := strconv.ParseInt(strings.Trim(string(data), `"`), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid webhook ID %s", data)
	}
	*id = WebhookID(n)
	return nil
}

// WaafiWebhookRegisterParams holds the service parameters of WEBHOOK_REGISTER.
type WaafiWebhookRegisterParams struct {
	WaafiHPPCredentials
	URL         string `json:"url"`
	EventType   string `json:"eventType,omitempty"`
	Description string `json:"description,omitempty"`
	PartnerUID  string `json:"partnerUid,omitempty"`
}

// WaafiWebhookUpdateParams holds the service parameters of WEBHOOK_UPDATE.
type WaafiWebhookUpdateParams struct {
	WaafiHPPCredentials
	WebhookID   WebhookID `json:"webhookId"`
	URL         string    `json:"url,omitempty"`
	Description string    `json:"description,omitempty"`
}

// WaafiWebhookDeleteParams holds the service parameters of WEBHOOK_DELETE.
type WaafiWebhookDeleteParams struct {
	WaafiHPPCredentials
	WebhookID WebhookID `json:"webhookId"`
}

// WaafiWebhookResponse is the response to WEBHOOK_REGISTER, WEBHOOK_UPDATE and
// WEBHOOK_DELETE. Params.Secret is only set when a webhook is created or its
// URL changes.
type WaafiWebhookResponse struct {
	WaafiResponseHeader
	Params struct {
		Secret    string    `json:"secret"`
		WebhookID WebhookID `json:"webhookId"`
		EventType string    `json:"eventType"`
		Message   string    `json:"message"`
	} `json:"params"`
}

// WaafiWebhookListResponse is the response to WEBHOOK_LIST.
type WaafiWebhookListResponse struct {
	WaafiResponseHeader
	Params struct {
		Data []WaafiWebhook `json:"data"`
	} `json:"params"`
}

// WaafiWebhook describes a registered webhook.
type WaafiWebhook struct {
	ID          WebhookID `json:"id"`
	URL         string    `json:"url"`
	Description string    `json:"description"`
	MerchantID  string    `json:"merchantId"`
	PartnerUID  string    `json:"partnerUid"`
}

// WebhookEvent is a notification WaafiPay posts to a webhook URL.
type WebhookEvent struct {
	// ID comes from X-Webhook-Event-Id. It is the same on every retry, so use
	// it to ignore repeated deliveries. Empty for test pings.
	ID string `json:"-"`
	// TraceID comes from X-Trace-ID. Quote it to WaafiPay support.
	TraceID string `json:"-"`

	Event            string         `json:"event"`
	Message          string         `json:"message"` // test pings only
	MerchantID       int64          `json:"merchant_id"`
	MerchantUID      string         `json:"merchant_uid"`
	UserID           string         `json:"user_id"`
	RequestID        string         `json:"request_id"` // refunds only
	CustomerIdentity string         `json:"customer_identity"`
	CardholderName   string         `json:"cardholder_name"`
	Payment          WebhookPayment `json:"payment"`
}

// WebhookPayment holds the transaction details of a WebhookEvent. Fields that
// WaafiPay left out are empty.
type WebhookPayment struct {
	// TransactionID is "0" when no transaction was created. For refund and
	// void events it is the ID of the refund or reversal.
	TransactionID         string `json:"transaction_id"`
	OriginalTransactionID string `json:"original_transaction_id"` // refund and void
	// OrderID is WaafiPay's own order ID. Your reference is ReferenceID.
	OrderID        string      `json:"order_id"`
	TransferCode   string      `json:"transfer_code"`
	Amount         json.Number `json:"amount"`
	OriginalAmount json.Number `json:"original_amount"` // refund
	IsPartial      bool        `json:"is_partial"`      // refund
	Currency       string      `json:"currency"`
	PaymentMethod  string      `json:"payment_method"`
	Fees           json.Number `json:"fees"`
	Status         string      `json:"status"`
	ReferenceID    string      `json:"reference_id"`
	Channel        string      `json:"channel"`
	Description    string      `json:"description"`
	Date           string      `json:"date"` // YYYY-MM-DD HH:MM:SS in UTC+3
}

// Approved reports whether the status is APPROVED. Check the event name too:
// an approved refund is not an approved payment.
func (p WebhookPayment) Approved() bool {
	return strings.EqualFold(p.Status, "APPROVED")
}
