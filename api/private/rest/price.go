package rest

import "github.com/ijufumi/gogmocoin/v2/api/common/consts"

// needsPrice reports whether an order of the given execution type must carry a price.
// GMO Coin requires a price for LIMIT and STOP orders, and none for MARKET orders.
func needsPrice(executionType consts.ExecutionType) bool {
	return executionType == consts.ExecutionTypeLIMIT || executionType == consts.ExecutionTypeSTOP
}
