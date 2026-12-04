package rest

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ijufumi/gogmocoin/v2/api/internal/api"
	"github.com/ijufumi/gogmocoin/v2/api/private/rest/model"
)

// CancelWithdrawal is the client interface for the crypto asset withdrawal cancel endpoint.
type CancelWithdrawal interface {
	CancelWithdrawal(orderID int64) (*model.CancelWithdrawalRes, error)
	CancelWithdrawalWithContext(ctx context.Context, orderID int64) (*model.CancelWithdrawalRes, error)
}

func newCancelWithdrawal(apiKey, secretKey string) cancelWithdrawal {
	return cancelWithdrawal{
		RestAPIBase: api.NewPrivateRestAPIBase(apiKey, secretKey),
	}
}

type cancelWithdrawal struct {
	api.RestAPIBase
}

// CancelWithdrawal requests cancellation of the withdrawal request with the given order ID
// using a background context.
func (c *cancelWithdrawal) CancelWithdrawal(orderID int64) (*model.CancelWithdrawalRes, error) {
	return c.CancelWithdrawalWithContext(context.Background(), orderID)
}

// CancelWithdrawalWithContext requests cancellation of the withdrawal request with the given
// order ID using the provided context. Only requests to SYGNA_VASP addresses that are still
// under review can be cancelled (see WithdrawalStatusRes Cancelable). A successful response
// means the cancellation was accepted, not completed: check WithdrawalStatus for CANCELED.
func (c *cancelWithdrawal) CancelWithdrawalWithContext(ctx context.Context, orderID int64) (*model.CancelWithdrawalRes, error) {
	if orderID <= 0 {
		return nil, fmt.Errorf("[CancelWithdrawal]error:orderId is required")
	}

	req := model.CancelWithdrawalReq{OrderID: orderID}
	res, err := c.Post(ctx, req, "/v1/account/withdrawal/crypto/cancel")
	if err != nil {
		return nil, err
	}

	cancelWithdrawalRes := new(model.CancelWithdrawalRes)
	err = json.Unmarshal(res, cancelWithdrawalRes)
	if err != nil {
		return nil, fmt.Errorf("[CancelWithdrawal]error:%v,body:%s", err, res)
	}

	if !cancelWithdrawalRes.Success() {
		return nil, cancelWithdrawalRes.Error()
	}

	return cancelWithdrawalRes, nil
}
