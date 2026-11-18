package http

import (
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	reporthttp "github.com/benditandayusaputra/tepati/api/internal/report/adapter/http"
	reportdomain "github.com/benditandayusaputra/tepati/api/internal/report/domain"
)

type jastiperSummaryView struct {
	Timezone      string                   `json:"timezone"`
	Period        reporthttp.PeriodView    `json:"period"`
	Tier          int                      `json:"tier"`
	TrustLimit    int64                    `json:"trust_limit"`
	TrustHeld     int64                    `json:"trust_held"`
	IsFrozen      bool                     `json:"is_frozen"`
	OrdersCount   int64                    `json:"orders_count"`
	MoneyReceived int64                    `json:"money_received"`
	FeeEarned     int64                    `json:"fee_earned"`
	Refunds       refundSummaryView        `json:"refunds"`
	Daily         []orderDayView           `json:"daily"`
	Sessions      []sessionProgressView    `json:"sessions"`
	Insights      []reporthttp.InsightView `json:"insights"`
}

type refundSummaryView struct {
	Count        int        `json:"count"`
	Amount       int64      `json:"amount"`
	OverdueCount int        `json:"overdue_count"`
	NextDueAt    *time.Time `json:"next_due_at"`
}

type orderDayView struct {
	Date   string `json:"date"`
	Orders int64  `json:"orders"`
	Amount int64  `json:"amount"`
}

type sessionProgressView struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	Status        string    `json:"status"`
	OrderDeadline time.Time `json:"order_deadline"`
	OrderQuota    int64     `json:"order_quota"`
	Orders        int64     `json:"orders"`
	UnitsOrdered  int64     `json:"units_ordered"`
	UnitsBought   int64     `json:"units_bought"`
}

type buyerSummaryView struct {
	Period      reporthttp.PeriodView `json:"period"`
	SpentAmount int64                 `json:"spent_amount"`
	Held        []heldView            `json:"held"`
	Orders      []runningOrderView    `json:"orders"`
}

type heldView struct {
	JastiperOrgID uuid.UUID `json:"jastiper_org_id"`
	JastiperName  string    `json:"jastiper_name"`
	Amount        int64     `json:"amount"`
}

type runningOrderView struct {
	ID            uuid.UUID  `json:"id"`
	Number        string     `json:"number"`
	Status        string     `json:"status"`
	SessionTitle  string     `json:"session_title"`
	JastiperName  string     `json:"jastiper_name"`
	EstimateTotal int64      `json:"estimate_total"`
	BillTotal     *int64     `json:"bill_total"`
	AgreedAt      time.Time  `json:"agreed_at"`
	BillIssuedAt  *time.Time `json:"bill_issued_at"`
	ShippedAt     *time.Time `json:"shipped_at"`
	ReceivedAt    *time.Time `json:"received_at"`
}

func jastiperSummaryViewOf(summary usecase.Summary) jastiperSummaryView {
	refunds := summary.Refunds
	return jastiperSummaryView{
		Timezone: summary.Zone.String(), Period: reporthttp.PeriodViewOf(summary.Period), Tier: summary.Tier,
		TrustLimit: summary.Limit, TrustHeld: summary.Held, IsFrozen: summary.IsFrozen, OrdersCount: summary.OrdersCount,
		MoneyReceived: summary.MoneyReceived, FeeEarned: summary.FeeEarned,
		Refunds: refundSummaryView{
			Count: refunds.Count, Amount: refunds.Amount, OverdueCount: refunds.OverdueCount, NextDueAt: refunds.NextDueAt,
		},
		Daily: orderDayViewsOf(summary.Daily), Sessions: sessionProgressViewsOf(summary.Sessions),
		Insights: reporthttp.InsightViewsOf(summary.Insights),
	}
}

func orderDayViewsOf(days []reportdomain.Day[usecase.OrderDay]) []orderDayView {
	views := make([]orderDayView, 0, len(days))
	for _, day := range days {
		views = append(views, orderDayView{Date: day.Date.Format(dateLayout), Orders: day.Value.Orders, Amount: day.Value.Amount})
	}
	return views
}

func sessionProgressViewsOf(sessions []reportdomain.SessionProgress) []sessionProgressView {
	views := make([]sessionProgressView, 0, len(sessions))
	for _, session := range sessions {
		views = append(views, sessionProgressView{
			ID: session.ID, Title: session.Title, Status: session.Status, OrderDeadline: session.OrderDeadline,
			OrderQuota: session.OrderQuota, Orders: session.Orders, UnitsOrdered: session.UnitsOrdered, UnitsBought: session.UnitsBought,
		})
	}
	return views
}

func buyerSummaryViewOf(summary usecase.BuyerSummary) buyerSummaryView {
	held := make([]heldView, 0, len(summary.Held))
	for _, funds := range summary.Held {
		held = append(held, heldView{JastiperOrgID: funds.JastiperID, JastiperName: funds.JastiperName, Amount: funds.Amount})
	}
	orders := make([]runningOrderView, 0, len(summary.Orders))
	for _, order := range summary.Orders {
		orders = append(orders, runningOrderView(order))
	}
	return buyerSummaryView{
		Period: reporthttp.PeriodViewOf(summary.Period), SpentAmount: summary.Spent, Held: held, Orders: orders,
	}
}
