package consts

// CancelType is the reason an order was cancelled.
type CancelType string

const (
	// CancelTypeUser indicates the order was cancelled by the user.
	CancelTypeUser = CancelType("USER")
	// CancelTypePositionLossCut indicates the order was cancelled by the position loss-cut system.
	CancelTypePositionLossCut = CancelType("POSITION_LOSSCUT")
	// CancelTypeCollateralLiquidation indicates the order was cancelled because the collateral
	// crypto assets were liquidated to cover a shortfall.
	CancelTypeCollateralLiquidation = CancelType("COLLATERAL_LIQUIDATION")
)

// Cancel types returned when the order status is CANCELED or EXPIRED.
const (
	// CancelTypeInsufficientBalance indicates the order was cancelled for an insufficient balance.
	CancelTypeInsufficientBalance = CancelType("INSUFFICIENT_BALANCE")
	// CancelTypeInsufficientMargin indicates the order was cancelled for an insufficient margin.
	CancelTypeInsufficientMargin = CancelType("INSUFFICIENT_MARGIN")
	// CancelTypeAccountLossCut indicates the order was cancelled by the account loss-cut system.
	CancelTypeAccountLossCut = CancelType("ACCOUNT_LOSSCUT")
	// CancelTypeMarginCall indicates the order was cancelled because of a margin call.
	CancelTypeMarginCall = CancelType("MARGIN_CALL")
	// CancelTypeMarginCallLossCut indicates the order was cancelled by the margin call loss-cut.
	CancelTypeMarginCallLossCut = CancelType("MARGIN_CALL_LOSSCUT")
	// CancelTypeExpiredFAK indicates the unfilled size of a FAK order expired.
	CancelTypeExpiredFAK = CancelType("EXPIRED_FAK")
	// CancelTypeExpiredFOK indicates a FOK order expired because it could not be filled in full.
	CancelTypeExpiredFOK = CancelType("EXPIRED_FOK")
	// CancelTypeExpiredSOK indicates a SOK (post-only) order expired because it would not be a maker.
	CancelTypeExpiredSOK = CancelType("EXPIRED_SOK")
	// CancelTypeExpiredSelfTrade indicates the order expired to prevent a self-trade.
	CancelTypeExpiredSelfTrade = CancelType("EXPIRED_SELFTRADE")
	// CancelTypeClosedOrder is the CLOSED_ORDER cancel type. It is returned only by the
	// orderEvents WebSocket channel.
	CancelTypeClosedOrder = CancelType("CLOSED_ORDER")
)

// Cancel types returned by the orderEvents WebSocket channel when the order status is ORDERED.
const (
	// CancelTypeSOKTaker is the SOK_TAKER cancel type, related to SOK (post-only) orders.
	CancelTypeSOKTaker = CancelType("SOK_TAKER")
	// CancelTypePriceLimit is the PRICE_LIMIT cancel type.
	CancelTypePriceLimit = CancelType("PRICE_LIMIT")
)
