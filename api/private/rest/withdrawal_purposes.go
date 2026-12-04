package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/ijufumi/gogmocoin/v2/api/internal/api"
	"github.com/ijufumi/gogmocoin/v2/api/private/rest/model"
)

// WithdrawalPurposes is the client interface for the withdrawal purposes endpoint.
type WithdrawalPurposes interface {
	WithdrawalPurposes() (*model.WithdrawalPurposesRes, error)
	WithdrawalPurposesWithContext(ctx context.Context) (*model.WithdrawalPurposesRes, error)
}

func newWithdrawalPurposes(apiKey, secretKey string) withdrawalPurposes {
	return withdrawalPurposes{
		RestAPIBase: api.NewPrivateRestAPIBase(apiKey, secretKey),
	}
}

type withdrawalPurposes struct {
	api.RestAPIBase
}

// WithdrawalPurposes retrieves the withdrawal purposes available to the account using a background context.
func (w *withdrawalPurposes) WithdrawalPurposes() (*model.WithdrawalPurposesRes, error) {
	return w.WithdrawalPurposesWithContext(context.Background())
}

// WithdrawalPurposesWithContext retrieves the withdrawal purposes available to the account using the provided context.
func (w *withdrawalPurposes) WithdrawalPurposesWithContext(ctx context.Context) (*model.WithdrawalPurposesRes, error) {
	res, err := w.Get(ctx, url.Values{}, "/v1/account/withdrawal/crypto/purposes")
	if err != nil {
		return nil, err
	}

	withdrawalPurposesRes := new(model.WithdrawalPurposesRes)
	err = json.Unmarshal(res, withdrawalPurposesRes)
	if err != nil {
		return nil, fmt.Errorf("[WithdrawalPurposes]error:%v,body:%s", err, res)
	}

	if !withdrawalPurposesRes.Success() {
		return nil, withdrawalPurposesRes.Error()
	}

	return withdrawalPurposesRes, nil
}
