package domain

import (
	"fmt"
	"math"
	"strings"
)

const (
	DefaultReachKm        = 25
	MinResultsBeforeWider = 5
	PageSize              = 20
	distanceWeight        = 40
	openNeedPoints        = 30
	acceptedCategoryPts   = 20
	targetKindPoints      = 10
	noTargetKindPoints    = 5
	reputationWeight      = 10
	newStoreReputation    = 5
	activeRecentlyPoints  = 10
	activeMonthPoints     = 5
	recentDays            = 14
	monthDays             = 30
	veryGoodThreshold     = 75
	goodThreshold         = 50
	metersPerKm           = 1000
)

var radiusSteps = []int{2, 5, 10, 25}

func WiderRadius(km int) (int, bool) {
	if km <= 0 {
		return 0, false
	}
	for _, step := range radiusSteps {
		if step > km {
			return step, true
		}
	}
	return 0, km > 0
}

func IsKnownRadius(km int) bool {
	if km == 0 {
		return true
	}
	for _, step := range radiusSteps {
		if step == km {
			return true
		}
	}
	return false
}

type MatchInput struct {
	DistanceKm        *float64
	ReachKm           int
	HasOpenNeed       bool
	AcceptsCategory   bool
	HasTargetKinds    bool
	IsTargetKind      bool
	PaymentTimeliness *float64
	DaysSinceActive   int
}

type Match struct {
	Score   int
	Label   string
	Reasons []string
}

func Score(input MatchInput) Match {
	reasons := []string{}
	distance := distancePoints(input)
	if input.DistanceKm != nil {
		reasons = append(reasons, "Jarak "+FormatKm(*input.DistanceKm))
	}
	category := categoryPoints(input)
	if category > 0 {
		reasons = append(reasons, "Menerima kategori produk Anda")
	}
	kind := kindPoints(input)
	if input.IsTargetKind {
		reasons = append(reasons, "Jenis toko yang Anda incar")
	}
	activity := activityPoints(input.DaysSinceActive)
	if activity == activeRecentlyPoints {
		reasons = append(reasons, "Aktif dua minggu terakhir")
	}
	total := distance + category + kind + reputationPoints(input.PaymentTimeliness) + activity
	return Match{Score: total, Label: labelOf(total), Reasons: reasons}
}

func distancePoints(input MatchInput) int {
	if input.DistanceKm == nil {
		return 0
	}
	reach := float64(input.ReachKm)
	if reach <= 0 {
		reach = DefaultReachKm
	}
	return int(math.Round(distanceWeight * math.Max(0, 1-*input.DistanceKm/reach)))
}

func categoryPoints(input MatchInput) int {
	switch {
	case input.HasOpenNeed:
		return openNeedPoints
	case input.AcceptsCategory:
		return acceptedCategoryPts
	}
	return 0
}

func kindPoints(input MatchInput) int {
	switch {
	case !input.HasTargetKinds:
		return noTargetKindPoints
	case input.IsTargetKind:
		return targetKindPoints
	}
	return 0
}

func reputationPoints(timeliness *float64) int {
	if timeliness == nil {
		return newStoreReputation
	}
	return int(math.Round(*timeliness * reputationWeight))
}

func activityPoints(days int) int {
	switch {
	case days <= recentDays:
		return activeRecentlyPoints
	case days <= monthDays:
		return activeMonthPoints
	}
	return 0
}

func labelOf(score int) string {
	switch {
	case score >= veryGoodThreshold:
		return "Sangat cocok"
	case score >= goodThreshold:
		return "Cocok"
	}
	return ""
}

func FormatKm(km float64) string {
	return strings.Replace(fmt.Sprintf("%.1f km", km), ".", ",", 1)
}

func KmOf(meters float64) float64 {
	return meters / metersPerKm
}

func MetersOf(km int) float64 {
	return float64(km * metersPerKm)
}
