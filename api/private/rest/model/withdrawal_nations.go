package model

import "github.com/ijufumi/gogmocoin/v2/api/common/model"

// WithdrawalNationsRes is the response of the withdrawal nations endpoint.
type WithdrawalNationsRes struct {
	Data struct {
		List []struct {
			// CountryCode is the ISO 3166-1 alpha-3 country or region code.
			CountryCode string `json:"countryCode"`
			Name        string `json:"name"`
			// HasProvinces reports whether a Location in this country takes a RegionCode
			// (true) or a CityName (false).
			HasProvinces bool `json:"hasProvinces"`
		} `json:"list"`
	} `json:"data"`
	model.ResponseCommon
}
