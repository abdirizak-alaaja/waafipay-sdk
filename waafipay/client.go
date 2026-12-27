// Package waafipay is a client for the WaafiPay payment API.
package waafipay

import (
	"net/http"
	"time"

	"github.com/abdirizak-alaaja/waafipay-sdk/types"
)

// WaafiClient is a client for interacting with the WaafiPay API.
type WaafiClient struct {
	cfg        types.WaafipayMerchantConfig
	baseURL    string
	httpClient *http.Client
}

// NewClient returns a client for the given merchant. cfg.APIURL must be the
// full endpoint, including the /asm path.
func NewClient(cfg types.WaafipayMerchantConfig) *WaafiClient {
	return &WaafiClient{
		cfg:        cfg,
		baseURL:    cfg.APIURL,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}
