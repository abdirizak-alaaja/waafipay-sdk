package types

import "net/http"


// WaafiClient is a client for interacting with the Waafipay API.
type WaafiClient struct {
	cfg        WaafipayMerchantConfig
	baseURL    string
	httpClient *http.Client
}

// WaafipayMerchantConfig holds the configuration for a Waafipay merchant.
type WaafipayMerchantConfig struct {
	APIURL      string `json:"api_url"`
	MerchantUID string `json:"merchant_uid"`
	APIUserID   string `json:"api_user_id"`
	APIKey      string `json:"api_key"`
}

// WaafiPreauthRequest represents the request payload for a preauthorization transaction.
type WaafiPreauthRequest struct {
	SchemaVersion string `json:"schemaVersion"`
	RequestID     string `json:"requestId"`
	Timestamp     string `json:"timestamp"`
	ChannelName   string `json:"channelName"`
	ServiceName   string `json:"serviceName"`
	ServiceParams struct {
		MerchantUID   string `json:"merchantUid"`
		APIUserID     string `json:"apiUserId"`
		APIKey        string `json:"apiKey"`
		PaymentMethod string `json:"paymentMethod"`

		PayerInfo struct {
			AccountNo string `json:"accountNo"`
		} `json:"payerInfo"`

		TransactionInfo struct {
			ReferenceID string `json:"referenceId"`
			Amount      string `json:"amount"`
			Currency    string `json:"currency"`
			Description string `json:"description"`
		} `json:"transactionInfo"`
	} `json:"serviceParams"`
}

// WaafiPreauthResponse represents the response payload for a preauthorization transaction.
type WaafiPreauthResponse struct {
	SchemaVersion string `json:"schemaVersion"`
	Timestamp     string `json:"timestamp"`
	ResponseID    string `json:"responseId"`
	ResponseCode  string `json:"responseCode"`
	ErrorCode     string `json:"errorCode"`
	ResponseMsg   string `json:"responseMsg"`

	Params struct {
		State         string `json:"state"`
		ReferenceID   string `json:"referenceId"`
		TransactionID string `json:"transactionId"`
		TxAmount      string `json:"txAmount"`
	} `json:"params"`
}

// WaafiCommitRequest represents the request payload for a commit transaction.
type WaafiCommitRequest struct {
	SchemaVersion string `json:"schemaVersion"`
	RequestID     string `json:"requestId"`
	Timestamp     string `json:"timestamp"`
	ChannelName   string `json:"channelName"`
	ServiceName   string `json:"serviceName"`

	ServiceParams struct {
		MerchantUID   string `json:"merchantUid"`
		APIUserID     string `json:"apiUserId"`
		APIKey        string `json:"apiKey"`
		TransactionID string `json:"transactionId"`
		Description   string `json:"description"`
	} `json:"serviceParams"`
}

// WaafiCommitResponse represents the response payload for a commit transaction.
type WaafiCommitResponse struct {
	SchemaVersion string `json:"schemaVersion"`
	Timestamp     string `json:"timestamp"`
	ResponseID    string `json:"responseId"`
	ResponseCode  string `json:"responseCode"`
	ErrorCode     string `json:"errorCode"`
	ResponseMsg   string `json:"responseMsg"`

	Params struct {
		Description   string `json:"description"`
		State         string `json:"state"`
		TransactionID string `json:"transactionId"`
		ReferenceID   string `json:"referenceId"`
	} `json:"params"`
}
// WaafiCancelRequest represents the request payload for a cancel transaction.
type WaafiCancelRequest struct {
	SchemaVersion string `json:"schemaVersion"`
	RequestID     string `json:"requestId"`
	Timestamp     string `json:"timestamp"`
	ChannelName   string `json:"channelName"`
	ServiceName   string `json:"serviceName"`

	ServiceParams struct {
		MerchantUID   string `json:"merchantUid"`
		APIUserID     string `json:"apiUserId"`
		APIKey        string `json:"apiKey"`
		TransactionID string `json:"transactionId"`
		Description   string `json:"description"`
	} `json:"serviceParams"`
}


// WaafiCancelResponse represents the response payload for a cancel transaction.
type WaafiCancelResponse struct {
	SchemaVersion string `json:"schemaVersion"`
	Timestamp     string `json:"timestamp"`
	ResponseID    string `json:"responseId"`
	ResponseCode  string `json:"responseCode"`
	ErrorCode     string `json:"errorCode"`
	ResponseMsg   string `json:"responseMsg"`

	Params struct {
		Description   string `json:"description"`
		State         string `json:"state"`
		TransactionID string `json:"transactionId"`
		ReferenceID   string `json:"referenceId"`
	} `json:"params"`
}

// WaafiRefundRequest represents the request payload for a refund transaction.
type WaafiRefundRequest struct {
	SchemaVersion string `json:"schemaVersion"`
	RequestID     string `json:"requestId"`
	Timestamp     string `json:"timestamp"`
	ChannelName   string `json:"channelName"`
	ServiceName   string `json:"serviceName"`

	ServiceParams struct {
		MerchantUID   string `json:"merchantUid"`
		APIUserID     string `json:"apiUserId"`
		APIKey        string `json:"apiKey"`
		TransactionID string `json:"transactionId"`
		Amount        string `json:"amount"`
		Description   string `json:"description"`
	} `json:"serviceParams"`
}

// WaafiRefundResponse represents the response payload for a refund transaction.
type WaafiRefundResponse struct {
	SchemaVersion string `json:"schemaVersion"`
	Timestamp     string `json:"timestamp"`
	ResponseID    string `json:"responseId"`
	ResponseCode  string `json:"responseCode"`
	ErrorCode     string `json:"errorCode"`
	ResponseMsg   string `json:"responseMsg"`

	Params struct {
		Description   string `json:"description"`
		State         string `json:"state"`
		TransactionID string `json:"transactionId"`
	} `json:"params"`
}