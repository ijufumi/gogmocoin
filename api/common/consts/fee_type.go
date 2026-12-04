package consts

// FeeType is the kind of a fee or fee refund in the exchange fee history.
type FeeType string

const (
	// FeeTypeLeverageFee is the leverage fee charged for holding exchange leveraged positions.
	FeeTypeLeverageFee = FeeType("LEVERAGE_FEE")
	// FeeTypeSpotFeeRefund is the refund of fractional spot trading fees.
	FeeTypeSpotFeeRefund = FeeType("SPOT_FEE_REFUND")
	// FeeTypeLeverageFeeRefund is the refund of fractional leveraged trading fees.
	FeeTypeLeverageFeeRefund = FeeType("LEVERAGE_FEE_REFUND")
)
