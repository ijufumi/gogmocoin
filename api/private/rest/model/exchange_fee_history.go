package model

import (
	"time"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/ijufumi/gogmocoin/v2/api/common/model"
	"github.com/shopspring/decimal"
)

// ExchangeFeeHistoryReq is the request of the exchange fee history endpoint.
type ExchangeFeeHistoryReq struct {
	// FromDate is the first business day to retrieve, formatted as YYYYMMDD (e.g. "20260601").
	// Required.
	FromDate string
	// ToDate is the last business day to retrieve, formatted as YYYYMMDD. When empty, only
	// FromDate is retrieved. It must be at most 7 days after FromDate.
	ToDate string
	// Count is the maximum number of items per page, from 1 to 100. Zero means the server
	// default (100).
	Count int
	// Cursor is the pagination.cursor of the previous response, used to retrieve the next
	// (older) page. FromDate and ToDate must be the same as in the previous request.
	Cursor string
}

// ExchangeFeeHistoryRes is the response of the exchange fee history endpoint.
type ExchangeFeeHistoryRes struct {
	Data struct {
		Pagination struct {
			// Cursor is set only when there is a next page.
			Cursor string `json:"cursor"`
		} `json:"pagination"`
		List []struct {
			Symbol           consts.Symbol   `json:"symbol"`
			FeeType          consts.FeeType  `json:"feeType"`
			DeliveryDate     string          `json:"deliveryDate"`
			DeliveryDatetime time.Time       `json:"deliveryDatetime"`
			DeliveryAmount   decimal.Decimal `json:"deliveryAmount"`
		} `json:"list"`
		// LastFinalizedDate is the latest business day (YYYYMMDD) whose items are final. It is
		// empty for accounts whose first daily processing has not completed yet.
		LastFinalizedDate string `json:"lastFinalizedDate"`
	} `json:"data"`
	model.ResponseCommon
}
