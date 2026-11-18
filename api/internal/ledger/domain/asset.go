package domain

import (
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	MethodStraightLine = "STRAIGHT_LINE"
	MethodDeclining    = "DECLINING_BALANCE"

	monthsPerYear             = 12
	decliningRateNumerator    = 2
	DefaultCapitalizationRule = 500_000
)

var (
	ErrBelowCapitalization = kernel.Invalid("cost", "BELOW_CAPITALIZATION")
	ErrDecliningNeedsYears = kernel.Invalid("useful_months", "DECLINING_NEEDS_WHOLE_YEARS")
	ErrInvalidAsset        = kernel.Invalid("useful_months", "ASSET_INVALID")
	ErrAssetBeforeStart    = kernel.Invalid("acquired_on", "ASSET_BEFORE_START")
	ErrDisposalDate        = kernel.Invalid("disposed_on", "DISPOSAL_DATE_INVALID")
)

type Asset struct {
	Account      string
	Cost         int64
	Residual     int64
	UsefulMonths int
	Method       string
	AcquiredOn   time.Time
}

func ValidateAsset(asset Asset, capitalizationThreshold int64) error {
	if asset.Cost < capitalizationThreshold {
		return ErrBelowCapitalization
	}
	if asset.Residual < 0 || asset.Residual >= asset.Cost || (asset.Account != Land && asset.UsefulMonths <= 0) {
		return ErrInvalidAsset
	}
	if asset.Method == MethodDeclining && asset.UsefulMonths%monthsPerYear != 0 {
		return ErrDecliningNeedsYears
	}
	return nil
}

func (a Asset) isDepreciable() bool {
	return a.Account != Land && a.UsefulMonths > 0
}

func (a Asset) base() int64 {
	return a.Cost - a.Residual
}

func (a Asset) MonthIndex(month time.Time) int {
	acquired := a.AcquiredOn
	return (month.Year()-acquired.Year())*monthsPerYear + int(month.Month()-acquired.Month()) + 1
}

func (a Asset) Charge(month time.Time) int64 {
	k := a.MonthIndex(month)
	if !a.isDepreciable() || k < 1 || k > a.UsefulMonths {
		return 0
	}
	if a.Method == MethodDeclining {
		return a.decliningCharge(k)
	}
	return cumulativeShare(a.base(), int64(k), int64(a.UsefulMonths)) - cumulativeShare(a.base(), int64(k-1), int64(a.UsefulMonths))
}

func cumulativeShare(total, part, whole int64) int64 {
	return kernel.RoundHalfUp(total*part, whole)
}

func (a Asset) decliningCharge(k int) int64 {
	year := (k-1)/monthsPerYear + 1
	monthInYear := int64((k-1)%monthsPerYear + 1)
	yearly := a.decliningYear(year)
	return cumulativeShare(yearly, monthInYear, monthsPerYear) - cumulativeShare(yearly, monthInYear-1, monthsPerYear)
}

func (a Asset) decliningYear(year int) int64 {
	years := int64(a.UsefulMonths / monthsPerYear)
	bookValue := a.Cost
	for current := 1; current < year; current++ {
		bookValue -= kernel.RoundHalfUp(bookValue*decliningRateNumerator, years)
	}
	if int64(year) == years {
		return bookValue - a.Residual
	}
	return kernel.RoundHalfUp(bookValue*decliningRateNumerator, years)
}

func (a Asset) AccumulatedThrough(month time.Time) int64 {
	var total int64
	for current := monthStart(a.AcquiredOn); !current.After(month); current = current.AddDate(0, 1, 0) {
		total += a.Charge(current)
	}
	return total
}

func monthStart(at time.Time) time.Time {
	return time.Date(at.Year(), at.Month(), 1, 0, 0, 0, 0, at.Location())
}

type Disposal struct {
	Proceeds    int64
	Accumulated int64
}

func DisposalJournal(asset Asset, disposal Disposal, proceedsAccount string) *Builder {
	journal := NewBuilder().
		Debit(proceedsAccount, disposal.Proceeds, "").
		Debit(AccumDepreciation, disposal.Accumulated, "").
		Credit(asset.Account, asset.Cost, "")
	gain := disposal.Proceeds - (asset.Cost - disposal.Accumulated)
	return journal.Credit(DisposalGainLoss, gain, "")
}
