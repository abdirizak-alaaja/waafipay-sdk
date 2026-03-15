package main

import "net/http"

type WaafiClient struct {
	cfg        WaafipayMerchantConfig
	baseURL    string
	httpClient *http.Client
}

type WaafipayMerchantConfig struct {
	APIURL      string `json:"api_url"`
	MerchantUID string `json:"merchant_uid"`
	APIUserID   string `json:"api_user_id"`
	APIKey      string `json:"api_key"`
}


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