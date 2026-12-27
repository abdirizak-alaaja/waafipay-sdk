package waafipay

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/abdirizak-alaaja/waafipay-sdk/types"
)

// testClient returns a client whose server always answers with reply, and the
// last request body that server received.
func testClient(t *testing.T, reply string) (*WaafiClient, *map[string]any) {
	t.Helper()
	got := new(map[string]any)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(got); err != nil {
			t.Errorf("invalid request body: %v", err)
		}
		io.WriteString(w, reply)
	}))
	t.Cleanup(srv.Close)
	return NewClient(types.WaafipayMerchantConfig{
		APIURL: srv.URL + "/asm", MerchantUID: "M1", APIUserID: "U1", APIKey: "A1", StoreID: 42, HPPKey: "K1",
	}), got
}

func checkRequest(t *testing.T, got map[string]any, service string, params map[string]any) {
	t.Helper()
	if got["serviceName"] != service {
		t.Errorf("serviceName = %v, want %s", got["serviceName"], service)
	}
	if !reflect.DeepEqual(got["serviceParams"], params) {
		t.Errorf("serviceParams =\n%v\nwant\n%v", got["serviceParams"], params)
	}
}

func validPurchase() HPPPurchaseRequest {
	return HPPPurchaseRequest{
		ReferenceID: "422334", Amount: 10, Currency: "USD", SubscriptionID: "252611111111",
		SuccessCallbackURL: "https://example.com/ok", FailureCallbackURL: "https://example.com/fail",
	}
}

func TestHPPPurchase(t *testing.T) {
	c, got := testClient(t, `{"responseCode":"2001","errorCode":"0","params":{"hppUrl":"https://pay/x","directPaymentLink":"https://pay/x?r=1","orderId":"1185941","referenceId":"OrderId_422334"}}`)
	resp, err := c.HPPPurchase(context.Background(), validPurchase())
	if err != nil {
		t.Fatal(err)
	}
	if resp.Params.HPPURL != "https://pay/x" || resp.Params.OrderID != "1185941" {
		t.Errorf("params = %+v", resp.Params)
	}
	checkRequest(t, *got, "HPP_PURCHASE", map[string]any{
		"merchantUid": "M1", "storeId": 42.0, "hppKey": "K1",
		"paymentMethod":         "MWALLET_ACCOUNT",
		"hppSuccessCallbackUrl": "https://example.com/ok",
		"hppFailureCallbackUrl": "https://example.com/fail",
		"hppRespDataFormat":     1.0,
		"payerInfo":             map[string]any{"subscriptionId": "252611111111"},
		"transactionInfo":       map[string]any{"referenceId": "422334", "amount": 10.0, "currency": "USD"},
	})
}

func TestHPPPurchaseValidation(t *testing.T) {
	c, got := testClient(t, `{}`)
	for name, change := range map[string]func(*HPPPurchaseRequest){
		"zero amount":    func(r *HPPPurchaseRequest) { r.Amount = 0 },
		"bad reference":  func(r *HPPPurchaseRequest) { r.ReferenceID = "order #1" },
		"no currency":    func(r *HPPPurchaseRequest) { r.Currency = "" },
		"no phone":       func(r *HPPPurchaseRequest) { r.SubscriptionID = "" },
		"plus in phone":  func(r *HPPPurchaseRequest) { r.SubscriptionID = "+252611111111" },
		"http callback":  func(r *HPPPurchaseRequest) { r.SuccessCallbackURL = "http://example.com" },
		"no callback":    func(r *HPPPurchaseRequest) { r.FailureCallbackURL = "" },
		"unknown format": func(r *HPPPurchaseRequest) { r.RespDataFormat = 3 },
	} {
		req := validPurchase()
		change(&req)
		if _, err := c.HPPPurchase(context.Background(), req); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if *got != nil {
		t.Error("an invalid request was sent")
	}
}

func TestHPPRefund(t *testing.T) {
	c, got := testClient(t, `{"responseCode":"2001","params":{"state":"approved","transactionId":"9"}}`)
	resp, err := c.HPPRefund(context.Background(), HPPRefundRequest{ReferenceID: "OrderId_422334", Amount: 2.5})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Params.TransactionID != "9" {
		t.Errorf("params = %+v", resp.Params)
	}
	checkRequest(t, *got, "HPP_REFUNDPURCHASE", map[string]any{
		"merchantUid": "M1", "storeId": 42.0, "hppKey": "K1", "amount": "2.50", "referenceId": "OrderId_422334",
	})
	if _, err := c.HPPRefund(context.Background(), HPPRefundRequest{Amount: 1}); err == nil {
		t.Error("expected an error without an ID")
	}
}

func TestHPPRefundNotApproved(t *testing.T) {
	for reply, want := range map[string]APIError{
		`{"responseCode":"5202","errorCode":"E10207","responseMsg":"RCS_TRAN_ALREADY_CANCELLED"}`: {ResponseCode: "5202", ErrorCode: "E10207", ResponseMsg: "RCS_TRAN_ALREADY_CANCELLED"},
		`{"responseCode":"2001","params":{"state":"declined"}}`:                                   {ResponseCode: "2001", State: "declined"},
	} {
		c, _ := testClient(t, reply)
		_, err := c.HPPRefund(context.Background(), HPPRefundRequest{TransactionID: "9", Amount: 1})
		var apiErr *APIError
		if !errors.As(err, &apiErr) || *apiErr != want {
			t.Errorf("err = %v, want %+v", err, want)
		}
	}
}

func TestHPPGetTransaction(t *testing.T) {
	c, got := testClient(t, `{"responseCode":"2001","params":{"amount":"2.0","tranAmount":2.0,"status":"Approved","transactionId":"126895"}}`)
	resp, err := c.HPPGetTransaction(context.Background(), HPPTransactionQuery{ReferenceID: "R1"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Params.Amount != "2.0" || resp.Params.TranAmount != "2.0" || resp.Params.Status != "Approved" {
		t.Errorf("params = %+v", resp.Params)
	}
	checkRequest(t, *got, "HPP_GETTRANINFO", map[string]any{
		"merchantUid": "M1", "storeId": 42.0, "hppKey": "K1", "referenceId": "R1",
	})
}

func TestHPPRequiresCredentials(t *testing.T) {
	c := NewClient(types.WaafipayMerchantConfig{MerchantUID: "M1"})
	if _, err := c.HPPGetTransaction(context.Background(), HPPTransactionQuery{ReferenceID: "R1"}); err == nil {
		t.Error("expected an error without HPP credentials")
	}
}

func TestPreauthorize(t *testing.T) {
	c, got := testClient(t, `{"responseCode":"2001","params":{"state":"APPROVED","transactionId":"1268664"}}`)
	resp, err := c.Preauthorize(&PreauthorizationRequestData{AccountNumber: "252611111111", Amount: 1})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Params.TransactionID != "1268664" {
		t.Errorf("params = %+v", resp.Params)
	}
	params := (*got)["serviceParams"].(map[string]any)
	if params["apiKey"] != "A1" || params["payerInfo"].(map[string]any)["accountNo"] != "252611111111" {
		t.Errorf("serviceParams = %v", params)
	}
}
