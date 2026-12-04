package model

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/stretchr/testify/assert"
)

func Test_UnmarshalExchangeFeeHistoryRes(t *testing.T) {
	b, err := os.ReadFile("exchange_fee_history_test_success.json")
	assert.NoError(t, err)

	var res ExchangeFeeHistoryRes
	assert.NoError(t, json.Unmarshal(b, &res))
	assert.True(t, res.Success())
	assert.NotEmpty(t, res.Data.Pagination.Cursor)
	assert.Equal(t, "20260615", res.Data.LastFinalizedDate)
	assert.Len(t, res.Data.List, 2)

	first := res.Data.List[0]
	assert.Equal(t, consts.SymbolBTCJPY, first.Symbol)
	assert.Equal(t, consts.FeeTypeLeverageFee, first.FeeType)
	assert.Equal(t, "20260615", first.DeliveryDate)
	assert.Equal(t, "-120", first.DeliveryAmount.String())
	assert.Equal(t, 2026, first.DeliveryDatetime.Year())

	second := res.Data.List[1]
	assert.Equal(t, consts.SymbolBTC, second.Symbol)
	assert.Equal(t, consts.FeeTypeSpotFeeRefund, second.FeeType)
	assert.Equal(t, "4", second.DeliveryAmount.String())
}
