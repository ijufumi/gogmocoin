package model

import (
	"encoding/json"
	"testing"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/stretchr/testify/assert"
)

func Test_UnmarshalAccountMarginRes_MarginCallFields(t *testing.T) {
	body := `{"status":0,"data":{"actualProfitLoss":"68286188","availableAmount":"57262506",
		"margin":"1021682","marginCallStatus":"NORMAL","marginRatio":"6683.6","profitLoss":"0",
		"transferableAmount":"57262506"},"responsetime":"2019-03-19T02:15:06.051Z"}`

	var res AccountMarginRes
	assert.NoError(t, json.Unmarshal([]byte(body), &res))
	assert.Equal(t, consts.MarginCallStatusNormal, res.Data.MarginCallStatus)
	assert.Equal(t, "6683.6", res.Data.MarginRatio.String())
	assert.Equal(t, "57262506", res.Data.TransferableAmount.String())
	assert.Equal(t, "1021682", res.Data.Margin.String())
}
