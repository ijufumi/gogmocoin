package consts

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_CancelTypeValues(t *testing.T) {
	values := map[CancelType]string{
		CancelTypeUser:                "USER",
		CancelTypePositionLossCut:     "POSITION_LOSSCUT",
		CancelTypeInsufficientBalance: "INSUFFICIENT_BALANCE",
		CancelTypeInsufficientMargin:  "INSUFFICIENT_MARGIN",
		CancelTypeAccountLossCut:      "ACCOUNT_LOSSCUT",
		CancelTypeMarginCall:          "MARGIN_CALL",
		CancelTypeMarginCallLossCut:   "MARGIN_CALL_LOSSCUT",
		CancelTypeExpiredFAK:          "EXPIRED_FAK",
		CancelTypeExpiredFOK:          "EXPIRED_FOK",
		CancelTypeExpiredSOK:          "EXPIRED_SOK",
		CancelTypeExpiredSelfTrade:    "EXPIRED_SELFTRADE",
		CancelTypeClosedOrder:         "CLOSED_ORDER",
		CancelTypeSOKTaker:            "SOK_TAKER",
		CancelTypePriceLimit:          "PRICE_LIMIT",
	}
	for c, want := range values {
		var got CancelType
		assert.NoError(t, json.Unmarshal([]byte(`"`+want+`"`), &got))
		assert.Equal(t, c, got)
	}
}
