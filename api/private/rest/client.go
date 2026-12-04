package rest

import (
	"github.com/ijufumi/gogmocoin/v2/api/common/configuration"
)

// Client is the private REST API client composing every authenticated endpoint.
type Client interface {
	AccountMargin
	AccountAssets
	ExchangeFeeHistory

	WithdrawalAddresses
	WithdrawalPurposes
	WithdrawalNations
	WithdrawalProvinces
	Withdrawal
	WithdrawalStatus
	CancelWithdrawal

	Orders
	ActiveOrders
	Executions
	LastExecutions
	OpenPositions
	PositionSummary

	Order
	ChangeOrder
	CancelOrder

	CloseOrder
	CloseBulkOrder

	ChangeLosscutPrice

	WSAuth
}

type client struct {
	accountMargin
	accountAssets
	exchangeFeeHistory

	withdrawalAddresses
	withdrawalPurposes
	withdrawalNations
	withdrawalProvinces
	withdrawal
	withdrawalStatus
	cancelWithdrawal

	orders
	activeOrders
	executions
	lastExecutions
	openPositions
	positionSummary

	order
	changeOrder
	cancelOrder

	closeOrder
	closeBulkOrder

	changeLosscutPrice

	wsAuth
}

// NewWithKeys create Client instance.
func NewWithKeys(apiKey, secretKey string) Client {
	c := &client{
		accountAssets: newAccountAssets(apiKey, secretKey),
		accountMargin: newAccountMargin(apiKey, secretKey),

		exchangeFeeHistory: newExchangeFeeHistory(apiKey, secretKey),

		withdrawalAddresses: newWithdrawalAddresses(apiKey, secretKey),
		withdrawalPurposes:  newWithdrawalPurposes(apiKey, secretKey),
		withdrawalNations:   newWithdrawalNations(apiKey, secretKey),
		withdrawalProvinces: newWithdrawalProvinces(apiKey, secretKey),
		withdrawal:          newWithdrawal(apiKey, secretKey),
		withdrawalStatus:    newWithdrawalStatus(apiKey, secretKey),
		cancelWithdrawal:    newCancelWithdrawal(apiKey, secretKey),

		activeOrders:    newActiveOrders(apiKey, secretKey),
		orders:          newOrders(apiKey, secretKey),
		executions:      newExecutions(apiKey, secretKey),
		lastExecutions:  newLastExecutions(apiKey, secretKey),
		openPositions:   newOpenPositions(apiKey, secretKey),
		positionSummary: newPositionSummary(apiKey, secretKey),

		order:       newOrder(apiKey, secretKey),
		changeOrder: newChangeOrder(apiKey, secretKey),
		cancelOrder: newCancelOrder(apiKey, secretKey),

		closeOrder:     newCloseOrder(apiKey, secretKey),
		closeBulkOrder: newCloseBulkOrder(apiKey, secretKey),

		changeLosscutPrice: newChangeLosscutPrice(apiKey, secretKey),

		wsAuth: newWSAuth(apiKey, secretKey),
	}

	return c
}

// New returns a private REST API client using the API key and secret from configuration.
func New() Client {
	apiKey := configuration.APIKey()
	secretKey := configuration.APISecret()
	return NewWithKeys(apiKey, secretKey)
}
