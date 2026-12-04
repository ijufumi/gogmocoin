package model

import (
	"encoding/json"
	"testing"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/stretchr/testify/assert"
)

// TradesRes used to embed consts.Symbol without a field name, which promoted
// (*Symbol).UnmarshalJSON to the whole message and made it fail to decode.

func Test_UnmarshalTradesRes(t *testing.T) {
	body := `{"channel":"trades","price":"750760","side":"BUY","size":"0.1",
		"timestamp":"2018-03-30T12:34:56.789Z","symbol":"BTC"}`

	var res TradesRes
	assert.NoError(t, json.Unmarshal([]byte(body), &res))
	assert.Equal(t, consts.SymbolBTC, res.Symbol)
	assert.Equal(t, consts.SideBUY, res.Side)
	assert.Equal(t, "750760", res.Price.String())
}

func Test_MarshalSubscribeRequests(t *testing.T) {
	cases := map[string]any{
		"ticker":     NewTickerReq(consts.WebSocketCommandSubscribe, consts.WebSocketChannelTicker, consts.SymbolBTC),
		"orderbooks": NewOrderBooksReq(consts.WebSocketCommandSubscribe, consts.WebSocketChannelOrderBooks, consts.SymbolBTC),
		"trades":     NewTradesReq(consts.WebSocketCommandSubscribe, consts.WebSocketChannelTrades, consts.SymbolBTC, nil),
	}
	for name, req := range cases {
		t.Run(name, func(t *testing.T) {
			b, err := json.Marshal(req)
			assert.NoError(t, err)
			var got map[string]any
			assert.NoError(t, json.Unmarshal(b, &got))
			assert.Equal(t, "BTC", got["symbol"])
			assert.Equal(t, "subscribe", got["command"])
		})
	}
}
