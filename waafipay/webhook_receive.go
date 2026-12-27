package waafipay

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/abdirizak-alaaja/waafipay-sdk/types"
)

const (
	webhookMaxAge  = 5 * time.Minute
	webhookMaxBody = 1 << 20
)

var (
	// ErrWebhookSignature means the webhook is not proven to come from WaafiPay.
	ErrWebhookSignature = errors.New("waafipay: invalid webhook signature")
	// ErrWebhookTimestamp means the webhook was signed more than 5 minutes from now.
	ErrWebhookTimestamp = errors.New("waafipay: webhook timestamp outside the allowed window")
)

// WebhookHandler returns an HTTP handler that verifies webhooks and passes them
// to handle. Test pings are answered without calling handle.
//
// If handle returns an error the reply is 500 and WaafiPay retries later;
// otherwise it is 200. handle must return within a few seconds, and must:
//   - ignore events whose ID it has already processed
//   - return nil for event names it does not know
//
// secret is the one returned when this URL was registered. While it is empty,
// only test pings are accepted, which lets you register the URL.
func WebhookHandler(secret string, handle func(context.Context, *types.WebhookEvent) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, webhookMaxBody))
		if err != nil {
			http.Error(w, "invalid webhook", http.StatusBadRequest)
			return
		}
		event, err := ParseWebhook(r.Header, body, secret)
		if err != nil {
			http.Error(w, "invalid webhook", http.StatusBadRequest)
			return
		}
		if event.Event != EventTest {
			if err := handle(r.Context(), event); err != nil {
				http.Error(w, "webhook processing failed", http.StatusInternalServerError)
				return
			}
		}
		w.WriteHeader(http.StatusOK)
	})
}

// ParseWebhook verifies and decodes a webhook. body must be the raw request
// body. Use it when WebhookHandler does not fit your framework.
//
// Test pings (EventTest) are unsigned, so they are returned unverified and
// without payment details. Answer them with 200.
func ParseWebhook(header http.Header, body []byte, secret string) (*types.WebhookEvent, error) {
	return parseWebhook(header, body, secret, time.Now())
}

func parseWebhook(header http.Header, body []byte, secret string, now time.Time) (*types.WebhookEvent, error) {
	var kind struct {
		Event       string `json:"event"`
		Message     string `json:"message"`
		MerchantUID string `json:"merchant_uid"`
	}
	if err := json.Unmarshal(body, &kind); err != nil {
		return nil, fmt.Errorf("waafipay: decoding webhook: %w", err)
	}
	if kind.Event == EventTest {
		return &types.WebhookEvent{Event: kind.Event, Message: kind.Message, MerchantUID: kind.MerchantUID}, nil
	}

	if secret == "" {
		return nil, fmt.Errorf("%w: no secret configured", ErrWebhookSignature)
	}
	timestamp := header.Get("X-Webhook-Timestamp")
	eventID := header.Get("X-Webhook-Event-Id")
	signature, err := hex.DecodeString(header.Get("X-Webhook-Signature"))
	if err != nil || timestamp == "" || eventID == "" {
		return nil, ErrWebhookSignature
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "." + eventID + "."))
	mac.Write(body)
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return nil, ErrWebhookSignature
	}

	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return nil, ErrWebhookTimestamp
	}
	signedAt := time.Unix(seconds, 0)
	if signedAt.Before(now.Add(-webhookMaxAge)) || signedAt.After(now.Add(webhookMaxAge)) {
		return nil, ErrWebhookTimestamp
	}

	var event types.WebhookEvent
	if err := json.Unmarshal(body, &event); err != nil {
		return nil, fmt.Errorf("waafipay: decoding webhook: %w", err)
	}
	event.ID = eventID
	event.TraceID = header.Get("X-Trace-ID")
	return &event, nil
}
