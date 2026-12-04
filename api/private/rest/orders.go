package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/ijufumi/gogmocoin/v2/api/internal/api"
	"github.com/ijufumi/gogmocoin/v2/api/private/rest/model"
	"net/url"
	"strconv"
	"strings"
)

// Orders is the client interface for the order lookup endpoint.
type Orders interface {
	Orders(orderID int64) (*model.OrdersRes, error)
	OrdersWithContext(ctx context.Context, orderID int64) (*model.OrdersRes, error)
	OrdersByClientOrderIDs(clientOrderIDs ...string) (*model.OrdersRes, error)
	OrdersByClientOrderIDsWithContext(ctx context.Context, clientOrderIDs ...string) (*model.OrdersRes, error)
}

func newOrders(apiKey, secretKey string) orders {
	return orders{
		RestAPIBase: api.NewPrivateRestAPIBase(apiKey, secretKey),
	}
}

type orders struct {
	api.RestAPIBase
}

// Orders retrieves the order with the given order ID using a background context.
func (o *orders) Orders(orderID int64) (*model.OrdersRes, error) {
	return o.OrdersWithContext(context.Background(), orderID)
}

// OrdersWithContext retrieves the order with the given order ID using the provided context.
func (o *orders) OrdersWithContext(ctx context.Context, orderID int64) (*model.OrdersRes, error) {
	param := url.Values{
		"orderId": {strconv.FormatInt(orderID, 10)},
	}

	return o.get(ctx, param)
}

// maxOrdersClientOrderIDs is the maximum number of clientOrderIds per orders request.
const maxOrdersClientOrderIDs = 10

// OrdersByClientOrderIDs retrieves the orders with the given client order IDs (up to 10)
// using a background context.
func (o *orders) OrdersByClientOrderIDs(clientOrderIDs ...string) (*model.OrdersRes, error) {
	return o.OrdersByClientOrderIDsWithContext(context.Background(), clientOrderIDs...)
}

// OrdersByClientOrderIDsWithContext retrieves the orders with the given client order IDs
// (up to 10) using the provided context.
func (o *orders) OrdersByClientOrderIDsWithContext(ctx context.Context, clientOrderIDs ...string) (*model.OrdersRes, error) {
	if len(clientOrderIDs) == 0 || len(clientOrderIDs) > maxOrdersClientOrderIDs {
		return nil, fmt.Errorf("[Orders]error:1 to %d clientOrderIds are required, got %d", maxOrdersClientOrderIDs, len(clientOrderIDs))
	}
	for _, id := range clientOrderIDs {
		if err := validateClientOrderID(id); err != nil {
			return nil, fmt.Errorf("[Orders]error:%w", err)
		}
	}

	param := url.Values{
		"clientOrderId": {strings.Join(clientOrderIDs, ",")},
	}

	return o.get(ctx, param)
}

func (o *orders) get(ctx context.Context, param url.Values) (*model.OrdersRes, error) {
	res, err := o.Get(ctx, param, "/v1/orders")
	if err != nil {
		return nil, err
	}
	ordersRes := new(model.OrdersRes)
	err = json.Unmarshal(res, ordersRes)
	if err != nil {
		return nil, fmt.Errorf("[Orders]error:%v,body:%s", err, res)
	}

	if !ordersRes.Success() {
		return nil, ordersRes.Error()
	}
	return ordersRes, nil
}
