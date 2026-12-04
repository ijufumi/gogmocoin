package model

import "github.com/ijufumi/gogmocoin/v2/api/common/model"

// WithdrawalPurposesRes is the response of the withdrawal purposes endpoint.
type WithdrawalPurposesRes struct {
	Data struct {
		List []struct {
			// PurposeCode is the code to pass as WithdrawalReq.PurposeCode.
			PurposeCode int    `json:"purposeCode"`
			Name        string `json:"name"`
			NameEn      string `json:"nameEn"`
			// RequiresText reports whether WithdrawalReq.PurposeText is required.
			RequiresText bool `json:"requiresText"`
			// RequiresTradeDetails reports whether WithdrawalReq.TradeDetails is required.
			RequiresTradeDetails bool `json:"requiresTradeDetails"`
		} `json:"list"`
	} `json:"data"`
	model.ResponseCommon
}
