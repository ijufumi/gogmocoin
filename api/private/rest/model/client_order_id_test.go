package model

import (
	"encoding/json"
	"testing"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func Test_MarshalOrderReq_ClientOrderID(t *testing.T) {
	req := OrderReq{
		Symbol:        consts.SymbolBTC,
		Side:          consts.SideBUY,
		ExecutionType: consts.ExecutionTypeMARKET,
		Size:          decimal.RequireFromString("0.01"),
	}
	b, err := json.Marshal(req)
	assert.NoError(t, err)
	assert.NotContains(t, string(b), "clientOrderId")

	req.ClientOrderID = "abc123"
	b, err = json.Marshal(req)
	assert.NoError(t, err)
	assert.Contains(t, string(b), `"clientOrderId":"abc123"`)
}

func Test_MarshalCloseOrderReqs_ClientOrderID(t *testing.T) {
	b, err := json.Marshal(CloseOrderReq{Symbol: consts.SymbolBTCJPY, ClientOrderID: "close1"})
	assert.NoError(t, err)
	assert.Contains(t, string(b), `"clientOrderId":"close1"`)

	b, err = json.Marshal(CloseBulkOrderReq{Symbol: consts.SymbolBTCJPY, ClientOrderID: "bulk1"})
	assert.NoError(t, err)
	assert.Contains(t, string(b), `"clientOrderId":"bulk1"`)
}

func Test_UnmarshalResponses_ClientOrderID(t *testing.T) {
	orders := `{"status":0,"data":{"list":[{"orderId":223456789,"clientOrderId":"abc123",
		"rootOrderId":223456789,"symbol":"BTC_JPY","side":"BUY","status":"EXECUTED"}]},
		"responsetime":"2019-03-19T02:15:06.059Z"}`
	var ordersRes OrdersRes
	assert.NoError(t, json.Unmarshal([]byte(orders), &ordersRes))
	assert.Equal(t, "abc123", ordersRes.Data.List[0].ClientOrderID)

	var activeOrdersRes ActiveOrdersRes
	assert.NoError(t, json.Unmarshal([]byte(orders), &activeOrdersRes))
	assert.Equal(t, "abc123", activeOrdersRes.Data.List[0].ClientOrderID)

	executions := `{"status":0,"data":{"list":[
		{"executionId":92123912,"orderId":223456789,"clientOrderId":"abc123","symbol":"BTC_JPY"},
		{"executionId":72123911,"orderId":123456789,"symbol":"BTC"}
	]},"responsetime":"2019-03-19T02:15:06.081Z"}`
	var executionsRes ExecutionsRes
	assert.NoError(t, json.Unmarshal([]byte(executions), &executionsRes))
	assert.Equal(t, "abc123", executionsRes.Data.List[0].ClientOrderID)
	assert.Empty(t, executionsRes.Data.List[1].ClientOrderID)

	var lastExecutionsRes LastExecutionsRes
	assert.NoError(t, json.Unmarshal([]byte(executions), &lastExecutionsRes))
	assert.Equal(t, "abc123", lastExecutionsRes.Data.List[0].ClientOrderID)
}
