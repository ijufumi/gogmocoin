package consts

// MarginCallStatus is the margin call status of the account.
type MarginCallStatus string

const (
	// MarginCallStatusNormal indicates there is no margin call.
	MarginCallStatusNormal = MarginCallStatus("NORMAL")
	// MarginCallStatusMarginCall indicates the account is under a margin call.
	MarginCallStatusMarginCall = MarginCallStatus("MARGIN_CALL")
	// MarginCallStatusLossCut indicates the account is being loss-cut.
	MarginCallStatusLossCut = MarginCallStatus("LOSSCUT")
)
