package model

import (
	"time"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/ijufumi/gogmocoin/v2/api/common/model"
)

// WithdrawalAddressesRes is the response of the registered withdrawal addresses endpoint.
type WithdrawalAddressesRes struct {
	Data struct {
		List []struct {
			// AddressID is the ID to pass as WithdrawalReq.AddressID.
			AddressID int64         `json:"addressId"`
			Symbol    consts.Symbol `json:"symbol"`
			// Name is the address name registered on the member page.
			Name    string `json:"name"`
			Address string `json:"address"`
			// ChainType is the chain type of the address (0 or 1).
			ChainType int             `json:"chainType"`
			VaspType  consts.VaspType `json:"vaspType"`
			// VaspName is the name of the destination exchange. It is nil unless VaspType is
			// SYGNA_VASP or OTHER_VASP.
			VaspName *string `json:"vaspName"`
			// ReceiverType is nil when the receiver is neither the account holder nor a third party.
			ReceiverType *consts.ReceiverType `json:"receiverType"`
			// Sendable reports whether a withdrawal to this address can be requested now.
			Sendable bool `json:"sendable"`
			// SendableFrom is when the address becomes sendable. It is nil when Sendable is true.
			SendableFrom *time.Time `json:"sendableFrom"`
		} `json:"list"`
	} `json:"data"`
	model.ResponseCommon
}
