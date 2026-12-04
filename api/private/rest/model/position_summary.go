package model

import (
	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/ijufumi/gogmocoin/v2/api/common/model"
	"github.com/shopspring/decimal"
)

// PositionSummaryRes is the response of the position summary endpoint.
type PositionSummaryRes struct {
	Data struct {
		List []struct {
			Symbol              consts.Symbol   `json:"symbol"`
			Side                consts.Side     `json:"side"`
			SumPositionQuantity decimal.Decimal `json:"sumPositionQuantity"`
			SumOrderQuantity    decimal.Decimal `json:"sumOrderQuantity"`
			AveragePositionRate decimal.Decimal `json:"averagePositionRate"`
			PositionLossGain    decimal.Decimal `json:"positionLossGain"`
		} `json:"list"`
	} `json:"data"`
	model.ResponseCommon
}
