package types

import "encoding/json"

// WaafiHPPRequest is the envelope shared by all Hosted Payment Page requests.
// ServiceParams is one of the WaafiHPP*Params types.
type WaafiHPPRequest struct {
	SchemaVersion string `json:"schemaVersion"`
	RequestID     string `json:"requestId"`
	Timestamp     string `json:"timestamp"`
	ChannelName   string `json:"channelName"`
	ServiceName   string `json:"serviceName"`
	ServiceParams any    `json:"serviceParams"`
}

// WaafiHPPCredentials authenticates every HPP request.
type WaafiHPPCredentials struct {
	MerchantUID string `json:"merchantUid"`
	StoreID     int64  `json:"storeId"`
	HPPKey      string `json:"hppKey"`
}

// WaafiHPPPurchaseParams holds the service parameters of HPP_PURCHASE.
type WaafiHPPPurchaseParams struct {
	WaafiHPPCredentials
	PaymentMethod      string                  `json:"paymentMethod"`
	SuccessCallbackURL string                  `json:"hppSuccessCallbackUrl"`
	FailureCallbackURL string                  `json:"hppFailureCallbackUrl"`
	RespDataFormat     int                     `json:"hppRespDataFormat"`
	PayerInfo          WaafiHPPPayerInfo       `json:"payerInfo"`
	TransactionInfo    WaafiHPPTransactionInfo `json:"transactionInfo"`
}

// WaafiHPPPayerInfo identifies the payer of an HPP purchase.
type WaafiHPPPayerInfo struct {
	SubscriptionID string `json:"subscriptionId,omitempty"`
}

// WaafiHPPTransactionInfo describes the transaction of an HPP purchase.
// Amount is sent as a JSON number.
type WaafiHPPTransactionInfo struct {
	ReferenceID string      `json:"referenceId"`
	Amount      json.Number `json:"amount"`
	Currency    string      `json:"currency"`
	Description string      `json:"description,omitempty"`
}

// WaafiHPPRefundParams holds the service parameters of HPP_REFUNDPURCHASE.
type WaafiHPPRefundParams struct {
	WaafiHPPCredentials
	Amount        string `json:"amount"`
	TransactionID string `json:"transactionId,omitempty"`
	ReferenceID   string `json:"referenceId,omitempty"`
	Description   string `json:"description,omitempty"`
}

// WaafiHPPTranInfoParams holds the service parameters of HPP_GETTRANINFO.
type WaafiHPPTranInfoParams struct {
	WaafiHPPCredentials
	TransactionID string `json:"transactionId,omitempty"`
	ReferenceID   string `json:"referenceId,omitempty"`
}

// WaafiResponseHeader holds the fields common to every HPP response.
type WaafiResponseHeader struct {
	SchemaVersion string `json:"schemaVersion"`
	Timestamp     string `json:"timestamp"`
	ResponseID    string `json:"responseId"`
	ResponseCode  string `json:"responseCode"`
	ErrorCode     string `json:"errorCode"`
	ResponseMsg   string `json:"responseMsg"`
}

// WaafiHPPPurchaseResponse is the response to HPP_PURCHASE.
type WaafiHPPPurchaseResponse struct {
	WaafiResponseHeader
	Params struct {
		HPPURL            string `json:"hppUrl"`
		DirectPaymentLink string `json:"directPaymentLink"`
		OrderID           string `json:"orderId"`
		ReferenceID       string `json:"referenceId"`
	} `json:"params"`
}

// WaafiHPPRefundResponse is the response to HPP_REFUNDPURCHASE.
type WaafiHPPRefundResponse struct {
	WaafiResponseHeader
	Params struct {
		Description   string `json:"description"`
		State         string `json:"state"`
		TransactionID string `json:"transactionId"`
		ReferenceID   string `json:"referenceId"`
	} `json:"params"`
}

// WaafiHPPTranInfoResponse is the response to HPP_GETTRANINFO.
// The amounts accept both JSON numbers and numeric strings.
type WaafiHPPTranInfoResponse struct {
	WaafiResponseHeader
	Params struct {
		TranStatusID   string      `json:"tranStatusId"`
		TranStatusDesc string      `json:"tranStatusDesc"`
		Status         string      `json:"status"`
		Amount         json.Number `json:"amount"`
		TranAmount     json.Number `json:"tranAmount"`
		Currency       string      `json:"currency"`
		PayerID        string      `json:"payerId"`
		PaymentMethod  string      `json:"paymentMethod"`
		Description    string      `json:"description"`
		TranDate       string      `json:"tranDate"`
		InvoiceID      string      `json:"invoiceId"`
		ReferenceID    string      `json:"referenceId"`
		TransactionID  string      `json:"transactionId"`
	} `json:"params"`
}
