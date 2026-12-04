package model

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(name)
	assert.NoError(t, err)
	return b
}

func Test_UnmarshalWithdrawalAddressesRes(t *testing.T) {
	var res WithdrawalAddressesRes
	assert.NoError(t, json.Unmarshal(readFixture(t, "withdrawal_addresses_test_success.json"), &res))
	a := res.Data.List[0]
	assert.Equal(t, int64(858872), a.AddressID)
	assert.Equal(t, consts.SymbolETH, a.Symbol)
	assert.Equal(t, "0x0785Ee6A44543aDAC0607A656AEa2e2c96c266f7", a.Address)
	assert.Equal(t, 0, a.ChainType)
	assert.Equal(t, consts.VaspTypePrivate, a.VaspType)
	assert.Nil(t, a.VaspName)
	if assert.NotNil(t, a.ReceiverType) {
		assert.Equal(t, consts.ReceiverTypeSelf, *a.ReceiverType)
	}
	assert.True(t, a.Sendable)
	assert.Nil(t, a.SendableFrom)
}

func Test_UnmarshalWithdrawalPurposesRes(t *testing.T) {
	var res WithdrawalPurposesRes
	assert.NoError(t, json.Unmarshal(readFixture(t, "withdrawal_purposes_test_success.json"), &res))
	assert.Len(t, res.Data.List, 2)
	assert.Equal(t, 2, res.Data.List[0].PurposeCode)
	assert.Equal(t, "Storage of crypto assets", res.Data.List[0].NameEn)
	assert.False(t, res.Data.List[0].RequiresTradeDetails)
	assert.Equal(t, 13, res.Data.List[1].PurposeCode)
	assert.True(t, res.Data.List[1].RequiresTradeDetails)
}

func Test_UnmarshalWithdrawalNationsRes(t *testing.T) {
	var res WithdrawalNationsRes
	assert.NoError(t, json.Unmarshal(readFixture(t, "withdrawal_nations_test_success.json"), &res))
	assert.Equal(t, "JPN", res.Data.List[0].CountryCode)
	assert.True(t, res.Data.List[0].HasProvinces)
	assert.Equal(t, "CAN", res.Data.List[1].CountryCode)
	assert.False(t, res.Data.List[1].HasProvinces)
}

func Test_UnmarshalWithdrawalProvincesRes(t *testing.T) {
	var res WithdrawalProvincesRes
	assert.NoError(t, json.Unmarshal(readFixture(t, "withdrawal_provinces_test_success.json"), &res))
	assert.Equal(t, "010", res.Data.List[0].RegionCode)
	assert.Equal(t, "020", res.Data.List[1].RegionCode)
}

func Test_UnmarshalWithdrawalRes(t *testing.T) {
	var res WithdrawalRes
	assert.NoError(t, json.Unmarshal(readFixture(t, "withdrawal_test_success.json"), &res))
	d := res.Data
	assert.Equal(t, int64(26145170), d.OrderID)
	assert.Equal(t, "withdrawal001", d.ClientOrderID)
	assert.Equal(t, consts.SymbolETH, d.Symbol)
	assert.Equal(t, int64(858872), d.AddressID)
	assert.Equal(t, "0.1", d.SendAmount.String())
	assert.Equal(t, "0.0004", d.Fee.String())
	assert.Equal(t, "0.0004", d.APIFee.String())
	assert.Equal(t, "220", d.APIFeeJpy.String())
	assert.Equal(t, "550000", d.Rate.String())
	assert.Equal(t, consts.WithdrawalStatusUnderReview, d.Status)
	assert.Equal(t, 2026, d.AcceptedAt.Year())
}

func Test_UnmarshalWithdrawalStatusRes(t *testing.T) {
	var res WithdrawalStatusRes
	assert.NoError(t, json.Unmarshal(readFixture(t, "withdrawal_status_test_success.json"), &res))
	d := res.Data
	assert.Equal(t, int64(26145170), d.OrderID)
	if assert.NotNil(t, d.ClientOrderID) {
		assert.Equal(t, "withdrawal001", *d.ClientOrderID)
	}
	if assert.NotNil(t, d.AddressID) {
		assert.Equal(t, int64(858872), *d.AddressID)
	}
	if assert.NotNil(t, d.APIFee) {
		assert.Equal(t, "0.0004", d.APIFee.String())
	}
	assert.Equal(t, consts.WithdrawalStatusExecuted, d.Status)
	assert.False(t, d.Cancelable)
	assert.Len(t, d.TxHash, 1)
	assert.NotNil(t, d.AcceptedAt)
	assert.NotNil(t, d.UpdatedAt)
}

func Test_UnmarshalWithdrawalStatusRes_Nulls(t *testing.T) {
	body := `{"status":0,"data":{"orderId":1,"clientOrderId":null,"symbol":"BTC","addressId":null,
		"sendAmount":"0.1","fee":"0","apiFee":null,"status":"PROCESSING","cancelable":false,
		"txHash":[],"acceptedAt":null,"updatedAt":null},"responsetime":"2026-11-14T02:10:00.456Z"}`
	var res WithdrawalStatusRes
	assert.NoError(t, json.Unmarshal([]byte(body), &res))
	assert.Nil(t, res.Data.ClientOrderID)
	assert.Nil(t, res.Data.AddressID)
	assert.Nil(t, res.Data.APIFee)
	assert.Nil(t, res.Data.AcceptedAt)
	assert.Nil(t, res.Data.UpdatedAt)
	assert.Empty(t, res.Data.TxHash)
}

func Test_UnmarshalCancelWithdrawalRes(t *testing.T) {
	var res CancelWithdrawalRes
	assert.NoError(t, json.Unmarshal(readFixture(t, "cancel_withdrawal_test_success.json"), &res))
	assert.Equal(t, int64(26145188), res.Data.OrderID)
	assert.Equal(t, consts.WithdrawalStatusUnderReview, res.Data.Status)
	assert.True(t, res.Data.CancelRequested)
}

func Test_MarshalWithdrawalReq_Simple(t *testing.T) {
	purpose := 2
	req := WithdrawalReq{
		ClientOrderID: "withdrawal001",
		Symbol:        consts.SymbolETH,
		AddressID:     858872,
		SendAmount:    decimal.RequireFromString("0.1"),
		PurposeCode:   &purpose,
	}
	b, err := json.Marshal(req)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"clientOrderId":"withdrawal001","symbol":"ETH","addressId":858872,
		"sendAmount":"0.1","purposeCode":2}`, string(b))
}

func Test_MarshalWithdrawalReq_InternalOmitsPurpose(t *testing.T) {
	req := WithdrawalReq{
		ClientOrderID: "withdrawal003",
		Symbol:        consts.SymbolBTC,
		AddressID:     1,
		SendAmount:    decimal.RequireFromString("0.01"),
	}
	b, err := json.Marshal(req)
	assert.NoError(t, err)
	assert.NotContains(t, string(b), "purpose")
	assert.NotContains(t, string(b), "tradeDetails")
}

// The tradeDetails example of the API documentation must round-trip through WithdrawalReq,
// with the null regionCode/cityName omitted as the documentation allows.
func Test_MarshalWithdrawalReq_TradeDetails(t *testing.T) {
	var req WithdrawalReq
	assert.NoError(t, json.Unmarshal(readFixture(t, "withdrawal_req_test_trade_details.json"), &req))
	assert.Equal(t, 13, *req.PurposeCode)
	assert.Equal(t, "Vancouver", req.TradeDetails.ShipmentLocation.CityName)

	b, err := json.Marshal(req)
	assert.NoError(t, err)
	assert.JSONEq(t, `{
		"clientOrderId": "withdrawal002",
		"symbol": "BTC",
		"addressId": 850509,
		"sendAmount": "0.05",
		"purposeCode": 13,
		"tradeDetails": {
			"receiverLocation": {"countryCode": "JPN", "regionCode": "010"},
			"itemName": "食料品",
			"originLocation": {"countryCode": "CHN", "regionCode": "004"},
			"shipmentLocation": {"countryCode": "CAN", "cityName": "Vancouver"}
		}
	}`, string(b))
}
