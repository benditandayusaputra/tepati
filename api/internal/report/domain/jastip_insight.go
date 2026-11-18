package domain

import "time"

const (
	closingSoonWindow = 24 * time.Hour
	refundAlertWindow = 12 * time.Hour
	lowFillPercent    = 50
	wholePercent      = 100
)

type SessionProgress struct {
	ID, Code, Title, Status                       string
	IsOpen                                        bool
	OrderDeadline                                 time.Time
	OrderQuota, Orders, UnitsOrdered, UnitsBought int64
}

func (s SessionProgress) isClosingWithLowFill(now time.Time) bool {
	untilDeadline := s.OrderDeadline.Sub(now)
	return s.IsOpen && untilDeadline > 0 && untilDeadline < closingSoonWindow && s.Orders*wholePercent < s.OrderQuota*lowFillPercent
}

type RefundDue struct {
	OrderID, Number, BuyerName string
	Amount                     int64
	DueAt                      time.Time
}

func JastiperInsights(sessions []SessionProgress, refunds []RefundDue, now time.Time) []Insight {
	insights := []Insight{}
	for _, session := range sessions {
		if session.isClosingWithLowFill(now) {
			insights = append(insights, sessionInsight(session))
		}
	}
	for _, refund := range refunds {
		if refund.DueAt.Sub(now) < refundAlertWindow {
			insights = append(insights, refundInsight(refund))
		}
	}
	return insights
}

func sessionInsight(session SessionProgress) Insight {
	deadline := session.OrderDeadline
	return Insight{
		Code: CodeSessionClosing, Level: LevelLow, SubjectID: session.ID, SubjectName: session.Title,
		Number: session.Code, Units: session.Orders, DueAt: &deadline,
	}
}

func refundInsight(refund RefundDue) Insight {
	dueAt := refund.DueAt
	return Insight{
		Code: CodeRefundDue, Level: LevelHigh, SubjectID: refund.OrderID, PartnerName: refund.BuyerName,
		Number: refund.Number, Amount: refund.Amount, DueAt: &dueAt,
	}
}
