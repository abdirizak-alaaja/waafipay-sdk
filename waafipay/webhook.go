package waafipay

import (
	"context"
	"errors"
	"net"
	"net/url"

	"github.com/abdirizak-alaaja/waafipay-sdk/types"
)

// Webhook event names. WaafiPay may add more; ignore the ones you do not know.
const (
	EventAuthorization = "authorization"
	EventDeclined      = "declined"
	EventRefund        = "refund"
	EventVoid          = "void"
	EventTest          = "webhook.test"
)

// WebhookRegisterRequest holds the data required to register a webhook.
type WebhookRegisterRequest struct {
	URL         string // public HTTPS URL on a domain name, at most 255 characters
	EventType   string // EventAuthorization, EventRefund, or empty for the default webhook
	Description string // optional
	PartnerUID  string // optional
}

// WebhookUpdateRequest holds the changes to a webhook. Set URL, Description or both.
type WebhookUpdateRequest struct {
	WebhookID   types.WebhookID
	URL         string
	Description string
}

// RegisterWebhook registers a webhook URL. WaafiPay pings the URL during the
// call, so your server must already be running and answer within one second;
// WebhookHandler does this even before you have a secret.
//
// Store Params.Secret safely: WaafiPay does not show it again.
func (c *WaafiClient) RegisterWebhook(ctx context.Context, req WebhookRegisterRequest) (*types.WaafiWebhookResponse, error) {
	if err := checkWebhookURL(req.URL); err != nil {
		return nil, err
	}
	switch req.EventType {
	case "", EventAuthorization, EventRefund:
	default:
		return nil, errors.New("waafipay: webhook event type must be authorization, refund or empty")
	}
	return c.webhookCall(ctx, "WEBHOOK_REGISTER", types.WaafiWebhookRegisterParams{
		WaafiHPPCredentials: c.hppCredentials(),
		URL:                 req.URL,
		EventType:           req.EventType,
		Description:         req.Description,
		PartnerUID:          req.PartnerUID,
	})
}

// UpdateWebhook changes a webhook. If the URL changes, WaafiPay pings the new
// URL and returns a new Params.Secret; the old secret stops working immediately.
func (c *WaafiClient) UpdateWebhook(ctx context.Context, req WebhookUpdateRequest) (*types.WaafiWebhookResponse, error) {
	if req.WebhookID <= 0 {
		return nil, errors.New("waafipay: webhook ID is required")
	}
	if req.URL == "" && req.Description == "" {
		return nil, errors.New("waafipay: webhook URL or description is required")
	}
	if req.URL != "" {
		if err := checkWebhookURL(req.URL); err != nil {
			return nil, err
		}
	}
	return c.webhookCall(ctx, "WEBHOOK_UPDATE", types.WaafiWebhookUpdateParams{
		WaafiHPPCredentials: c.hppCredentials(),
		WebhookID:           req.WebhookID,
		URL:                 req.URL,
		Description:         req.Description,
	})
}

// DeleteWebhook removes a webhook. Its events then go to the default webhook, if any.
func (c *WaafiClient) DeleteWebhook(ctx context.Context, id types.WebhookID) error {
	if id <= 0 {
		return errors.New("waafipay: webhook ID is required")
	}
	_, err := c.webhookCall(ctx, "WEBHOOK_DELETE", types.WaafiWebhookDeleteParams{
		WaafiHPPCredentials: c.hppCredentials(),
		WebhookID:           id,
	})
	return err
}

// ListWebhooks returns the registered webhooks. Secrets are never included.
func (c *WaafiClient) ListWebhooks(ctx context.Context) ([]types.WaafiWebhook, error) {
	var resp types.WaafiWebhookListResponse
	err := c.doHPP(ctx, "WEBHOOK_LIST", c.hppCredentials(), &resp, &resp.WaafiResponseHeader)

	// The documented reply has no responseCode, so accept that if it has data.
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.ResponseCode == "" && resp.Params.Data != nil {
		err = nil
	}
	if err != nil {
		return nil, err
	}
	return resp.Params.Data, nil
}

func (c *WaafiClient) webhookCall(ctx context.Context, service string, params any) (*types.WaafiWebhookResponse, error) {
	var resp types.WaafiWebhookResponse
	if err := c.doHPP(ctx, service, params, &resp, &resp.WaafiResponseHeader); err != nil {
		return nil, err
	}
	return &resp, nil
}

func checkWebhookURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || net.ParseIP(u.Hostname()) != nil || len(raw) > 255 {
		return errors.New("waafipay: webhook URL must be an HTTPS URL on a domain name, at most 255 characters")
	}
	return nil
}
