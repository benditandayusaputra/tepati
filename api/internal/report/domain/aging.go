package domain

const DueSoonDays = 3

type CountAmount struct {
	Count  int
	Amount int64
}

func (c CountAmount) add(amount int64) CountAmount {
	return CountAmount{Count: c.Count + 1, Amount: c.Amount + amount}
}

type Aging struct{ Unpaid, Overdue, DueSoon CountAmount }

type OpenSettlement struct {
	ID, Number, PartnershipID, PartnerName string
	Unpaid                                 int64
	IsOverdue, IsDisputed                  bool
	DaysToDue                              int64
}

func (s OpenSettlement) isOverdueUndisputed() bool {
	return s.IsOverdue && !s.IsDisputed
}

func (s OpenSettlement) isDueSoon() bool {
	return !s.IsOverdue && !s.IsDisputed && s.DaysToDue <= DueSoonDays
}

func AgeSettlements(settlements []OpenSettlement) Aging {
	aging := Aging{}
	for _, settlement := range settlements {
		aging.Unpaid = aging.Unpaid.add(settlement.Unpaid)
		if settlement.isOverdueUndisputed() {
			aging.Overdue = aging.Overdue.add(settlement.Unpaid)
		}
		if settlement.isDueSoon() {
			aging.DueSoon = aging.DueSoon.add(settlement.Unpaid)
		}
	}
	return aging
}

func SettlementInsights(settlements []OpenSettlement) []Insight {
	insights := []Insight{}
	for _, settlement := range settlements {
		if !settlement.isOverdueUndisputed() {
			continue
		}
		insights = append(insights, Insight{
			Code: CodeSettlementOverdue, Level: LevelHigh, SubjectID: settlement.ID, PartnershipID: settlement.PartnershipID,
			PartnerName: settlement.PartnerName, Number: settlement.Number, Days: -settlement.DaysToDue, Amount: settlement.Unpaid,
		})
	}
	return insights
}
