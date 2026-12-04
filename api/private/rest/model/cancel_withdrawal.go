package model

import (
	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/ijufumi/gogmocoin/v2/api/common/model"
)

// CancelWithdrawalReq is the request of the crypto asset withdrawal cancel endpoint.
type CancelWithdrawalReq struct {
	OrderID int64 `json:"orderId"`
}

// CancelWithdrawalRes is the response of the crypto asset withdrawal cancel endpoint.
type CancelWithdrawalRes struct {
	Data struct {
		OrderID int64 `json:"orderId"`
		// Status is the status when the cancel request was accepted. It stays UNDER_REVIEW
		// until the cancellation completes.
		Status consts.WithdrawalStatus `json:"status"`
		// CancelRequested reports whether the cancel request was accepted.
		CancelRequested bool `json:"cancelRequested"`
	} `json:"data"`
	model.ResponseCommon
}
