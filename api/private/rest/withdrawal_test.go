package rest

import (
	"context"
	"strings"
	"testing"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/ijufumi/gogmocoin/v2/api/private/rest/model"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func validWithdrawalReq() model.WithdrawalReq {
	purpose := 13
	return model.WithdrawalReq{
		ClientOrderID: "withdrawal002",
		Symbol:        consts.SymbolBTC,
		AddressID:     850509,
		SendAmount:    decimal.RequireFromString("0.05"),
		PurposeCode:   &purpose,
		TradeDetails: &model.WithdrawalTradeDetails{
			ReceiverLocation: model.WithdrawalLocation{CountryCode: "JPN", RegionCode: "010"},
			ItemName:         "食料品",
			OriginLocation:   model.WithdrawalLocation{CountryCode: "CHN", RegionCode: "004"},
			ShipmentLocation: model.WithdrawalLocation{CountryCode: "CAN", CityName: "Vancouver"},
		},
	}
}

func Test_validateWithdrawalReq(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(r *model.WithdrawalReq)
		wantErr string
	}{
		{name: "valid", modify: func(r *model.WithdrawalReq) {}},
		{name: "valid without trade details", modify: func(r *model.WithdrawalReq) { r.TradeDetails = nil }},
		{name: "valid internal without purpose", modify: func(r *model.WithdrawalReq) {
			r.PurposeCode = nil
			r.TradeDetails = nil
		}},
		{name: "missing clientOrderId", modify: func(r *model.WithdrawalReq) { r.ClientOrderID = "" }, wantErr: "clientOrderId"},
		{name: "uuid with hyphens", modify: func(r *model.WithdrawalReq) {
			r.ClientOrderID = "0f8fad5b-d9cb-469f-a165-70867728950e"
		}, wantErr: "clientOrderId"},
		{name: "missing symbol", modify: func(r *model.WithdrawalReq) { r.Symbol = consts.SymbolNONE }, wantErr: "symbol"},
		{name: "missing addressId", modify: func(r *model.WithdrawalReq) { r.AddressID = 0 }, wantErr: "addressId"},
		{name: "zero sendAmount", modify: func(r *model.WithdrawalReq) { r.SendAmount = decimal.Zero }, wantErr: "sendAmount"},
		{name: "negative sendAmount", modify: func(r *model.WithdrawalReq) {
			r.SendAmount = decimal.RequireFromString("-1")
		}, wantErr: "sendAmount"},
		{name: "purposeText too long", modify: func(r *model.WithdrawalReq) {
			r.PurposeText = strings.Repeat("あ", 401)
		}, wantErr: "purposeText"},
		{name: "purposeText of 400 characters", modify: func(r *model.WithdrawalReq) {
			r.PurposeText = strings.Repeat("あ", 400)
		}},
		{name: "missing itemName", modify: func(r *model.WithdrawalReq) { r.TradeDetails.ItemName = "" }, wantErr: "itemName"},
		{name: "itemName too long", modify: func(r *model.WithdrawalReq) {
			r.TradeDetails.ItemName = strings.Repeat("a", 257)
		}, wantErr: "itemName"},
		{name: "both regionCode and cityName", modify: func(r *model.WithdrawalReq) {
			r.TradeDetails.ReceiverLocation.CityName = "Sapporo"
		}, wantErr: "receiverLocation"},
		{name: "neither regionCode nor cityName", modify: func(r *model.WithdrawalReq) {
			r.TradeDetails.ShipmentLocation.CityName = ""
		}, wantErr: "shipmentLocation"},
		{name: "alpha-2 countryCode", modify: func(r *model.WithdrawalReq) {
			r.TradeDetails.OriginLocation.CountryCode = "CN"
		}, wantErr: "originLocation"},
		{name: "lowercase countryCode", modify: func(r *model.WithdrawalReq) {
			r.TradeDetails.OriginLocation.CountryCode = "chn"
		}, wantErr: "countryCode"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validWithdrawalReq()
			tt.modify(&req)
			err := validateWithdrawalReq(req)
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, tt.wantErr)
			}
		})
	}
}

// These tests only cover input validation, which fails before any request is sent.
func Test_WithdrawalMethodsValidation(t *testing.T) {
	ctx := context.Background()
	c := NewWithKeys("key", "secret")

	req := validWithdrawalReq()
	req.SendAmount = decimal.Zero
	_, err := c.WithdrawalWithContext(ctx, req)
	assert.ErrorContains(t, err, "sendAmount")

	_, err = c.WithdrawalAddressesWithContext(ctx, consts.SymbolNONE)
	assert.ErrorContains(t, err, "symbol")

	_, err = c.WithdrawalProvincesWithContext(ctx, "JP")
	assert.ErrorContains(t, err, "countryCode")

	_, err = c.WithdrawalStatusByOrderIDWithContext(ctx, 0)
	assert.ErrorContains(t, err, "orderId")

	_, err = c.WithdrawalStatusByClientOrderIDWithContext(ctx, "")
	assert.ErrorContains(t, err, "clientOrderId")

	_, err = c.CancelWithdrawalWithContext(ctx, 0)
	assert.ErrorContains(t, err, "orderId")
}
