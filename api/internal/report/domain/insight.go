package domain

import (
	"cmp"
	"slices"
	"time"
)

const (
	LevelHigh   = "HIGH"
	LevelMedium = "MEDIUM"
	LevelLow    = "LOW"

	CodeExpired            = "INS-01"
	CodeNearExpiry         = "INS-02"
	CodeRunningOut         = "INS-03"
	CodeSettlementOverdue  = "INS-06"
	CodeExpiresWhileClosed = "INS-16"
	CodeSessionClosing     = "INS-11"
	CodeRefundDue          = "INS-12"

	insightLimit = 6
)

var levelRank = map[string]int{LevelHigh: 0, LevelMedium: 1, LevelLow: 2}

type Insight struct {
	Code, Level, SubjectID, PartnershipID, SubjectName, PartnerName, Number string
	Units, Days, Amount                                                     int64
	DueAt                                                                   *time.Time
}

func Rank(insights []Insight) []Insight {
	ranked := append([]Insight{}, insights...)
	slices.SortStableFunc(ranked, func(a, b Insight) int {
		if byLevel := cmp.Compare(levelRank[a.Level], levelRank[b.Level]); byLevel != 0 {
			return byLevel
		}
		return cmp.Compare(b.Amount, a.Amount)
	})
	return ranked[:min(len(ranked), insightLimit)]
}
