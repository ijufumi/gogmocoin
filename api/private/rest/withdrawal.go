package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"unicode/utf8"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/ijufumi/gogmocoin/v2/api/internal/api"
	"github.com/ijufumi/gogmocoin/v2/api/private/rest/model"
)

// Withdrawal is the client interface for the crypto asset withdrawal endpoint.
type Withdrawal interface {
	Withdrawal(req model.WithdrawalReq) (*model.WithdrawalRes, error)
	WithdrawalWithContext(ctx context.Context, req model.WithdrawalReq) (*model.WithdrawalRes, error)
}

func newWithdrawal(apiKey, secretKey string) withdrawal {
	return withdrawal{
		RestAPIBase: api.NewPrivateRestAPIBase(apiKey, secretKey),
	}
}

type withdrawal struct {
	api.RestAPIBase
}

// Withdrawal requests a crypto asset withdrawal to a registered address using a background
// context. See WithdrawalWithContext.
func (w *withdrawal) Withdrawal(req model.WithdrawalReq) (*model.WithdrawalRes, error) {
	return w.WithdrawalWithContext(context.Background(), req)
}

// WithdrawalWithContext requests a crypto asset withdrawal to a registered address using the
// provided context. It needs an API key with the withdrawal permission.
//
// An error such as ERR-5000, ERR-5004, an HTTP 5xx status or a timeout does not mean the
// request failed: it may have been accepted. Check it with WithdrawalStatusByClientOrderID,
// and retry only with the same ClientOrderID (a reused ClientOrderID returns ERR-915 instead
// of sending twice). Retrying with a new ClientOrderID can send the assets twice.
func (w *withdrawal) WithdrawalWithContext(ctx context.Context, req model.WithdrawalReq) (*model.WithdrawalRes, error) {
	if err := validateWithdrawalReq(req); err != nil {
		return nil, fmt.Errorf("[Withdrawal]error:%w", err)
	}

	res, err := w.Post(ctx, req, "/v1/account/withdrawal/crypto")
	if err != nil {
		return nil, err
	}

	withdrawalRes := new(model.WithdrawalRes)
	err = json.Unmarshal(res, withdrawalRes)
	if err != nil {
		return nil, fmt.Errorf("[Withdrawal]error:%v,body:%s", err, res)
	}

	if !withdrawalRes.Success() {
		return nil, withdrawalRes.Error()
	}

	return withdrawalRes, nil
}

const (
	maxPurposeTextLength = 400
	maxTradeTextLength   = 256
)

var countryCodePattern = regexp.MustCompile(`^[A-Z]{3}$`)

// validateWithdrawalReq checks the constraints of the withdrawal request that do not depend
// on the account, the address or the purpose, so that malformed requests are never sent.
func validateWithdrawalReq(req model.WithdrawalReq) error {
	if err := validateClientOrderID(req.ClientOrderID); err != nil {
		return err
	}
	if req.Symbol == consts.SymbolNONE {
		return errors.New("symbol is required")
	}
	if req.AddressID <= 0 {
		return errors.New("addressId is required")
	}
	if !req.SendAmount.IsPositive() {
		return fmt.Errorf("sendAmount must be positive: %s", req.SendAmount)
	}
	if utf8.RuneCountInString(req.PurposeText) > maxPurposeTextLength {
		return fmt.Errorf("purposeText must be at most %d characters", maxPurposeTextLength)
	}
	if req.TradeDetails != nil {
		if err := validateTradeDetails(*req.TradeDetails); err != nil {
			return fmt.Errorf("tradeDetails: %w", err)
		}
	}
	return nil
}

func validateTradeDetails(d model.WithdrawalTradeDetails) error {
	if d.ItemName == "" {
		return errors.New("itemName is required")
	}
	if utf8.RuneCountInString(d.ItemName) > maxTradeTextLength {
		return fmt.Errorf("itemName must be at most %d characters", maxTradeTextLength)
	}
	locations := []struct {
		name string
		loc  model.WithdrawalLocation
	}{
		{name: "receiverLocation", loc: d.ReceiverLocation},
		{name: "originLocation", loc: d.OriginLocation},
		{name: "shipmentLocation", loc: d.ShipmentLocation},
	}
	for _, l := range locations {
		if err := validateLocation(l.loc); err != nil {
			return fmt.Errorf("%s: %w", l.name, err)
		}
	}
	return nil
}

func validateLocation(loc model.WithdrawalLocation) error {
	if err := validateCountryCode(loc.CountryCode); err != nil {
		return err
	}
	if (loc.RegionCode == "") == (loc.CityName == "") {
		return errors.New("set exactly one of regionCode and cityName")
	}
	if utf8.RuneCountInString(loc.CityName) > maxTradeTextLength {
		return fmt.Errorf("cityName must be at most %d characters", maxTradeTextLength)
	}
	return nil
}

func validateCountryCode(code string) error {
	if !countryCodePattern.MatchString(code) {
		return fmt.Errorf("countryCode must be 3 uppercase letters (ISO 3166-1 alpha-3): %q", code)
	}
	return nil
}
