package waafipay

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/abdirizak-alaaja/waafipay-sdk/types"
)

// The signature was computed separately with openssl.
const (
	refundBody      = `{"event":"refund","merchant_id":10165,"user_id":"400394","payment":{"transaction_id":"1314550","original_transaction_id":"1303630","amount":30.5,"original_amount":60.2,"is_partial":true,"status":"APPROVED","reference_id":"R-1"},"new_field":1}`
	refundSignature = "b9b48af1f3e8bfe0b36b49cea9fe6ac281caf8a8934d1b92ef26927c757646df"
)

func refundHeader() http.Header {
	h := http.Header{}
	h.Set("X-Webhook-Timestamp", "1729587478")
	h.Set("X-Webhook-Event-Id", "1152")
	h.Set("X-Webhook-Signature", refundSignature)
	return h
}

func TestParseWebhook(t *testing.T) {
	event, err := parseWebhook(refundHeader(), []byte(refundBody), "test_secret", time.Unix(1729587478+60, 0))
	if err != nil {
		t.Fatal(err)
	}
	p := event.Payment
	if event.ID != "1152" || event.Event != EventRefund || event.MerchantID != 10165 ||
		p.Amount != "30.5" || p.OriginalAmount != "60.2" || !p.IsPartial || !p.Approved() || p.OriginalTransactionID != "1303630" {
		t.Errorf("event = %+v", event)
	}
}

func TestParseWebhookRejects(t *testing.T) {
	without := func(name string) http.Header { h := refundHeader(); h.Del(name); return h }
	otherID := refundHeader()
	otherID.Set("X-Webhook-Event-Id", "9999")
	for name, tc := range map[string]struct {
		header http.Header
		body   string
		secret string
		age    int64
		want   error
	}{
		"wrong secret":      {refundHeader(), refundBody, "other", 0, ErrWebhookSignature},
		"empty secret":      {refundHeader(), refundBody, "", 0, ErrWebhookSignature},
		"changed body":      {refundHeader(), refundBody + " ", "test_secret", 0, ErrWebhookSignature},
		"changed event ID":  {otherID, refundBody, "test_secret", 0, ErrWebhookSignature},
		"missing signature": {without("X-Webhook-Signature"), refundBody, "test_secret", 0, ErrWebhookSignature},
		"missing event ID":  {without("X-Webhook-Event-Id"), refundBody, "test_secret", 0, ErrWebhookSignature},
		"too old":           {refundHeader(), refundBody, "test_secret", 301, ErrWebhookTimestamp},
		"in the future":     {refundHeader(), refundBody, "test_secret", -301, ErrWebhookTimestamp},
	} {
		_, err := parseWebhook(tc.header, []byte(tc.body), tc.secret, time.Unix(1729587478+tc.age, 0))
		if !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", name, err, tc.want)
		}
	}
}

func TestWebhookHandler(t *testing.T) {
	const ping = `{"event":"webhook.test","payment":{"status":"APPROVED"}}`
	fail := errors.New("db down")
	for name, tc := range map[string]struct {
		method, body, secret string
		sign                 bool
		handleErr            error
		wantCode, wantCalls  int
	}{
		"ping without secret": {"POST", ping, "", false, nil, 200, 0},
		"ping":                {"POST", ping, "s", false, nil, 200, 0},
		"signed":              {"POST", refundBody, "s", true, nil, 200, 1},
		"handler error":       {"POST", refundBody, "s", true, fail, 500, 1},
		"unsigned":            {"POST", refundBody, "s", false, nil, 400, 0},
		"not JSON":            {"POST", "hello", "s", true, nil, 400, 0},
		"too large":           {"POST", strings.Repeat(" ", webhookMaxBody) + ping, "s", false, nil, 400, 0},
		"GET":                 {"GET", "", "s", false, nil, 405, 0},
	} {
		calls := 0
		h := WebhookHandler(tc.secret, func(context.Context, *types.WebhookEvent) error { calls++; return tc.handleErr })
		req := httptest.NewRequest(tc.method, "/webhook", strings.NewReader(tc.body))
		if tc.sign {
			ts := strconv.FormatInt(time.Now().Unix(), 10)
			mac := hmac.New(sha256.New, []byte(tc.secret))
			mac.Write([]byte(ts + ".7." + tc.body))
			req.Header.Set("X-Webhook-Timestamp", ts)
			req.Header.Set("X-Webhook-Event-Id", "7")
			req.Header.Set("X-Webhook-Signature", hex.EncodeToString(mac.Sum(nil)))
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.wantCode || calls != tc.wantCalls {
			t.Errorf("%s: code %d, calls %d; want %d, %d", name, rec.Code, calls, tc.wantCode, tc.wantCalls)
		}
	}
}

func TestRegisterWebhook(t *testing.T) {
	c, got := testClient(t, `{"responseCode":"2001","params":{"secret":"shh","webhookId":25,"eventType":"refund"}}`)
	resp, err := c.RegisterWebhook(context.Background(), WebhookRegisterRequest{URL: "https://api.example.com/webhook", EventType: EventRefund})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Params.Secret != "shh" || resp.Params.WebhookID != 25 {
		t.Errorf("params = %+v", resp.Params)
	}
	checkRequest(t, *got, "WEBHOOK_REGISTER", map[string]any{
		"merchantUid": "M1", "storeId": 42.0, "hppKey": "K1", "url": "https://api.example.com/webhook", "eventType": "refund",
	})
}

func TestUpdateAndDeleteWebhook(t *testing.T) {
	c, got := testClient(t, `{"responseCode":"2001","params":{"secret":"new"}}`)
	resp, err := c.UpdateWebhook(context.Background(), WebhookUpdateRequest{WebhookID: 10, URL: "https://api.example.com/v2"})
	if err != nil || resp.Params.Secret != "new" {
		t.Fatalf("resp = %+v, err = %v", resp, err)
	}
	checkRequest(t, *got, "WEBHOOK_UPDATE", map[string]any{
		"merchantUid": "M1", "storeId": 42.0, "hppKey": "K1", "webhookId": 10.0, "url": "https://api.example.com/v2",
	})
	if err := c.DeleteWebhook(context.Background(), 10); err != nil {
		t.Fatal(err)
	}
	checkRequest(t, *got, "WEBHOOK_DELETE", map[string]any{
		"merchantUid": "M1", "storeId": 42.0, "hppKey": "K1", "webhookId": 10.0,
	})
}

func TestListWebhooks(t *testing.T) {
	c, got := testClient(t, `{"params":{"data":[{"id":"25","url":"https://app.sample.com/webhook","merchantId":"10165"}]}}`)
	hooks, err := c.ListWebhooks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(hooks) != 1 || hooks[0].ID != 25 {
		t.Errorf("hooks = %+v", hooks)
	}
	checkRequest(t, *got, "WEBHOOK_LIST", map[string]any{"merchantUid": "M1", "storeId": 42.0, "hppKey": "K1"})

	c, _ = testClient(t, `{"responseCode":"5001","responseMsg":"nope"}`)
	if _, err := c.ListWebhooks(context.Background()); err == nil {
		t.Error("expected an error")
	}
}

func TestWebhookValidation(t *testing.T) {
	c, got := testClient(t, `{"responseCode":"2001"}`)
	ctx := context.Background()
	for _, u := range []string{"", "http://example.com", "https://10.0.0.1/hook", "https://example.com/" + strings.Repeat("a", 255)} {
		if _, err := c.RegisterWebhook(ctx, WebhookRegisterRequest{URL: u}); err == nil {
			t.Errorf("URL %q: expected an error", u)
		}
	}
	if _, err := c.RegisterWebhook(ctx, WebhookRegisterRequest{URL: "https://example.com", EventType: EventVoid}); err == nil {
		t.Error("expected an error for the event type")
	}
	if _, err := c.UpdateWebhook(ctx, WebhookUpdateRequest{WebhookID: 1}); err == nil {
		t.Error("expected an error for an empty update")
	}
	if err := c.DeleteWebhook(ctx, 0); err == nil {
		t.Error("expected an error without an ID")
	}
	if *got != nil {
		t.Error("an invalid request was sent")
	}
}
