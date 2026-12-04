package model

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/stretchr/testify/assert"
)

func Test_UnmarshalAccountMarginRes(t *testing.T) {
	b, err := os.ReadFile("account_margin_test_success.json")
	assert.NoError(t, err)

	var res AccountMarginRes
	assert.NoError(t, json.Unmarshal(b, &res))
	assert.Equal(t, "57262506", res.Data.AvailableAmount.String())
	assert.Equal(t, "57262506", res.Data.AvailableAmountForSpot.String())
	assert.Equal(t, consts.CryptoShortfallStatusNormal, res.Data.CryptoShortfallStatus)
}
