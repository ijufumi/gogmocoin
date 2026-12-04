package model

import (
	"encoding/json"
	"testing"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/stretchr/testify/assert"
)

func Test_UnmarshalExecutionEventsRes_ClientOrderID(t *testing.T) {
	body := `{"channel":"executionEvents","orderId":123456789,"clientOrderId":"abc123",
		"executionId":72123911,"symbol":"BTC","side":"BUY","msgType":"ER"}`
	var res ExecutionEventsRes
	assert.NoError(t, json.Unmarshal([]byte(body), &res))
	assert.Equal(t, "abc123", res.ClientOrderID)
	assert.Equal(t, consts.SymbolBTC, res.Symbol)
}

func Test_UnmarshalOrderEventsRes_ClientOrderID(t *testing.T) {
	body := `{"channel":"orderEvents","orderId":123456789,"clientOrderId":"abc123",
		"symbol":"BTC","side":"BUY","orderStatus":"CANCELED","cancelType":"COLLATERAL_LIQUIDATION"}`
	var res OrderEventsRes
	assert.NoError(t, json.Unmarshal([]byte(body), &res))
	assert.Equal(t, "abc123", res.ClientOrderID)
	assert.Equal(t, consts.CancelTypeCollateralLiquidation, res.CancelType)
}
