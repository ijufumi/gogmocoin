package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/ijufumi/gogmocoin/v2/api/internal/api"
	"github.com/ijufumi/gogmocoin/v2/api/private/rest/model"
	"github.com/shopspring/decimal"
)

// CloseBulkOrder is the client interface for the bulk position close endpoint.
type CloseBulkOrder interface {
	CloseBulkOrder(symbol consts.Symbol, side consts.Side, executionType consts.ExecutionType, price, size decimal.Decimal) (*model.CloseBulkOrderRes, error)
	CloseBulkOrderWithContext(ctx context.Context, symbol consts.Symbol, side consts.Side, executionType consts.ExecutionType, price, size decimal.Decimal) (*model.CloseBulkOrderRes, error)
	CloseBulkOrderWithRequest(req model.CloseBulkOrderReq) (*model.CloseBulkOrderRes, error)
	CloseBulkOrderWithRequestWithContext(ctx context.Context, req model.CloseBulkOrderReq) (*model.CloseBulkOrderRes, error)
}

func newCloseBulkOrder(apiKey, secretKey string) closeBulkOrder {
	return closeBulkOrder{
		RestAPIBase: api.NewPrivateRestAPIBase(apiKey, secretKey),
	}
}

type closeBulkOrder struct {
	api.RestAPIBase
}

// CloseBulkOrder closes positions for the given symbol in bulk using a background context.
func (c *closeBulkOrder) CloseBulkOrder(symbol consts.Symbol, side consts.Side, executionType consts.ExecutionType, price, size decimal.Decimal) (*model.CloseBulkOrderRes, error) {
	return c.CloseBulkOrderWithContext(context.Background(), symbol, side, executionType, price, size)
}

// CloseBulkOrderWithContext closes positions for the given symbol in bulk using the provided context.
func (c *closeBulkOrder) CloseBulkOrderWithContext(ctx context.Context, symbol consts.Symbol, side consts.Side, executionType consts.ExecutionType, price, size decimal.Decimal) (*model.CloseBulkOrderRes, error) {
	request := model.CloseBulkOrderReq{
		Symbol:        symbol,
		Side:          side,
		ExecutionType: executionType,
		Size:          size,
	}

	if executionType == consts.ExecutionTypeLIMIT {
		request.Price = &price
	}

	return c.CloseBulkOrderWithRequestWithContext(ctx, request)
}

// CloseBulkOrderWithRequest closes positions in bulk as described by req using a background
// context. Use it to set fields that CloseBulkOrder does not take, such as ClientOrderID.
func (c *closeBulkOrder) CloseBulkOrderWithRequest(req model.CloseBulkOrderReq) (*model.CloseBulkOrderRes, error) {
	return c.CloseBulkOrderWithRequestWithContext(context.Background(), req)
}

// CloseBulkOrderWithRequestWithContext closes positions in bulk as described by req using the
// provided context. req is sent as is: set Price for LIMIT and STOP orders.
func (c *closeBulkOrder) CloseBulkOrderWithRequestWithContext(ctx context.Context, req model.CloseBulkOrderReq) (*model.CloseBulkOrderRes, error) {
	if req.ClientOrderID != "" {
		if err := validateClientOrderID(req.ClientOrderID); err != nil {
			return nil, fmt.Errorf("[CloseBulkOrder]error:%w", err)
		}
	}

	res, err := c.Post(ctx, req, "/v1/closeBulkOrder")
	if err != nil {
		return nil, err
	}

	response := new(model.CloseBulkOrderRes)
	err = json.Unmarshal(res, response)
	if err != nil {
		return nil, fmt.Errorf("[CloseBulkOrder]error:%v,body:%s", err, res)
	}

	if !response.Success() {
		return nil, response.Error()
	}
	return response, nil
}
