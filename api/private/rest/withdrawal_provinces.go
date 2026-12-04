package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/ijufumi/gogmocoin/v2/api/internal/api"
	"github.com/ijufumi/gogmocoin/v2/api/private/rest/model"
)

// WithdrawalProvinces is the client interface for the withdrawal provinces endpoint.
type WithdrawalProvinces interface {
	WithdrawalProvinces(countryCode string) (*model.WithdrawalProvincesRes, error)
	WithdrawalProvincesWithContext(ctx context.Context, countryCode string) (*model.WithdrawalProvincesRes, error)
}

func newWithdrawalProvinces(apiKey, secretKey string) withdrawalProvinces {
	return withdrawalProvinces{
		RestAPIBase: api.NewPrivateRestAPIBase(apiKey, secretKey),
	}
}

type withdrawalProvinces struct {
	api.RestAPIBase
}

// WithdrawalProvinces retrieves the provinces of the given country (ISO 3166-1 alpha-3)
// usable as trade detail locations, using a background context.
func (w *withdrawalProvinces) WithdrawalProvinces(countryCode string) (*model.WithdrawalProvincesRes, error) {
	return w.WithdrawalProvincesWithContext(context.Background(), countryCode)
}

// WithdrawalProvincesWithContext retrieves the provinces of the given country (ISO 3166-1
// alpha-3) usable as trade detail locations, using the provided context. The list is empty
// for countries without provinces.
func (w *withdrawalProvinces) WithdrawalProvincesWithContext(ctx context.Context, countryCode string) (*model.WithdrawalProvincesRes, error) {
	if err := validateCountryCode(countryCode); err != nil {
		return nil, fmt.Errorf("[WithdrawalProvinces]error:%w", err)
	}

	param := url.Values{
		"countryCode": {countryCode},
	}

	res, err := w.Get(ctx, param, "/v1/account/withdrawal/crypto/provinces")
	if err != nil {
		return nil, err
	}

	withdrawalProvincesRes := new(model.WithdrawalProvincesRes)
	err = json.Unmarshal(res, withdrawalProvincesRes)
	if err != nil {
		return nil, fmt.Errorf("[WithdrawalProvinces]error:%v,body:%s", err, res)
	}

	if !withdrawalProvincesRes.Success() {
		return nil, withdrawalProvincesRes.Error()
	}

	return withdrawalProvincesRes, nil
}
