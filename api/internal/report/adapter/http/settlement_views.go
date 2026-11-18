package http

import (
	"github.com/benditandayusaputra/tepati/api/internal/report/domain"
	"github.com/benditandayusaputra/tepati/api/internal/report/usecase"
	settlementdomain "github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
)

var reportStatuses = []string{
	settlementdomain.StatusIssued, settlementdomain.StatusPartiallyPaid,
	settlementdomain.StatusPaid, settlementdomain.StatusDisputed,
}

type settlementReportView struct {
	Timezone string                   `json:"timezone"`
	Period   PeriodView               `json:"period"`
	AsOf     string                   `json:"as_of"`
	Totals   settlementFiguresView    `json:"totals"`
	Statuses []statusFiguresView      `json:"statuses"`
	Overdue  settlementFiguresView    `json:"overdue"`
	Partners []partnerSettlementsView `json:"partners"`
	Aging    []agingBucketView        `json:"aging"`
}

type settlementFiguresView struct {
	Count              int   `json:"count"`
	AmountDue          int64 `json:"amount_due"`
	PaidAmount         int64 `json:"paid_amount"`
	UnpaidAmount       int64 `json:"unpaid_amount"`
	CompensationAmount int64 `json:"compensation_amount"`
}

type statusFiguresView struct {
	Status string `json:"status"`
	settlementFiguresView
}

type partnerSettlementsView struct {
	PartnerOrgID string `json:"partner_org_id"`
	PartnerName  string `json:"partner_name"`
	settlementFiguresView
	OverdueAmount int64 `json:"overdue_amount"`
}

type agingBucketView struct {
	Bucket string `json:"bucket"`
	Count  int    `json:"count"`
	Amount int64  `json:"amount"`
}

type disputeReportView struct {
	Timezone               string             `json:"timezone"`
	Period                 PeriodView         `json:"period"`
	Opened                 int64              `json:"opened"`
	Resolved               int64              `json:"resolved"`
	Running                int64              `json:"running"`
	AverageResolutionHours *int64             `json:"average_resolution_hours"`
	Outcomes               []disputeCountView `json:"outcomes"`
}

type disputeCountView struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

func settlementFiguresViewOf(figures domain.SettlementFigures) settlementFiguresView {
	return settlementFiguresView{
		Count: figures.Count, AmountDue: figures.AmountDue, PaidAmount: figures.Paid,
		UnpaidAmount: figures.Unpaid(), CompensationAmount: figures.Compensation,
	}
}

func settlementReportViewOf(report usecase.SettlementReport) settlementReportView {
	view := settlementReportView{
		Timezone: report.Zone.String(), Period: PeriodViewOf(report.Period), AsOf: report.AsOf.Format(dateLayout),
		Totals: settlementFiguresViewOf(report.Totals), Overdue: settlementFiguresViewOf(report.Overdue),
		Statuses: make([]statusFiguresView, 0, len(reportStatuses)),
		Partners: make([]partnerSettlementsView, 0, len(report.Partners)),
		Aging:    make([]agingBucketView, 0, len(report.Aging)),
	}
	for _, status := range reportStatuses {
		view.Statuses = append(view.Statuses, statusFiguresView{Status: status, settlementFiguresView: settlementFiguresViewOf(report.ByStatus[status])})
	}
	for _, partner := range report.Partners {
		view.Partners = append(view.Partners, partnerSettlementsView{
			PartnerOrgID: partner.PartnerID, PartnerName: partner.PartnerName,
			settlementFiguresView: settlementFiguresViewOf(partner.SettlementFigures), OverdueAmount: partner.Overdue,
		})
	}
	for _, bucket := range report.Aging {
		view.Aging = append(view.Aging, agingBucketView{Bucket: bucket.Bucket, Count: bucket.Count, Amount: bucket.Amount})
	}
	return view
}

func disputeReportViewOf(report usecase.DisputeReport) disputeReportView {
	view := disputeReportView{
		Timezone: report.Zone.String(), Period: PeriodViewOf(report.Period), Opened: report.Opened,
		Resolved: report.Resolved, Running: report.Running, AverageResolutionHours: report.AverageHours,
		Outcomes: make([]disputeCountView, 0, len(report.Outcomes)),
	}
	for _, outcome := range report.Outcomes {
		view.Outcomes = append(view.Outcomes, disputeCountView{Status: outcome.Status, Count: outcome.Count})
	}
	return view
}
