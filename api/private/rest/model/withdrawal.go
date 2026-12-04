package model

import (
	"time"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/ijufumi/gogmocoin/v2/api/common/model"
	"github.com/shopspring/decimal"
)

// WithdrawalReq is the request of the crypto asset withdrawal endpoint.
type WithdrawalReq struct {
	// ClientOrderID identifies the request: up to 36 alphanumeric characters, unique within
	// the account. Required. Reusing a value returns ERR-915 instead of sending twice, so
	// keep the same value when retrying the same withdrawal.
	ClientOrderID string `json:"clientOrderId"`
	// Symbol must be the symbol of the address. Required.
	Symbol consts.Symbol `json:"symbol"`
	// AddressID is an addressId returned by WithdrawalAddresses. Required.
	AddressID int64 `json:"addressId"`
	// SendAmount is the amount to send. The fee is charged separately from the balance.
	// Required.
	SendAmount decimal.Decimal `json:"sendAmount"`
	// PurposeCode is a purposeCode returned by WithdrawalPurposes. Required unless the
	// address is a GMO Coin account (VaspType INTERNAL), for which it must be nil.
	PurposeCode *int `json:"purposeCode,omitempty"`
	// PurposeText is a free description of the purpose (up to 400 characters). Required
	// only for purposes whose RequiresText is true.
	PurposeText string `json:"purposeText,omitempty"`
	// TradeDetails is required only for purposes whose RequiresTradeDetails is true.
	TradeDetails *WithdrawalTradeDetails `json:"tradeDetails,omitempty"`
}

// WithdrawalTradeDetails is the trade information of a trade-related withdrawal purpose.
type WithdrawalTradeDetails struct {
	// ReceiverLocation is the location of the receiver of the goods.
	ReceiverLocation WithdrawalLocation `json:"receiverLocation"`
	// ItemName is the name of the imported goods (up to 256 characters).
	ItemName string `json:"itemName"`
	// OriginLocation is the place of origin of the goods.
	OriginLocation WithdrawalLocation `json:"originLocation"`
	// ShipmentLocation is the place the goods are shipped from.
	ShipmentLocation WithdrawalLocation `json:"shipmentLocation"`
}

// WithdrawalLocation is a location in WithdrawalTradeDetails. Set exactly one of RegionCode
// (for countries whose HasProvinces is true) and CityName (for the others).
type WithdrawalLocation struct {
	// CountryCode is an ISO 3166-1 alpha-3 code returned by WithdrawalNations.
	CountryCode string `json:"countryCode"`
	// RegionCode is a regionCode returned by WithdrawalProvinces for CountryCode.
	RegionCode string `json:"regionCode,omitempty"`
	// CityName is the city name (up to 256 characters).
	CityName string `json:"cityName,omitempty"`
}

// WithdrawalRes is the response of the crypto asset withdrawal endpoint.
type WithdrawalRes struct {
	Data struct {
		// OrderID identifies the request in WithdrawalStatus and CancelWithdrawal.
		OrderID       int64           `json:"orderId"`
		ClientOrderID string          `json:"clientOrderId"`
		Symbol        consts.Symbol   `json:"symbol"`
		AddressID     int64           `json:"addressId"`
		SendAmount    decimal.Decimal `json:"sendAmount"`
		// Fee is the total withdrawal fee in the crypto asset.
		Fee decimal.Decimal `json:"fee"`
		// APIFee is the part of Fee charged for withdrawing via the API.
		APIFee decimal.Decimal `json:"apiFee"`
		// APIFeeJpy is the API withdrawal fee in JPY.
		APIFeeJpy decimal.Decimal `json:"apiFeeJpy"`
		// Rate is the JPY rate (GMO Coin's BID) used to convert the fee.
		Rate       decimal.Decimal         `json:"rate"`
		Status     consts.WithdrawalStatus `json:"status"`
		AcceptedAt time.Time               `json:"acceptedAt"`
	} `json:"data"`
	model.ResponseCommon
}
