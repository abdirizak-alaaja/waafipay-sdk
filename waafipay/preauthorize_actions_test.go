package waafipay

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/abdirizak-alaaja/waafipay-sdk/types"
)

// preauthActions runs each action and returns the transaction ID from its reply.
var preauthActions = map[string]func(c *WaafiClient, id, description string) (string, error){
	"API_PREAUTHORIZE_COMMIT": func(c *WaafiClient, id, description string) (string, error) {
		resp, err := c.CommitPreauthorization(context.Background(), PreauthorizationActionRequest{TransactionID: id, Description: description})
		if err != nil {
			return "", err
		}
		return resp.Params.TransactionID, nil
	},
	"API_PREAUTHORIZE_CANCEL": func(c *WaafiClient, id, description string) (string, error) {
		resp, err := c.CancelPreauthorization(context.Background(), PreauthorizationActionRequest{TransactionID: id, Description: description})
		if err != nil {
			return "", err
		}
		return resp.Params.TransactionID, nil
	},
	"API_REFUND": func(c *WaafiClient, id, description string) (string, error) {
		resp, err := c.RefundPreauthorization(context.Background(), PreauthorizationRefundRequest{TransactionID: id, Amount: 2.5, Description: description})
		if err != nil {
			return "", err
		}
		return resp.Params.TransactionID, nil
	},
}

func TestPreauthActions(t *testing.T) {
	for service, run := range preauthActions {
		t.Run(service, func(t *testing.T) {
			c, got := testClient(t, `{"responseCode":"2001","errorCode":"0","responseMsg":"RCS_SUCCESS","params":{"description":"success","state":"approved","transactionId":"1268665","referenceId":"1234"}}`)
			id, err := run(c, "1268664", "Order 1234")
			if err != nil {
				t.Fatal(err)
			}
			if id != "1268665" {
				t.Errorf("transaction ID = %q", id)
			}
			want := map[string]any{
				"merchantUid": "M1", "apiUserId": "U1", "apiKey": "A1",
				"transactionId": "1268664", "description": "Order 1234",
			}
			if service == "API_REFUND" {
				want["amount"] = "2.50"
			}
			checkRequest(t, *got, service, want)
		})
	}
}

func TestPreauthActionsNotApproved(t *testing.T) {
	for reply, want := range map[string]APIError{
		`{"responseCode":"5202","errorCode":"E10207","responseMsg":"RCS_TRAN_ALREADY_CANCELLED"}`: {ResponseCode: "5202", ErrorCode: "E10207", ResponseMsg: "RCS_TRAN_ALREADY_CANCELLED"},
		`{"responseCode":"2001","params":{"state":"declined"}}`:                                   {ResponseCode: "2001", State: "declined"},
	} {
		for service, run := range preauthActions {
			c, _ := testClient(t, reply)
			_, err := run(c, "9", "")
			var apiErr *APIError
			if !errors.As(err, &apiErr) || *apiErr != want {
				t.Errorf("%s: err = %v, want %+v", service, err, want)
			}
		}
	}
}

func TestPreauthActionsValidation(t *testing.T) {
	c, got := testClient(t, `{"responseCode":"2001","params":{"state":"approved"}}`)
	noCreds := NewClient(types.WaafipayMerchantConfig{APIURL: c.baseURL, MerchantUID: "M1"})
	for service, run := range preauthActions {
		if _, err := run(c, "", ""); err == nil {
			t.Errorf("%s: expected an error without a transaction ID", service)
		}
		if _, err := run(c, "9", strings.Repeat("a", 256)); err == nil {
			t.Errorf("%s: expected an error for a long description", service)
		}
		if _, err := run(noCreds, "9", ""); err == nil {
			t.Errorf("%s: expected an error without API credentials", service)
		}
	}
	if _, err := c.RefundPreauthorization(context.Background(), PreauthorizationRefundRequest{TransactionID: "9"}); err == nil {
		t.Error("expected an error for a zero amount")
	}
	if *got != nil {
		t.Error("an invalid request was sent")
	}
}
