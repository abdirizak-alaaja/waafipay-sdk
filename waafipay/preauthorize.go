package waafipay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/abdirizak-alaaja/waafipay-sdk/types"
	"github.com/google/uuid"
)

// PreauthorizationRequestData holds the data required to preauthorize a payment
type PreauthorizationRequestData struct {
	AccountNumber string  `json:"accountNo"`
	Amount        float64 `json:"amount"`
	Description   string  `json:"description"`
}

// Preauthorize sends a preauthorization request to Waafi
func (c *WaafiClient) Preauthorize(requestData *PreauthorizationRequestData) (types.WaafiPreauthResponse, error) {
	var response types.WaafiPreauthResponse

	// Generate IDs and timestamp
	requestID := uuid.New().String()
	referenceID := uuid.New().String()
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")

	amountStr := fmt.Sprintf("%.2f", requestData.Amount)

	// Build request body
	reqBody := &types.WaafiPreauthRequest{
		SchemaVersion: "1.0",
		RequestID:     requestID,
		Timestamp:     timestamp,
		ChannelName:   "WEB",
		ServiceName:   "API_PREAUTHORIZE",
		ServiceParams: types.WaafiPreauthParams{
			MerchantUID:   c.cfg.MerchantUID,
			APIUserID:     c.cfg.APIUserID,
			APIKey:        c.cfg.APIKey,
			PaymentMethod: "MWALLET_ACCOUNT",
			PayerInfo: types.WaafiPayerInfo{
				AccountNo: requestData.AccountNumber,
			},
			TransactionInfo: types.WaafiTransactionInfo{
				ReferenceID: referenceID,
				Amount:      amountStr,
				Currency:    "USD",
				Description: requestData.Description,
			},
		},
	}

	reqJSON, _ := json.Marshal(reqBody)

	httpReq, err := http.NewRequest(http.MethodPost, c.baseURL, bytes.NewReader(reqJSON))
	if err != nil {
		return response, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return response, err
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		return response, fmt.Errorf("waafi returned status %d", httpResp.StatusCode)
	}

	if err := json.NewDecoder(httpResp.Body).Decode(&response); err != nil {
		return response, fmt.Errorf("failed to parse waafi response: %w", err)
	}

	return response, nil
}
