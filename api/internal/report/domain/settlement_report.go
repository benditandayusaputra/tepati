package domain

import (
	"cmp"
	"maps"
	"slices"
)

const (
	AgingNotDue    = "NOT_DUE"
	AgingWeek      = "DAYS_1_7"
	AgingMonth     = "DAYS_8_30"
	AgingOlder     = "OVER_30"
	AgingDisputed  = "DISPUTED"
	agingWeekDays  = 7
	agingMonthDays = 30
)

var agingOrder = []string{AgingNotDue, AgingWeek, AgingMonth, AgingOlder, AgingDisputed}

type SettlementFigures struct {
	Count                         int
	AmountDue, Paid, Compensation int64
}

func (f SettlementFigures) Unpaid() int64 {
	return f.AmountDue - f.Paid
}

func (f SettlementFigures) plus(s IssuedSettlement) SettlementFigures {
	return SettlementFigures{
		Count: f.Count + 1, AmountDue: f.AmountDue + s.AmountDue, Paid: f.Paid + s.Paid,
		Compensation: f.Compensation + s.Compensation,
	}
}

type IssuedSettlement struct {
	PartnerID, PartnerName, Status string
	AmountDue, Paid, Compensation  int64
	IsOverdue, IsDisputed          bool
}

func (s IssuedSettlement) isOverdueUndisputed() bool {
	return s.IsOverdue && !s.IsDisputed
}

type PartnerSettlements struct {
	PartnerID, PartnerName string
	SettlementFigures
	Overdue int64
}

type SettlementSummary struct {
	Totals   SettlementFigures
	ByStatus map[string]SettlementFigures
	Overdue  SettlementFigures
	Partners []PartnerSettlements
}

type AgingBucket struct {
	Bucket string
	CountAmount
}

func SummarizeSettlements(settlements []IssuedSettlement) SettlementSummary {
	summary := SettlementSummary{ByStatus: map[string]SettlementFigures{}}
	partners := map[string]PartnerSettlements{}
	for _, settlement := range settlements {
		summary.Totals = summary.Totals.plus(settlement)
		summary.ByStatus[settlement.Status] = summary.ByStatus[settlement.Status].plus(settlement)
		partner := partners[settlement.PartnerID]
		partner.PartnerID, partner.PartnerName = settlement.PartnerID, settlement.PartnerName
		partner.SettlementFigures = partner.plus(settlement)
		if settlement.isOverdueUndisputed() {
			summary.Overdue = summary.Overdue.plus(settlement)
			partner.Overdue += settlement.AmountDue - settlement.Paid
		}
		partners[settlement.PartnerID] = partner
	}
	summary.Partners = slices.SortedStableFunc(maps.Values(partners), func(a, b PartnerSettlements) int {
		return cmp.Or(cmp.Compare(b.Unpaid(), a.Unpaid()), cmp.Compare(a.PartnerName, b.PartnerName))
	})
	return summary
}

func AgeBuckets(open []OpenSettlement) []AgingBucket {
	byBucket := map[string]CountAmount{}
	for _, settlement := range open {
		bucket := bucketOf(settlement)
		byBucket[bucket] = byBucket[bucket].add(settlement.Unpaid)
	}
	buckets := make([]AgingBucket, 0, len(agingOrder))
	for _, bucket := range agingOrder {
		buckets = append(buckets, AgingBucket{Bucket: bucket, CountAmount: byBucket[bucket]})
	}
	return buckets
}

func bucketOf(settlement OpenSettlement) string {
	daysLate := -settlement.DaysToDue
	switch {
	case settlement.IsDisputed:
		return AgingDisputed
	case daysLate <= 0:
		return AgingNotDue
	case daysLate <= agingWeekDays:
		return AgingWeek
	case daysLate <= agingMonthDays:
		return AgingMonth
	default:
		return AgingOlder
	}
}
