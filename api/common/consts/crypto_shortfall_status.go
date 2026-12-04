package consts

// CryptoShortfallStatus is the shortfall status of the crypto assets pledged as collateral.
type CryptoShortfallStatus string

const (
	// CryptoShortfallStatusNormal indicates there is no shortfall.
	CryptoShortfallStatusNormal = CryptoShortfallStatus("NORMAL")
	// CryptoShortfallStatusShortfall indicates the collateral crypto assets are in shortfall.
	CryptoShortfallStatusShortfall = CryptoShortfallStatus("SHORTFALL")
	// CryptoShortfallStatusLiquidation indicates the collateral crypto assets are being liquidated.
	CryptoShortfallStatusLiquidation = CryptoShortfallStatus("LIQUIDATION")
)
