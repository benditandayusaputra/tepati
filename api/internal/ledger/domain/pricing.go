package domain

import "github.com/benditandayusaputra/tepati/api/internal/kernel"

const (
	bps                    = kernel.BPSDenominator
	DefaultTargetMarginBPS = 2500
	MaxTargetMarginBPS     = 8000
	smallPriceLimit        = 10_000
	smallPriceStep         = 50
	largePriceStep         = 500

	individualThreshold = 500_000_000
	finalTaxPerMille    = 5
	perMille            = 1000

	ModelCommission = "COMMISSION"
	ModelDeposit    = "FIXED_DEPOSIT"

	WarningNone   = ""
	WarningLoss   = "LOSS"
	WarningMargin = "LOW_MARGIN"
)

var ErrMarginTooHigh = kernel.Invalid("target_margin_bps", "MARGIN_TOO_HIGH")

func SuggestedPrice(unitCost int64, commissionBPS, marginBPS int) (int64, error) {
	denominator := int64(bps - commissionBPS - marginBPS)
	if denominator <= 0 || marginBPS < 0 || marginBPS > MaxTargetMarginBPS {
		return 0, ErrMarginTooHigh
	}
	numerator := unitCost * bps
	step := int64(largePriceStep)
	if numerator < smallPriceLimit*denominator {
		step = smallPriceStep
	}
	return ceilDiv(numerator, denominator*step) * step, nil
}

func ceilDiv(numerator, denominator int64) int64 {
	return (numerator + denominator - 1) / denominator
}

type PriceCheck struct {
	Model         string
	Price         int64
	CommissionBPS int
	UnitCost      int64
	TargetBPS     int
}

type PriceWarning struct {
	Kind        string
	LossPerUnit int64
	MarginBPS   int64
}

func CheckPrice(check PriceCheck) PriceWarning {
	if check.UnitCost <= 0 || check.Price <= 0 {
		return PriceWarning{Kind: WarningNone}
	}
	share := check.Price
	if check.Model == ModelCommission {
		share = check.Price - kernel.CommissionOf(check.Price, check.CommissionBPS)
	}
	margin := roundSigned((share-check.UnitCost)*bps, check.Price)
	switch {
	case share < check.UnitCost:
		return PriceWarning{Kind: WarningLoss, LossPerUnit: check.UnitCost - share, MarginBPS: margin}
	case margin < int64(check.TargetBPS):
		return PriceWarning{Kind: WarningMargin, MarginBPS: margin}
	}
	return PriceWarning{Kind: WarningNone, MarginBPS: margin}
}

func roundSigned(numerator, denominator int64) int64 {
	if numerator < 0 {
		return -kernel.RoundHalfUp(-numerator, denominator)
	}
	return kernel.RoundHalfUp(numerator, denominator)
}

func IndividualTaxBase(revenueBefore, revenueThisMonth int64) int64 {
	taxedThrough := max(0, revenueBefore+revenueThisMonth-individualThreshold)
	taxedBefore := max(0, revenueBefore-individualThreshold)
	return taxedThrough - taxedBefore
}

func FinalTaxIndividual(revenueBefore, revenueThisMonth int64) int64 {
	return FinalTaxEntity(IndividualTaxBase(revenueBefore, revenueThisMonth))
}

func FinalTaxEntity(revenueThisMonth int64) int64 {
	return kernel.RoundHalfUp(revenueThisMonth*finalTaxPerMille, perMille)
}

func ConfirmedRatioPerMille(confirmedRevenue, totalRevenue int64) int64 {
	if totalRevenue <= 0 {
		return 0
	}
	return kernel.RoundHalfUp(confirmedRevenue*perMille, totalRevenue)
}
