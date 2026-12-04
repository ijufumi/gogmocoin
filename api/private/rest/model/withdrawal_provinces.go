package model

import "github.com/ijufumi/gogmocoin/v2/api/common/model"

// WithdrawalProvincesRes is the response of the withdrawal provinces endpoint.
type WithdrawalProvincesRes struct {
	Data struct {
		List []struct {
			// RegionCode is a 3-digit code (e.g. "010"), unique only within a country.
			RegionCode string `json:"regionCode"`
			Name       string `json:"name"`
		} `json:"list"`
	} `json:"data"`
	model.ResponseCommon
}
