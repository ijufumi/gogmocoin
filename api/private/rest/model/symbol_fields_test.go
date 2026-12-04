package model

import (
	"encoding/json"
	"testing"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/stretchr/testify/assert"
)

// Response items used to embed consts.Symbol without a field name, which
// promoted (*Symbol).UnmarshalJSON to the item and made every item decode
// fail with ErrUnsupportedSymbol. These tests decode a real-shaped payload of
// each affected endpoint.

func Test_UnmarshalAccountAssetsRes(t *testing.T) {
	body := `{"status":0,"data":[
		{"amount":"993982448","available":"993982448","conversionRate":"1","symbol":"JPY"},
		{"amount":"4.0002","available":"4.0002","conversionRate":"859614","symbol":"BTC"}
	],"responsetime":"2019-03-19T02:15:06.055Z"}`

	var res AccountAssetsRes
	assert.NoError(t, json.Unmarshal([]byte(body), &res))
	assert.Equal(t, consts.SymbolJPY, res.Data[0].Symbol)
	assert.Equal(t, consts.SymbolBTC, res.Data[1].Symbol)
	assert.Equal(t, "4.0002", res.Data[1].Amount.String())
}

func Test_UnmarshalAccountAssetsRes_Withdrawable(t *testing.T) {
	body := `{"status":0,"data":[
		{"amount":"993982448","available":"993982448","conversionRate":"1","symbol":"JPY"},
		{"amount":"4.0002","available":"4.0002","withdrawable":"3.5002","conversionRate":"859614","symbol":"BTC"},
		{"amount":"10","available":"10","withdrawable":"10","conversionRate":"300","symbol":"MNT"}
	],"responsetime":"2019-03-19T02:15:06.055Z"}`

	var res AccountAssetsRes
	assert.NoError(t, json.Unmarshal([]byte(body), &res))
	assert.Nil(t, res.Data[0].Withdrawable)
	if assert.NotNil(t, res.Data[1].Withdrawable) {
		assert.Equal(t, "3.5002", res.Data[1].Withdrawable.String())
	}
	assert.Equal(t, consts.SymbolMNT, res.Data[2].Symbol)
}

func Test_UnmarshalOrdersRes(t *testing.T) {
	body := `{"status":0,"data":{"list":[{
		"orderId":223456789,"rootOrderId":223456789,"symbol":"BTC_JPY","side":"BUY",
		"orderType":"NORMAL","executionType":"LIMIT","settleType":"OPEN","size":"0.02",
		"executedSize":"0.02","price":"1430001","losscutPrice":"0","status":"EXECUTED",
		"cancelType":"USER","timeInForce":"FAS","timestamp":"2020-10-14T20:18:59.343Z"
	}]},"responsetime":"2019-03-19T02:15:06.059Z"}`

	var res OrdersRes
	assert.NoError(t, json.Unmarshal([]byte(body), &res))
	o := res.Data.List[0]
	assert.Equal(t, consts.SymbolBTCJPY, o.Symbol)
	assert.Equal(t, consts.SideBUY, o.Side)
	assert.Equal(t, consts.OrderTypeNORMAL, o.OrderType)
	assert.Equal(t, consts.ExecutionTypeLIMIT, o.ExecutionType)
	assert.Equal(t, consts.SettleTypeOPEN, o.SettleType)
	assert.Equal(t, consts.CancelTypeUser, o.CancelType)
	assert.Equal(t, consts.TimeInForceFAS, o.TimeInForce)
	assert.Equal(t, int64(223456789), o.OrderID)
}

const executionsBody = `{"status":0,"data":{"list":[{
	"executionId":92123912,"orderId":223456789,"symbol":"BTC_JPY","side":"BUY",
	"settleType":"OPEN","size":"0.02","price":"1900000","lossGain":"0","fee":"223",
	"timestamp":"2019-03-19T02:15:06.059Z"
}]},"responsetime":"2019-03-19T02:15:06.059Z"}`

func Test_UnmarshalExecutionsRes(t *testing.T) {
	var res ExecutionsRes
	assert.NoError(t, json.Unmarshal([]byte(executionsBody), &res))
	e := res.Data.List[0]
	assert.Equal(t, consts.SymbolBTCJPY, e.Symbol)
	assert.Equal(t, consts.SideBUY, e.Side)
	assert.Equal(t, consts.SettleTypeOPEN, e.SettleType)
	assert.Equal(t, int64(92123912), e.ExecutionID)
}

func Test_UnmarshalLastExecutionsRes(t *testing.T) {
	var res LastExecutionsRes
	assert.NoError(t, json.Unmarshal([]byte(executionsBody), &res))
	e := res.Data.List[0]
	assert.Equal(t, consts.SymbolBTCJPY, e.Symbol)
	assert.Equal(t, consts.SideBUY, e.Side)
	assert.Equal(t, consts.SettleTypeOPEN, e.SettleType)
}

func Test_UnmarshalPositionSummaryRes(t *testing.T) {
	body := `{"status":0,"data":{"list":[{
		"averagePositionRate":"715656","positionLossGain":"250675","side":"BUY",
		"sumOrderQuantity":"2","sumPositionQuantity":"11.6999","symbol":"BTC_JPY"
	}]},"responsetime":"2019-03-19T02:15:06.102Z"}`

	var res PositionSummaryRes
	assert.NoError(t, json.Unmarshal([]byte(body), &res))
	p := res.Data.List[0]
	assert.Equal(t, consts.SymbolBTCJPY, p.Symbol)
	assert.Equal(t, consts.SideBUY, p.Side)
	assert.Equal(t, "11.6999", p.SumPositionQuantity.String())
}

func Test_UnmarshalOrdersRes_CollateralLiquidation(t *testing.T) {
	body := `{"status":0,"data":{"list":[{
		"orderId":223456789,"rootOrderId":223456789,"symbol":"BTC","side":"SELL",
		"orderType":"NORMAL","executionType":"LIMIT","settleType":"OPEN","size":"0.02",
		"executedSize":"0","price":"1430001","losscutPrice":"0","status":"CANCELED",
		"cancelType":"COLLATERAL_LIQUIDATION","timeInForce":"FAS","timestamp":"2020-10-14T20:18:59.343Z"
	}]},"responsetime":"2019-03-19T02:15:06.059Z"}`

	var res OrdersRes
	assert.NoError(t, json.Unmarshal([]byte(body), &res))
	assert.Equal(t, consts.CancelTypeCollateralLiquidation, res.Data.List[0].CancelType)
}
