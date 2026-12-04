package consts

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_SymbolUnmarshalJSON(t *testing.T) {
	tests := []struct {
		json string
		want Symbol
	}{
		{json: `"BTC"`, want: SymbolBTC},
		{json: `"MNT"`, want: SymbolMNT},
		{json: `"MNT_JPY"`, want: SymbolMNTJPY},
		{json: `"BNB"`, want: SymbolBNB},
		{json: `"BNB_JPY"`, want: SymbolBNBJPY},
	}
	for _, tt := range tests {
		t.Run(tt.json, func(t *testing.T) {
			var got Symbol
			assert.NoError(t, json.Unmarshal([]byte(tt.json), &got))
			assert.Equal(t, tt.want, got)
		})
	}

	var got Symbol
	assert.ErrorIs(t, json.Unmarshal([]byte(`"UNKNOWN"`), &got), ErrUnsupportedSymbol)
}
