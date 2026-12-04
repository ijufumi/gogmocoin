package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/ijufumi/gogmocoin/v2/api/internal/api"
	"github.com/ijufumi/gogmocoin/v2/api/private/rest/model"
)

// WithdrawalNations is the client interface for the withdrawal nations endpoint.
type WithdrawalNations interface {
	WithdrawalNations() (*model.WithdrawalNationsRes, error)
	WithdrawalNationsWithContext(ctx context.Context) (*model.WithdrawalNationsRes, error)
}

func newWithdrawalNations(apiKey, secretKey string) withdrawalNations {
	return withdrawalNations{
		RestAPIBase: api.NewPrivateRestAPIBase(apiKey, secretKey),
	}
}

type withdrawalNations struct {
	api.RestAPIBase
}

// WithdrawalNations retrieves the countries and regions usable as trade detail locations using a background context.
func (w *withdrawalNations) WithdrawalNations() (*model.WithdrawalNationsRes, error) {
	return w.WithdrawalNationsWithContext(context.Background())
}

// WithdrawalNationsWithContext retrieves the countries and regions usable as trade detail locations using the provided context.
func (w *withdrawalNations) WithdrawalNationsWithContext(ctx context.Context) (*model.WithdrawalNationsRes, error) {
	res, err := w.Get(ctx, url.Values{}, "/v1/account/withdrawal/crypto/nations")
	if err != nil {
		return nil, err
	}

	withdrawalNationsRes := new(model.WithdrawalNationsRes)
	err = json.Unmarshal(res, withdrawalNationsRes)
	if err != nil {
		return nil, fmt.Errorf("[WithdrawalNations]error:%v,body:%s", err, res)
	}

	if !withdrawalNationsRes.Success() {
		return nil, withdrawalNationsRes.Error()
	}

	return withdrawalNationsRes, nil
}
