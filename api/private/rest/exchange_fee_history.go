package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/ijufumi/gogmocoin/v2/api/internal/api"
	"github.com/ijufumi/gogmocoin/v2/api/private/rest/model"
)

// ExchangeFeeHistory is the client interface for the exchange leverage fee and trading fee
// refund history endpoint.
type ExchangeFeeHistory interface {
	ExchangeFeeHistory(req model.ExchangeFeeHistoryReq) (*model.ExchangeFeeHistoryRes, error)
	ExchangeFeeHistoryWithContext(ctx context.Context, req model.ExchangeFeeHistoryReq) (*model.ExchangeFeeHistoryRes, error)
}

func newExchangeFeeHistory(apiKey, secretKey string) exchangeFeeHistory {
	return exchangeFeeHistory{
		RestAPIBase: api.NewPrivateRestAPIBase(apiKey, secretKey),
	}
}

type exchangeFeeHistory struct {
	api.RestAPIBase
}

// ExchangeFeeHistory retrieves the history of exchange leverage fees and trading fee refunds
// using a background context.
func (e *exchangeFeeHistory) ExchangeFeeHistory(req model.ExchangeFeeHistoryReq) (*model.ExchangeFeeHistoryRes, error) {
	return e.ExchangeFeeHistoryWithContext(context.Background(), req)
}

// ExchangeFeeHistoryWithContext retrieves the history of exchange leverage fees and trading
// fee refunds using the provided context. Items are returned newest first; pass the returned
// pagination cursor in the next request to retrieve older items.
func (e *exchangeFeeHistory) ExchangeFeeHistoryWithContext(ctx context.Context, req model.ExchangeFeeHistoryReq) (*model.ExchangeFeeHistoryRes, error) {
	if req.FromDate == "" {
		return nil, fmt.Errorf("[ExchangeFeeHistory]error:fromDate is required")
	}

	param := url.Values{
		"fromDate": {req.FromDate},
	}
	if req.ToDate != "" {
		param.Set("toDate", req.ToDate)
	}
	if req.Count > 0 {
		param.Set("count", strconv.Itoa(req.Count))
	}
	if req.Cursor != "" {
		param.Set("cursor", req.Cursor)
	}

	res, err := e.Get(ctx, param, "/v1/account/exchangeFee/history")
	if err != nil {
		return nil, err
	}

	exchangeFeeHistoryRes := new(model.ExchangeFeeHistoryRes)
	err = json.Unmarshal(res, exchangeFeeHistoryRes)
	if err != nil {
		return nil, fmt.Errorf("[ExchangeFeeHistory]error:%v,body:%s", err, res)
	}

	if !exchangeFeeHistoryRes.Success() {
		return nil, exchangeFeeHistoryRes.Error()
	}

	return exchangeFeeHistoryRes, nil
}
