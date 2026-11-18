package domain

import (
	"strings"
	"unicode/utf8"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	CheckMonthEnded       = "MONTH_ENDED"
	CheckDepreciation     = "DEPRECIATION_POSTED"
	CheckNoNegativeStock  = "NO_NEGATIVE_STOCK"
	CheckTrialBalanced    = "TRIAL_BALANCED"
	CheckNoGoodsInTransit = "NO_GOODS_IN_TRANSIT"
	CheckNoOpenDisputes   = "NO_OPEN_DISPUTES"
	minReopenReason       = 3
	maxReopenReason       = 500
)

var ErrReasonLength = kernel.Invalid("reason", "REASON_LENGTH")

type ClosingFacts struct {
	HasMonthEnded, IsDepreciationDone, IsTrialBalanced bool
	NegativeProducts                                   []string
	GoodsInTransit, OpenDisputes                       int64
}

type ClosingCheck struct {
	Code                 string
	IsPassed, IsBlocking bool
	Count                int64
	Names                []string
}

func ChecklistOf(facts ClosingFacts) []ClosingCheck {
	names := append([]string{}, facts.NegativeProducts...)
	return []ClosingCheck{
		blocking(CheckMonthEnded, facts.HasMonthEnded),
		blocking(CheckDepreciation, facts.IsDepreciationDone),
		{Code: CheckNoNegativeStock, IsPassed: len(names) == 0, IsBlocking: true, Count: int64(len(names)), Names: names},
		blocking(CheckTrialBalanced, facts.IsTrialBalanced),
		warning(CheckNoGoodsInTransit, facts.GoodsInTransit),
		warning(CheckNoOpenDisputes, facts.OpenDisputes),
	}
}

func blocking(code string, isPassed bool) ClosingCheck {
	return ClosingCheck{Code: code, IsPassed: isPassed, IsBlocking: true, Names: []string{}}
}

func warning(code string, count int64) ClosingCheck {
	return ClosingCheck{Code: code, IsPassed: count == 0, Count: count, Names: []string{}}
}

func CanClose(checks []ClosingCheck) bool {
	for _, check := range checks {
		if check.IsBlocking && !check.IsPassed {
			return false
		}
	}
	return true
}

func ReopenReason(raw string) (string, error) {
	reason := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(reason)
	if length < minReopenReason || length > maxReopenReason {
		return "", ErrReasonLength
	}
	return reason, nil
}
