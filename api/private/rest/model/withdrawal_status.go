package model

import (
	"time"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/ijufumi/gogmocoin/v2/api/common/model"
	"github.com/shopspring/decimal"
)

// WithdrawalStatusRes is the response of the crypto asset withdrawal status endpoint.
type WithdrawalStatusRes struct {
	Data struct {
		OrderID int64 `json:"orderId"`
		// ClientOrderID is nil when the request has no client order ID.
		ClientOrderID *string       `json:"clientOrderId"`
		Symbol        consts.Symbol `json:"symbol"`
		// AddressID is nil when it cannot be retrieved.
		AddressID  *int64          `json:"addressId"`
		SendAmount decimal.Decimal `json:"sendAmount"`
		// Fee is the total withdrawal fee in the crypto asset.
		Fee decimal.Decimal `json:"fee"`
		// APIFee is the part of Fee charged for withdrawing via the API. It is nil when no
		// such fee was recorded.
		APIFee *decimal.Decimal        `json:"apiFee"`
		Status consts.WithdrawalStatus `json:"status"`
		// Cancelable reports whether CancelWithdrawal is accepted now.
		Cancelable bool `json:"cancelable"`
		// TxHash lists the transaction hashes. It is empty before sending and for withdrawals
		// to GMO Coin accounts.
		TxHash []string `json:"txHash"`
		// AcceptedAt is nil for requests that are not reviewed, such as those to GMO Coin
		// accounts.
		AcceptedAt *time.Time `json:"acceptedAt"`
		// UpdatedAt is nil when it cannot be retrieved.
		UpdatedAt *time.Time `json:"updatedAt"`
	} `json:"data"`
	model.ResponseCommon
}
