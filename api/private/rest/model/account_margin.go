package model

import (
	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/ijufumi/gogmocoin/v2/api/common/model"
	"github.com/shopspring/decimal"
)

// AccountMarginRes is the response of the account margin endpoint.
type AccountMarginRes struct {
	Data struct {
		ProfitLoss       decimal.Decimal `json:"profitLoss"`
		ActualProfitLoss decimal.Decimal `json:"actualProfitLoss"`
		Margin           decimal.Decimal `json:"margin"`
		// AvailableAmount is the buying power for leveraged trading, including the
		// valuation of crypto assets pledged as collateral.
		AvailableAmount decimal.Decimal `json:"availableAmount"`
		// AvailableAmountForSpot is the buying power for spot trading, excluding the
		// valuation of crypto assets pledged as collateral.
		AvailableAmountForSpot decimal.Decimal `json:"availableAmountForSpot"`
		// CryptoShortfallStatus is the shortfall status of the collateral crypto assets.
		CryptoShortfallStatus consts.CryptoShortfallStatus `json:"cryptoShortfallStatus"`
	} `json:"data"`
	model.ResponseCommon
}
