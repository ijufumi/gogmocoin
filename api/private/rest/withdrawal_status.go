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

// WithdrawalStatus is the client interface for the crypto asset withdrawal status endpoint.
type WithdrawalStatus interface {
	WithdrawalStatusByOrderID(orderID int64) (*model.WithdrawalStatusRes, error)
	WithdrawalStatusByOrderIDWithContext(ctx context.Context, orderID int64) (*model.WithdrawalStatusRes, error)
	WithdrawalStatusByClientOrderID(clientOrderID string) (*model.WithdrawalStatusRes, error)
	WithdrawalStatusByClientOrderIDWithContext(ctx context.Context, clientOrderID string) (*model.WithdrawalStatusRes, error)
}

func newWithdrawalStatus(apiKey, secretKey string) withdrawalStatus {
	return withdrawalStatus{
		RestAPIBase: api.NewPrivateRestAPIBase(apiKey, secretKey),
	}
}

type withdrawalStatus struct {
	api.RestAPIBase
}

// WithdrawalStatusByOrderID retrieves the status of the withdrawal request with the given
// order ID using a background context.
func (w *withdrawalStatus) WithdrawalStatusByOrderID(orderID int64) (*model.WithdrawalStatusRes, error) {
	return w.WithdrawalStatusByOrderIDWithContext(context.Background(), orderID)
}

// WithdrawalStatusByOrderIDWithContext retrieves the status of the withdrawal request with
// the given order ID using the provided context.
func (w *withdrawalStatus) WithdrawalStatusByOrderIDWithContext(ctx context.Context, orderID int64) (*model.WithdrawalStatusRes, error) {
	if orderID <= 0 {
		return nil, fmt.Errorf("[WithdrawalStatus]error:orderId is required")
	}

	param := url.Values{
		"orderId": {strconv.FormatInt(orderID, 10)},
	}

	return w.get(ctx, param)
}

// WithdrawalStatusByClientOrderID retrieves the status of the withdrawal request with the
// given client order ID using a background context.
func (w *withdrawalStatus) WithdrawalStatusByClientOrderID(clientOrderID string) (*model.WithdrawalStatusRes, error) {
	return w.WithdrawalStatusByClientOrderIDWithContext(context.Background(), clientOrderID)
}

// WithdrawalStatusByClientOrderIDWithContext retrieves the status of the withdrawal request
// with the given client order ID using the provided context. ERR-5158 means no such request
// was accepted.
func (w *withdrawalStatus) WithdrawalStatusByClientOrderIDWithContext(ctx context.Context, clientOrderID string) (*model.WithdrawalStatusRes, error) {
	if err := validateClientOrderID(clientOrderID); err != nil {
		return nil, fmt.Errorf("[WithdrawalStatus]error:%w", err)
	}

	param := url.Values{
		"clientOrderId": {clientOrderID},
	}

	return w.get(ctx, param)
}

func (w *withdrawalStatus) get(ctx context.Context, param url.Values) (*model.WithdrawalStatusRes, error) {
	res, err := w.Get(ctx, param, "/v1/account/withdrawal/crypto/status")
	if err != nil {
		return nil, err
	}

	withdrawalStatusRes := new(model.WithdrawalStatusRes)
	err = json.Unmarshal(res, withdrawalStatusRes)
	if err != nil {
		return nil, fmt.Errorf("[WithdrawalStatus]error:%v,body:%s", err, res)
	}

	if !withdrawalStatusRes.Success() {
		return nil, withdrawalStatusRes.Error()
	}

	return withdrawalStatusRes, nil
}
