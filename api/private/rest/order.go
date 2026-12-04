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

// Order is the client interface for the new order endpoint.
type Order interface {
	Order(symbol consts.Symbol, side consts.Side, executionType consts.ExecutionType, price, size decimal.Decimal) (*model.OrderRes, error)
	OrderWithContext(ctx context.Context, symbol consts.Symbol, side consts.Side, executionType consts.ExecutionType, price, size decimal.Decimal) (*model.OrderRes, error)
	OrderWithRequest(req model.OrderReq) (*model.OrderRes, error)
	OrderWithRequestWithContext(ctx context.Context, req model.OrderReq) (*model.OrderRes, error)
}

func newOrder(apiKey, secretKey string) order {
	return order{
		RestAPIBase: api.NewPrivateRestAPIBase(apiKey, secretKey),
	}
}

type order struct {
	api.RestAPIBase
}

// Order places a new order for the given symbol using a background context.
func (c *order) Order(symbol consts.Symbol, side consts.Side, executionType consts.ExecutionType, price, size decimal.Decimal) (*model.OrderRes, error) {
	return c.OrderWithContext(context.Background(), symbol, side, executionType, price, size)
}

// OrderWithContext places a new order for the given symbol using the provided context.
func (c *order) OrderWithContext(ctx context.Context, symbol consts.Symbol, side consts.Side, executionType consts.ExecutionType, price, size decimal.Decimal) (*model.OrderRes, error) {
	req := model.OrderReq{
		Symbol:        symbol,
		Side:          side,
		ExecutionType: executionType,
		Size:          size,
	}

	if executionType == consts.ExecutionTypeLIMIT {
		req.Price = &price
	}

	return c.OrderWithRequestWithContext(ctx, req)
}

// OrderWithRequest places a new order described by req using a background context.
// Use it to set fields that Order does not take, such as ClientOrderID.
func (c *order) OrderWithRequest(req model.OrderReq) (*model.OrderRes, error) {
	return c.OrderWithRequestWithContext(context.Background(), req)
}

// OrderWithRequestWithContext places a new order described by req using the provided context.
// req is sent as is: set Price for LIMIT and STOP orders.
func (c *order) OrderWithRequestWithContext(ctx context.Context, req model.OrderReq) (*model.OrderRes, error) {
	if req.ClientOrderID != "" {
		if err := validateClientOrderID(req.ClientOrderID); err != nil {
			return nil, fmt.Errorf("[order]error:%w", err)
		}
	}

	res, err := c.Post(ctx, req, "/v1/order")
	if err != nil {
		return nil, err
	}

	orderRes := new(model.OrderRes)
	err = json.Unmarshal(res, orderRes)
	if err != nil {
		return nil, fmt.Errorf("[order]error:%v,body:%s", err, res)
	}

	if !orderRes.Success() {
		return nil, orderRes.Error()
	}
	return orderRes, nil
}
