package domain

import "time"

const (
	RunwaySampleDays = 14
	runwayAlertDays  = 3
)

type Batch struct {
	ID, PartnershipID, ProductID, ProductName, PartnerName string
	Remaining                                              int64
	IsExpired, IsNearExpiry, ExpiresWhileClosed            bool
	DaysToExpiry                                           int64
}

type Runway struct {
	PartnershipID, ProductID, ProductName, PartnerName string
	Remaining, RecentlySold, AgeDays                   int64
	IsEnding                                           bool
}

func (r Runway) sampleDays() int64 {
	return min(max(r.AgeDays, 1), RunwaySampleDays)
}

func (r Runway) isRunningOut() bool {
	return !r.IsEnding && r.RecentlySold > 0 && r.Remaining*r.sampleDays() < runwayAlertDays*r.RecentlySold
}

func (r Runway) coverDays() int64 {
	return r.Remaining * r.sampleDays() / r.RecentlySold
}

func (r Runway) leavesUnsold(units, sellableDays int64) bool {
	return units*r.sampleDays() > r.RecentlySold*sellableDays
}

func runwayKey(partnershipID, productID string) string {
	return partnershipID + "/" + productID
}

func ExpiresWhileClosed(expiresOn, closesOn, reopensOn time.Time) bool {
	return !expiresOn.Before(closesOn) && expiresOn.Before(reopensOn)
}

func StockInsights(batches []Batch, runways []Runway) []Insight {
	byKey := make(map[string]Runway, len(runways))
	for _, runway := range runways {
		byKey[runwayKey(runway.PartnershipID, runway.ProductID)] = runway
	}
	insights := []Insight{}
	for _, batch := range batches {
		if insight, found := batchInsight(batch, byKey[runwayKey(batch.PartnershipID, batch.ProductID)]); found {
			insights = append(insights, insight)
		}
	}
	for _, runway := range runways {
		if runway.isRunningOut() {
			insights = append(insights, runwayInsight(runway))
		}
	}
	return insights
}

func batchInsight(batch Batch, runway Runway) (Insight, bool) {
	insight := Insight{
		Level: LevelHigh, SubjectID: batch.ID, PartnershipID: batch.PartnershipID, SubjectName: batch.ProductName,
		PartnerName: batch.PartnerName, Units: batch.Remaining, Days: batch.DaysToExpiry,
	}
	switch {
	case batch.IsExpired:
		insight.Code, insight.Days = CodeExpired, -batch.DaysToExpiry
	case batch.ExpiresWhileClosed:
		insight.Code = CodeExpiresWhileClosed
	case batch.IsNearExpiry:
		insight.Code = CodeNearExpiry
		if !runway.leavesUnsold(batch.Remaining, batch.DaysToExpiry+1) {
			insight.Level = LevelMedium
		}
	default:
		return Insight{}, false
	}
	return insight, true
}

func runwayInsight(runway Runway) Insight {
	return Insight{
		Code: CodeRunningOut, Level: LevelMedium, SubjectID: runway.ProductID, PartnershipID: runway.PartnershipID,
		SubjectName: runway.ProductName, PartnerName: runway.PartnerName, Units: runway.Remaining, Days: runway.coverDays(),
	}
}
