package http

import (
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	reporthttp "github.com/benditandayusaputra/tepati/api/internal/report/adapter/http"
)

type jastiperReportView struct {
	Timezone string                `json:"timezone"`
	Period   reporthttp.PeriodView `json:"period"`
	Totals   jastipFiguresView     `json:"totals"`
	Sessions []sessionReportView   `json:"sessions"`
}

type jastipFiguresView struct {
	Orders          int64 `json:"orders"`
	RunningOrders   int64 `json:"running_orders"`
	CompletedOrders int64 `json:"completed_orders"`
	CancelledOrders int64 `json:"cancelled_orders"`
	ExpiredOrders   int64 `json:"expired_orders"`
	DefaultedOrders int64 `json:"defaulted_orders"`
	GoodsAmount     int64 `json:"goods_amount"`
	FeeAmount       int64 `json:"fee_amount"`
	ShippingAmount  int64 `json:"shipping_amount"`
	RefundAmount    int64 `json:"refund_amount"`
	Compensation    int64 `json:"compensation_amount"`
}

type sessionReportView struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	Title  string `json:"title"`
	Status string `json:"status"`
	jastipFiguresView
}

type buyerReportView struct {
	Timezone  string                 `json:"timezone"`
	Period    reporthttp.PeriodView  `json:"period"`
	Totals    buyerTotalsView        `json:"totals"`
	Jastipers []jastiperSpendingView `json:"jastipers"`
	Months    []monthSpendingView    `json:"months"`
}

type spendingFiguresView struct {
	PaidAmount     int64 `json:"paid_amount"`
	RefundedAmount int64 `json:"refunded_amount"`
	SpentAmount    int64 `json:"spent_amount"`
}

type buyerTotalsView struct {
	spendingFiguresView
	HeldAmount int64 `json:"held_amount"`
}

type jastiperSpendingView struct {
	JastiperOrgID string `json:"jastiper_org_id"`
	JastiperName  string `json:"jastiper_name"`
	spendingFiguresView
	HeldAmount int64 `json:"held_amount"`
}

type monthSpendingView struct {
	Month string `json:"month"`
	spendingFiguresView
}

func jastipFiguresViewOf(figures usecase.JastipFigures) jastipFiguresView {
	return jastipFiguresView{
		Orders: figures.Orders, RunningOrders: figures.Running, CompletedOrders: figures.Completed,
		CancelledOrders: figures.Cancelled, ExpiredOrders: figures.Expired, DefaultedOrders: figures.Defaulted,
		GoodsAmount: figures.Goods, FeeAmount: figures.Fee, ShippingAmount: figures.Shipping, RefundAmount: figures.Refunds,
		Compensation: figures.Compensation,
	}
}

func jastiperReportViewOf(report usecase.JastiperReport) jastiperReportView {
	view := jastiperReportView{
		Timezone: report.Zone.String(), Period: reporthttp.PeriodViewOf(report.Period),
		Totals: jastipFiguresViewOf(report.Totals), Sessions: make([]sessionReportView, 0, len(report.Sessions)),
	}
	for _, session := range report.Sessions {
		view.Sessions = append(view.Sessions, sessionReportView{
			ID: session.ID.String(), Code: session.Code, Title: session.Title, Status: session.Status,
			jastipFiguresView: jastipFiguresViewOf(session.JastipFigures),
		})
	}
	return view
}

func spendingFiguresViewOf(figures usecase.SpendingFigures) spendingFiguresView {
	return spendingFiguresView{PaidAmount: figures.Paid, RefundedAmount: figures.Refunded, SpentAmount: figures.Spent()}
}

func buyerReportViewOf(report usecase.BuyerReport) buyerReportView {
	view := buyerReportView{
		Timezone: report.Zone.String(), Period: reporthttp.PeriodViewOf(report.Period),
		Totals:    buyerTotalsView{spendingFiguresView: spendingFiguresViewOf(report.Totals), HeldAmount: report.Held},
		Jastipers: make([]jastiperSpendingView, 0, len(report.Jastipers)),
		Months:    make([]monthSpendingView, 0, len(report.Months)),
	}
	for _, jastiper := range report.Jastipers {
		view.Jastipers = append(view.Jastipers, jastiperSpendingView{
			JastiperOrgID: jastiper.JastiperID.String(), JastiperName: jastiper.JastiperName,
			spendingFiguresView: spendingFiguresViewOf(jastiper.SpendingFigures), HeldAmount: jastiper.Held,
		})
	}
	for _, month := range report.Months {
		view.Months = append(view.Months, monthSpendingView{Month: month.Month, spendingFiguresView: spendingFiguresViewOf(month.SpendingFigures)})
	}
	return view
}
