package http

import (
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/report/domain"
)

const dateLayout = "2006-01-02"

type InsightView struct {
	Code          string     `json:"code"`
	Level         string     `json:"level"`
	SubjectID     string     `json:"subject_id"`
	PartnershipID *string    `json:"partnership_id"`
	SubjectName   string     `json:"subject_name"`
	PartnerName   string     `json:"partner_name"`
	Number        string     `json:"number"`
	Units         int64      `json:"units"`
	Days          int64      `json:"days"`
	Amount        int64      `json:"amount"`
	DueAt         *time.Time `json:"due_at"`
}

func InsightViewsOf(insights []domain.Insight) []InsightView {
	views := make([]InsightView, 0, len(insights))
	for _, insight := range insights {
		view := InsightView{
			Code: insight.Code, Level: insight.Level, SubjectID: insight.SubjectID, SubjectName: insight.SubjectName,
			PartnerName: insight.PartnerName, Number: insight.Number, Units: insight.Units, Days: insight.Days,
			Amount: insight.Amount, DueAt: insight.DueAt,
		}
		if insight.PartnershipID != "" {
			partnershipID := insight.PartnershipID
			view.PartnershipID = &partnershipID
		}
		views = append(views, view)
	}
	return views
}

type PeriodView struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func PeriodViewOf(period domain.Period) PeriodView {
	return PeriodView{From: period.From.Format(dateLayout), To: period.To.Format(dateLayout)}
}
