package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/ijufumi/gogmocoin/v2/api/internal/api"
	"github.com/ijufumi/gogmocoin/v2/api/private/rest/model"
)

// WithdrawalAddresses is the client interface for the registered withdrawal addresses endpoint.
type WithdrawalAddresses interface {
	WithdrawalAddresses(symbol consts.Symbol) (*model.WithdrawalAddressesRes, error)
	WithdrawalAddressesWithContext(ctx context.Context, symbol consts.Symbol) (*model.WithdrawalAddressesRes, error)
}

func newWithdrawalAddresses(apiKey, secretKey string) withdrawalAddresses {
	return withdrawalAddresses{
		RestAPIBase: api.NewPrivateRestAPIBase(apiKey, secretKey),
	}
}

type withdrawalAddresses struct {
	api.RestAPIBase
}

// WithdrawalAddresses retrieves the reviewed withdrawal addresses registered for the given
// symbol using a background context.
func (w *withdrawalAddresses) WithdrawalAddresses(symbol consts.Symbol) (*model.WithdrawalAddressesRes, error) {
	return w.WithdrawalAddressesWithContext(context.Background(), symbol)
}

// WithdrawalAddressesWithContext retrieves the reviewed withdrawal addresses registered for
// the given symbol using the provided context. Addresses are registered on the member page.
func (w *withdrawalAddresses) WithdrawalAddressesWithContext(ctx context.Context, symbol consts.Symbol) (*model.WithdrawalAddressesRes, error) {
	if symbol == consts.SymbolNONE {
		return nil, fmt.Errorf("[WithdrawalAddresses]error:symbol is required")
	}

	param := url.Values{
		"symbol": {string(symbol)},
	}

	res, err := w.Get(ctx, param, "/v1/account/withdrawal/crypto/addresses")
	if err != nil {
		return nil, err
	}

	withdrawalAddressesRes := new(model.WithdrawalAddressesRes)
	err = json.Unmarshal(res, withdrawalAddressesRes)
	if err != nil {
		return nil, fmt.Errorf("[WithdrawalAddresses]error:%v,body:%s", err, res)
	}

	if !withdrawalAddressesRes.Success() {
		return nil, withdrawalAddressesRes.Error()
	}

	return withdrawalAddressesRes, nil
}
