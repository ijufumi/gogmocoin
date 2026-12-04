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

// CloseOrder is the client interface for the position close endpoint.
type CloseOrder interface {
	CloseOrder(positionID int64, symbol consts.Symbol, side consts.Side, executionType consts.ExecutionType, price, size decimal.Decimal) (*model.CloseOrderRes, error)
	CloseOrderWithContext(ctx context.Context, positionID int64, symbol consts.Symbol, side consts.Side, executionType consts.ExecutionType, price, size decimal.Decimal) (*model.CloseOrderRes, error)
	CloseOrderWithRequest(req model.CloseOrderReq) (*model.CloseOrderRes, error)
	CloseOrderWithRequestWithContext(ctx context.Context, req model.CloseOrderReq) (*model.CloseOrderRes, error)
}

func newCloseOrder(apiKey, secretKey string) closeOrder {
	return closeOrder{
		RestAPIBase: api.NewPrivateRestAPIBase(apiKey, secretKey),
	}
}

type closeOrder struct {
	api.RestAPIBase
}

// CloseOrder closes the given position using a background context.
func (c *closeOrder) CloseOrder(positionID int64, symbol consts.Symbol, side consts.Side, executionType consts.ExecutionType, price, size decimal.Decimal) (*model.CloseOrderRes, error) {
	return c.CloseOrderWithContext(context.Background(), positionID, symbol, side, executionType, price, size)
}

// CloseOrderWithContext closes the given position using the provided context.
func (c *closeOrder) CloseOrderWithContext(ctx context.Context, positionID int64, symbol consts.Symbol, side consts.Side, executionType consts.ExecutionType, price, size decimal.Decimal) (*model.CloseOrderRes, error) {
	req := model.CloseOrderReq{
		Symbol:        symbol,
		Side:          side,
		ExecutionType: executionType,
		SettlePosition: []model.SettlePosition{{
			PositionID: positionID,
			Size:       size,
		}},
	}

	if executionType == consts.ExecutionTypeLIMIT {
		req.Price = &price
	}

	return c.CloseOrderWithRequestWithContext(ctx, req)
}

// CloseOrderWithRequest closes the positions described by req using a background context.
// Use it to set fields that CloseOrder does not take, such as ClientOrderID or several
// settle positions.
func (c *closeOrder) CloseOrderWithRequest(req model.CloseOrderReq) (*model.CloseOrderRes, error) {
	return c.CloseOrderWithRequestWithContext(context.Background(), req)
}

// CloseOrderWithRequestWithContext closes the positions described by req using the provided
// context. req is sent as is: set Price for LIMIT and STOP orders.
func (c *closeOrder) CloseOrderWithRequestWithContext(ctx context.Context, req model.CloseOrderReq) (*model.CloseOrderRes, error) {
	if req.ClientOrderID != "" {
		if err := validateClientOrderID(req.ClientOrderID); err != nil {
			return nil, fmt.Errorf("[CloseOrder]error:%w", err)
		}
	}

	res, err := c.Post(ctx, req, "/v1/closeOrder")
	if err != nil {
		return nil, err
	}

	closeOrderRes := new(model.CloseOrderRes)
	err = json.Unmarshal(res, closeOrderRes)
	if err != nil {
		return nil, fmt.Errorf("[CloseOrder]error:%v,body:%s", err, res)
	}

	if !closeOrderRes.Success() {
		return nil, closeOrderRes.Error()
	}
	return closeOrderRes, nil
}
