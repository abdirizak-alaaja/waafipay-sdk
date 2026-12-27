package waafipay

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/abdirizak-alaaja/waafipay-sdk/types"
	"github.com/google/uuid"
)

const (
	responseCodeSuccess  = "2001"
	paymentMethodMWallet = "MWALLET_ACCOUNT"
)

// Formats WaafiPay can use to deliver data to the HPP callback URLs.
const (
	HPPRespPost  = 1
	HPPRespGet   = 2
	HPPRespToken = 4
)

var (
	referenceIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,50}$`)
	phonePattern       = regexp.MustCompile(`^[1-9][0-9]{0,49}$`)
)

// APIError is returned when WaafiPay answers a request but does not approve it.
type APIError struct {
	ResponseCode string
	ErrorCode    string
	ResponseMsg  string
	State        string // set when a refund, commit or cancellation was processed but not approved
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("waafipay: %s (responseCode %s, errorCode %s)", e.ResponseMsg, e.ResponseCode, e.ErrorCode)
	if e.State != "" {
		msg += ", state " + e.State
	}
	return msg
}

// HPPPurchaseRequest holds the data required to start a Hosted Payment Page purchase.
type HPPPurchaseRequest struct {
	ReferenceID        string  // your order or invoice number: letters, digits, "-", "_" and "."
	Amount             float64 // sent with two decimal places
	Currency           string  // e.g. USD, SLSH, DJF
	Description        string  // optional
	SubscriptionID     string  // payer's phone number with country code, without "+"
	SuccessCallbackURL string  // must be HTTPS
	FailureCallbackURL string  // must be HTTPS
	PaymentMethod      string  // defaults to MWALLET_ACCOUNT
	RespDataFormat     int     // defaults to HPPRespPost
}

// HPPRefundRequest holds the data required to refund an HPP purchase. Set
// TransactionID or ReferenceID. Amount may be less than the original amount.
type HPPRefundRequest struct {
	TransactionID string
	ReferenceID   string
	Amount        float64
	Description   string // optional
}

// HPPTransactionQuery selects a transaction. Set TransactionID or ReferenceID.
type HPPTransactionQuery struct {
	TransactionID string
	ReferenceID   string
}

// HPPPurchase creates a hosted payment page. Redirect the customer to
// Params.HPPURL to pay: a nil error means the page was created, not that the
// payment was made. Keep Params.ReferenceID for refunds and lookups, as
// WaafiPay may return it in a different form from the one you sent.
func (c *WaafiClient) HPPPurchase(ctx context.Context, req HPPPurchaseRequest) (*types.WaafiHPPPurchaseResponse, error) {
	if req.PaymentMethod == "" {
		req.PaymentMethod = paymentMethodMWallet
	}
	if req.RespDataFormat == 0 {
		req.RespDataFormat = HPPRespPost
	}

	amount, err := formatAmount(req.Amount)
	if err != nil {
		return nil, err
	}
	if !referenceIDPattern.MatchString(req.ReferenceID) {
		return nil, errors.New(`waafipay: reference ID must be 1-50 letters, digits, "-", "_" or "."`)
	}
	if len(req.Currency) < 3 {
		return nil, errors.New("waafipay: currency is required, e.g. USD")
	}
	if req.SubscriptionID == "" && req.PaymentMethod == paymentMethodMWallet {
		return nil, errors.New("waafipay: subscription ID is required for " + paymentMethodMWallet)
	}
	if req.SubscriptionID != "" && !phonePattern.MatchString(req.SubscriptionID) {
		return nil, errors.New(`waafipay: subscription ID must be digits starting with the country code, without "+" or leading zeros`)
	}
	for _, u := range []string{req.SuccessCallbackURL, req.FailureCallbackURL} {
		if parsed, err := url.Parse(u); err != nil || parsed.Scheme != "https" || parsed.Host == "" {
			return nil, fmt.Errorf("waafipay: callback URL %q must be an absolute HTTPS URL", u)
		}
	}
	switch req.RespDataFormat {
	case HPPRespPost, HPPRespGet, HPPRespToken:
	default:
		return nil, fmt.Errorf("waafipay: unknown response data format %d", req.RespDataFormat)
	}

	var resp types.WaafiHPPPurchaseResponse
	err = c.doHPP(ctx, "HPP_PURCHASE", types.WaafiHPPPurchaseParams{
		WaafiHPPCredentials: c.hppCredentials(),
		PaymentMethod:       req.PaymentMethod,
		SuccessCallbackURL:  req.SuccessCallbackURL,
		FailureCallbackURL:  req.FailureCallbackURL,
		RespDataFormat:      req.RespDataFormat,
		PayerInfo:           types.WaafiHPPPayerInfo{SubscriptionID: req.SubscriptionID},
		TransactionInfo: types.WaafiHPPTransactionInfo{
			ReferenceID: req.ReferenceID,
			Amount:      json.Number(amount),
			Currency:    req.Currency,
			Description: req.Description,
		},
	}, &resp, &resp.WaafiResponseHeader)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// HPPRefund refunds all or part of an HPP purchase. A refund that WaafiPay
// does not approve is returned as an *APIError.
//
// After a timeout or connection error the refund may still have gone through,
// so check before retrying.
func (c *WaafiClient) HPPRefund(ctx context.Context, req HPPRefundRequest) (*types.WaafiHPPRefundResponse, error) {
	amount, err := formatAmount(req.Amount)
	if err != nil {
		return nil, err
	}
	if req.TransactionID == "" && req.ReferenceID == "" {
		return nil, errors.New("waafipay: transaction ID or reference ID is required")
	}

	var resp types.WaafiHPPRefundResponse
	err = c.doHPP(ctx, "HPP_REFUNDPURCHASE", types.WaafiHPPRefundParams{
		WaafiHPPCredentials: c.hppCredentials(),
		Amount:              amount,
		TransactionID:       req.TransactionID,
		ReferenceID:         req.ReferenceID,
		Description:         req.Description,
	}, &resp, &resp.WaafiResponseHeader)
	if err != nil {
		return nil, err
	}
	if err := checkApproved(&resp.WaafiResponseHeader, resp.Params.State); err != nil {
		return nil, err
	}
	return &resp, nil
}

// HPPGetTransaction looks up an HPP transaction. A nil error means the lookup
// worked; check Params.Status for the outcome of the payment itself.
func (c *WaafiClient) HPPGetTransaction(ctx context.Context, query HPPTransactionQuery) (*types.WaafiHPPTranInfoResponse, error) {
	if query.TransactionID == "" && query.ReferenceID == "" {
		return nil, errors.New("waafipay: transaction ID or reference ID is required")
	}

	var resp types.WaafiHPPTranInfoResponse
	err := c.doHPP(ctx, "HPP_GETTRANINFO", types.WaafiHPPTranInfoParams{
		WaafiHPPCredentials: c.hppCredentials(),
		TransactionID:       query.TransactionID,
		ReferenceID:         query.ReferenceID,
	}, &resp, &resp.WaafiResponseHeader)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *WaafiClient) hppCredentials() types.WaafiHPPCredentials {
	return types.WaafiHPPCredentials{
		MerchantUID: c.cfg.MerchantUID,
		StoreID:     c.cfg.StoreID,
		HPPKey:      c.cfg.HPPKey,
	}
}

// doHPP sends a request authenticated with the HPP credentials.
func (c *WaafiClient) doHPP(ctx context.Context, service string, params, out any, header *types.WaafiResponseHeader) error {
	if c.cfg.MerchantUID == "" || c.cfg.StoreID == 0 || c.cfg.HPPKey == "" {
		return errors.New("waafipay: MerchantUID, StoreID and HPPKey must be configured to use HPP and webhooks")
	}
	return c.send(ctx, service, params, out, header)
}

// send posts a request and decodes the reply into out. header must point to
// the response header inside out.
func (c *WaafiClient) send(ctx context.Context, service string, params, out any, header *types.WaafiResponseHeader) error {
	body, err := json.Marshal(types.WaafiHPPRequest{
		SchemaVersion: "1.0",
		RequestID:     uuid.New().String(),
		Timestamp:     time.Now().Format("2006-01-02 15:04:05.000"),
		ChannelName:   "WEB",
		ServiceName:   service,
		ServiceParams: params,
	})
	if err != nil {
		return fmt.Errorf("waafipay: encoding request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("waafipay: creating request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("waafipay: sending request: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		return fmt.Errorf("waafipay: unexpected HTTP status %d", httpResp.StatusCode)
	}
	if err := json.NewDecoder(httpResp.Body).Decode(out); err != nil {
		return fmt.Errorf("waafipay: decoding response: %w", err)
	}
	if header.ResponseCode != responseCodeSuccess {
		return newAPIError(header)
	}
	return nil
}

// checkApproved returns an *APIError unless state is approved.
func checkApproved(header *types.WaafiResponseHeader, state string) error {
	if strings.EqualFold(state, "approved") {
		return nil
	}
	apiErr := newAPIError(header)
	apiErr.State = state
	if apiErr.State == "" {
		apiErr.State = "unknown"
	}
	return apiErr
}

func newAPIError(h *types.WaafiResponseHeader) *APIError {
	return &APIError{ResponseCode: h.ResponseCode, ErrorCode: h.ErrorCode, ResponseMsg: h.ResponseMsg}
}

func formatAmount(amount float64) (string, error) {
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount < 0.01 {
		return "", errors.New("waafipay: amount must be at least 0.01")
	}
	return strconv.FormatFloat(amount, 'f', 2, 64), nil
}
