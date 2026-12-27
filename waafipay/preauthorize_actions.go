package waafipay

import (
	"context"
	"errors"

	"github.com/abdirizak-alaaja/waafipay-sdk/types"
)

// PreauthorizationActionRequest selects the preauthorization to commit or cancel.
type PreauthorizationActionRequest struct {
	TransactionID string // Params.TransactionID returned by Preauthorize
	Description   string // optional, at most 255 characters
}

// PreauthorizationRefundRequest holds the data required to refund a committed
// preauthorization.
type PreauthorizationRefundRequest struct {
	TransactionID string
	Amount        float64 // sent with two decimal places
	Description   string  // optional, at most 255 characters
}

// CommitPreauthorization captures the funds held by Preauthorize. It only works
// at the preauthorization stage, before the hold is committed or cancelled. A
// commit that WaafiPay does not approve is returned as an *APIError.
//
// After a timeout or connection error the commit may still have gone through,
// so check before retrying.
func (c *WaafiClient) CommitPreauthorization(ctx context.Context, req PreauthorizationActionRequest) (*types.WaafiCommitResponse, error) {
	if err := checkPreauthAction(req.TransactionID, req.Description); err != nil {
		return nil, err
	}

	var body types.WaafiCommitRequest
	body.ServiceParams.MerchantUID = c.cfg.MerchantUID
	body.ServiceParams.APIUserID = c.cfg.APIUserID
	body.ServiceParams.APIKey = c.cfg.APIKey
	body.ServiceParams.TransactionID = req.TransactionID
	body.ServiceParams.Description = req.Description

	var resp types.WaafiCommitResponse
	if err := c.doAPI(ctx, "API_PREAUTHORIZE_COMMIT", body.ServiceParams, &resp, &resp.WaafiResponseHeader); err != nil {
		return nil, err
	}
	if err := checkApproved(&resp.WaafiResponseHeader, resp.Params.State); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CancelPreauthorization releases the funds held by Preauthorize. It only works
// at the preauthorization stage, before the hold is committed or cancelled. A
// cancellation that WaafiPay does not approve is returned as an *APIError.
func (c *WaafiClient) CancelPreauthorization(ctx context.Context, req PreauthorizationActionRequest) (*types.WaafiCancelResponse, error) {
	if err := checkPreauthAction(req.TransactionID, req.Description); err != nil {
		return nil, err
	}

	var body types.WaafiCancelRequest
	body.ServiceParams.MerchantUID = c.cfg.MerchantUID
	body.ServiceParams.APIUserID = c.cfg.APIUserID
	body.ServiceParams.APIKey = c.cfg.APIKey
	body.ServiceParams.TransactionID = req.TransactionID
	body.ServiceParams.Description = req.Description

	var resp types.WaafiCancelResponse
	if err := c.doAPI(ctx, "API_PREAUTHORIZE_CANCEL", body.ServiceParams, &resp, &resp.WaafiResponseHeader); err != nil {
		return nil, err
	}
	if err := checkApproved(&resp.WaafiResponseHeader, resp.Params.State); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RefundPreauthorization refunds a committed preauthorization. It only works
// after CommitPreauthorization has succeeded; before that, use
// CancelPreauthorization to release the funds. A refund that WaafiPay does not
// approve is returned as an *APIError.
//
// It uses the API_REFUND service, which WaafiPay's public documentation does
// not describe. Confirm it with WaafiPay or in their sandbox before relying on it.
//
// After a timeout or connection error the refund may still have gone through,
// so check before retrying.
func (c *WaafiClient) RefundPreauthorization(ctx context.Context, req PreauthorizationRefundRequest) (*types.WaafiRefundResponse, error) {
	if err := checkPreauthAction(req.TransactionID, req.Description); err != nil {
		return nil, err
	}
	amount, err := formatAmount(req.Amount)
	if err != nil {
		return nil, err
	}

	var body types.WaafiRefundRequest
	body.ServiceParams.MerchantUID = c.cfg.MerchantUID
	body.ServiceParams.APIUserID = c.cfg.APIUserID
	body.ServiceParams.APIKey = c.cfg.APIKey
	body.ServiceParams.TransactionID = req.TransactionID
	body.ServiceParams.Amount = amount
	body.ServiceParams.Description = req.Description

	var resp types.WaafiRefundResponse
	if err := c.doAPI(ctx, "API_REFUND", body.ServiceParams, &resp, &resp.WaafiResponseHeader); err != nil {
		return nil, err
	}
	if err := checkApproved(&resp.WaafiResponseHeader, resp.Params.State); err != nil {
		return nil, err
	}
	return &resp, nil
}

// doAPI sends a request authenticated with the API user credentials.
func (c *WaafiClient) doAPI(ctx context.Context, service string, params, out any, header *types.WaafiResponseHeader) error {
	if c.cfg.MerchantUID == "" || c.cfg.APIUserID == "" || c.cfg.APIKey == "" {
		return errors.New("waafipay: MerchantUID, APIUserID and APIKey must be configured to use preauthorizations")
	}
	return c.send(ctx, service, params, out, header)
}

func checkPreauthAction(transactionID, description string) error {
	if transactionID == "" || len(transactionID) > 50 {
		return errors.New("waafipay: transaction ID must be 1-50 characters")
	}
	if len([]rune(description)) > 255 {
		return errors.New("waafipay: description must be at most 255 characters")
	}
	return nil
}
