package model

import (
	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/ijufumi/gogmocoin/v2/api/common/model"
	"github.com/shopspring/decimal"
	"time"
)

// LastExecutionsRes is the response of the latest executions endpoint.
type LastExecutionsRes struct {
	Data struct {
		List []struct {
			ExecutionID   int64             `json:"executionId"`
			OrderID       int64             `json:"orderId"`
			ClientOrderID string            `json:"clientOrderId"`
			Symbol        consts.Symbol     `json:"symbol"`
			Side          consts.Side       `json:"side"`
			SettleType    consts.SettleType `json:"settleType"`
			Size          decimal.Decimal   `json:"size"`
			Price         decimal.Decimal   `json:"price"`
			LossGain      decimal.Decimal   `json:"lossGain"`
			Fee           decimal.Decimal   `json:"fee"`
			Timestamp     time.Time         `json:"timestamp"`
		} `json:"list"`
		model.Pagination `json:"pagination"`
	} `json:"data"`
	model.ResponseCommon
}
