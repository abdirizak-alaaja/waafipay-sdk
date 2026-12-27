# waafipay-sdk

A Go client for the [WaafiPay](https://waafipay.com) payment API.

| Feature | Methods |
| --- | --- |
| Hosted Payment Page (HPP) | `HPPPurchase`, `HPPRefund`, `HPPGetTransaction` |
| Webhook management | `RegisterWebhook`, `UpdateWebhook`, `DeleteWebhook`, `ListWebhooks` |
| Receiving webhooks | `WebhookHandler`, `ParseWebhook` |
| Preauthorization | `Preauthorize`, `CommitPreauthorization`, `CancelPreauthorization`, `RefundPreauthorization` |

## Install

Requires Go 1.25.5 or later.

```sh
go get github.com/abdirizak-alaaja/waafipay-sdk
```

## Create a client

```go
import (
	"github.com/abdirizak-alaaja/waafipay-sdk/types"
	"github.com/abdirizak-alaaja/waafipay-sdk/waafipay"
)

client := waafipay.NewClient(types.WaafipayMerchantConfig{
	APIURL:      os.Getenv("WAAFIPAY_API_URL"), // full endpoint, including /asm
	MerchantUID: os.Getenv("WAAFIPAY_MERCHANT_UID"),

	// For HPP and webhooks
	StoreID: storeID, // int64
	HPPKey:  os.Getenv("WAAFIPAY_HPP_KEY"),

	// For preauthorizations
	APIUserID: os.Getenv("WAAFIPAY_API_USER_ID"),
	APIKey:    os.Getenv("WAAFIPAY_API_KEY"),
})
```

WaafiPay provides the endpoint and credentials. The environment variable names
are only examples; the SDK does not read them itself. Keep keys out of source
control.

## Hosted Payment Page

### Start a purchase

```go
resp, err := client.HPPPurchase(ctx, waafipay.HPPPurchaseRequest{
	ReferenceID:        "order-1001",
	Amount:             10.50,
	Currency:           "USD",
	Description:        "Order 1001",
	SubscriptionID:     "252611111111", // country code, no "+"
	SuccessCallbackURL: "https://example.com/payment/success",
	FailureCallbackURL: "https://example.com/payment/failure",
})
if err != nil {
	return err
}
// Redirect the customer to resp.Params.HPPURL.
// Save resp.Params.ReferenceID for refunds and lookups.
```

A nil error means the page was created, **not** that the customer paid. Confirm
the payment with a webhook or `HPPGetTransaction`. WaafiPay may return the
reference ID in a different form from the one you sent, so save the returned one.

### Look up a transaction

```go
tx, err := client.HPPGetTransaction(ctx, waafipay.HPPTransactionQuery{
	ReferenceID: savedReferenceID, // or TransactionID
})
if err != nil {
	return err
}
fmt.Println(tx.Params.Status, tx.Params.Amount, tx.Params.Currency)
```

### Refund

```go
refund, err := client.HPPRefund(ctx, waafipay.HPPRefundRequest{
	TransactionID: transactionID, // or ReferenceID
	Amount:        5.00,          // may be less than the original amount
	Description:   "Returned item",
})
if err != nil {
	return err
}
fmt.Println(refund.Params.TransactionID)
```

After a timeout or connection error the refund may still have gone through.
Check before retrying.

## Webhooks

### Receive events

```go
http.Handle("/webhooks/waafipay", waafipay.WebhookHandler(secret,
	func(ctx context.Context, event *types.WebhookEvent) error {
		// Skip event.ID if you have already processed it.
		switch event.Event {
		case waafipay.EventAuthorization:
			if event.Payment.Approved() {
				return markPaid(ctx, event.Payment.ReferenceID)
			}
		case waafipay.EventRefund:
			// ...
		}
		return nil // also for events you do not know
	}))
```

The handler checks the signature and rejects events signed more than 5 minutes
from the current time. Returning an error replies with 500, so WaafiPay retries
later. Retries carry the same `event.ID`.

If `http.Handler` does not fit your framework, pass the headers and the **raw**
request body to `ParseWebhook`. It returns test pings (`EventTest`) unverified;
answer those with 200 and do nothing else.

### Register a URL

WaafiPay pings the URL during registration, so start your server first. With an
empty secret, `WebhookHandler` accepts only these pings.

```go
hook, err := client.RegisterWebhook(ctx, waafipay.WebhookRegisterRequest{
	URL:       "https://example.com/webhooks/waafipay",
	EventType: waafipay.EventAuthorization, // or EventRefund, or empty for the default webhook
})
if err != nil {
	return err
}
// Store hook.Params.Secret safely: WaafiPay does not show it again.
```

Then restart the handler with that secret. Changing the URL with
`UpdateWebhook` issues a new secret and invalidates the old one immediately.

## Preauthorization

A preauthorization holds funds on the customer's account. Commit it to capture
the funds, or cancel it to release them.

> **Note:** commit and cancel only work at the preauthorization stage, while the
> funds are still held. Once a preauthorization is committed or cancelled,
> neither can be used on it again. They do not apply to HPP purchases.
>
> Refund only works **after** a commit. To release funds that have not been
> committed, use cancel instead.

### Hold funds

```go
auth, err := client.Preauthorize(&waafipay.PreauthorizationRequestData{
	AccountNumber: "252611111111",
	Amount:        10.50,
	Description:   "Order 1001",
})
if err != nil {
	return err
}
if auth.ResponseCode != "2001" {
	return fmt.Errorf("preauthorization failed: %s", auth.ResponseMsg)
}
fmt.Println(auth.Params.State, auth.Params.TransactionID)
```

Unlike the other methods, `Preauthorize` does not return an error when WaafiPay
declines the request, so always check `ResponseCode`. The currency is always USD.
Save `auth.Params.TransactionID` for the next step.

### Commit

```go
commit, err := client.CommitPreauthorization(ctx, waafipay.PreauthorizationActionRequest{
	TransactionID: transactionID, // from Preauthorize
	Description:   "Order 1001 committed",
})
if err != nil {
	return err
}
fmt.Println(commit.Params.State, commit.Params.TransactionID)
```

After a timeout or connection error the commit may still have gone through.
Check before retrying.

### Cancel

```go
cancel, err := client.CancelPreauthorization(ctx, waafipay.PreauthorizationActionRequest{
	TransactionID: transactionID,
	Description:   "Order 1001 cancelled",
})
if err != nil {
	return err
}
fmt.Println(cancel.Params.State)
```

### Refund a committed preauthorization

A refund is only possible after `CommitPreauthorization` has succeeded.

> **Unconfirmed:** this uses the `API_REFUND` service, which WaafiPay's public
> documentation does not describe. Confirm it with WaafiPay or in their sandbox
> before using it in production.

```go
refund, err := client.RefundPreauthorization(ctx, waafipay.PreauthorizationRefundRequest{
	TransactionID: transactionID,
	Amount:        10.50,
	Description:   "Order 1001 refunded",
})
if err != nil {
	return err
}
fmt.Println(refund.Params.State, refund.Params.TransactionID)
```

After a timeout or connection error the refund may still have gone through.
Check before retrying.

## Errors

When WaafiPay answers a call without approving it, every method except
`Preauthorize` returns a `*waafipay.APIError`:

```go
var apiErr *waafipay.APIError
if errors.As(err, &apiErr) {
	log.Println(apiErr.ResponseCode, apiErr.ErrorCode, apiErr.ResponseMsg)
}
```

`ParseWebhook` returns errors matching `ErrWebhookSignature` or
`ErrWebhookTimestamp` (use `errors.Is`) when verification fails.

## Development

```sh
go test ./...
```

The tests use a local server and need no WaafiPay credentials.

## License

[MIT](LICENSE)
