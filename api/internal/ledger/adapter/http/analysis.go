package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

func (h *Handler) registerAnalysis(group fiber.Router) {
	group.Get("/cash-flow", h.cashFlow)
	group.Get("/aging", h.aging)
	group.Get("/notes", h.notes)
	group.Get("/summary", h.summary)
}

type periodRangeView struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func periodRangeOf(period usecase.Period) periodRangeView {
	return periodRangeView{From: period.From.Format(dateLayout), To: period.To.Format(dateLayout)}
}

type cashItemView struct {
	Label  string `json:"label"`
	Amount int64  `json:"amount"`
}

type cashActivityView struct {
	Kind  string         `json:"kind"`
	Items []cashItemView `json:"items"`
	Total int64          `json:"total"`
}

type cashFlowView struct {
	Period     periodRangeView    `json:"period"`
	Beginning  int64              `json:"beginning"`
	Activities []cashActivityView `json:"activities"`
	NetChange  int64              `json:"net_change"`
	Ending     int64              `json:"ending"`
}

func (h *Handler) cashFlow(c fiber.Ctx) error {
	period, err := periodOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	flow, err := h.service.CashFlow(c.Context(), actorOf(c), period)
	view := cashFlowView{Period: periodRangeOf(period), Beginning: flow.Beginning, Activities: make([]cashActivityView, 0, len(flow.Activities)), NetChange: flow.NetChange, Ending: flow.Ending}
	for _, activity := range flow.Activities {
		items := make([]cashItemView, 0, len(activity.Items))
		for _, item := range activity.Items {
			items = append(items, cashItemView(item))
		}
		view.Activities = append(view.Activities, cashActivityView{Kind: activity.Kind, Items: items, Total: activity.Total})
	}
	return h.responder.Result(c, h.logger, view, err)
}

type agingPartyView struct {
	Key        string  `json:"key"`
	Kind       string  `json:"kind"`
	Name       string  `json:"name"`
	Total      int64   `json:"total"`
	Buckets    []int64 `json:"buckets"`
	OldestDate *string `json:"oldest_date"`
}

type agingAccountView struct {
	Code    string           `json:"code"`
	Name    string           `json:"name"`
	Total   int64            `json:"total"`
	Buckets []int64          `json:"buckets"`
	Parties []agingPartyView `json:"parties"`
}

type agingTotalsView struct {
	Receivables           int64 `json:"receivables"`
	Payables              int64 `json:"payables"`
	ReceivablesOverSecond int64 `json:"receivables_over_second"`
	PayablesOverSecond    int64 `json:"payables_over_second"`
}

type agingView struct {
	AsOf        string             `json:"as_of"`
	BucketDays  []int64            `json:"bucket_days"`
	Totals      agingTotalsView    `json:"totals"`
	Receivables []agingAccountView `json:"receivables"`
	Payables    []agingAccountView `json:"payables"`
}

func agingAccountsOf(accounts []domain.AgingAccount) []agingAccountView {
	views := make([]agingAccountView, 0, len(accounts))
	for _, account := range accounts {
		view := agingAccountView{Code: account.Code, Name: account.Name, Total: account.Total, Buckets: account.Buckets, Parties: make([]agingPartyView, 0, len(account.Parties))}
		for _, party := range account.Parties {
			view.Parties = append(view.Parties, agingPartyView{
				Key: party.Key, Kind: party.Kind, Name: party.Name, Total: party.Total, Buckets: party.Buckets, OldestDate: optionalDate(party.OldestDate),
			})
		}
		views = append(views, view)
	}
	return views
}

func (h *Handler) aging(c fiber.Ctx) error {
	asOf, err := parseDate(c.Query("as_of"), "as_of")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	report, err := h.service.Aging(c.Context(), actorOf(c), asOf)
	return h.responder.Result(c, h.logger, agingView{
		AsOf: asOf.Format(dateLayout), BucketDays: domain.AgingBucketDays(), Totals: agingTotalsView(report.Totals),
		Receivables: agingAccountsOf(report.Receivables), Payables: agingAccountsOf(report.Payables),
	}, err)
}

type monthRevenueView struct {
	Month   string `json:"month"`
	Revenue int64  `json:"revenue"`
}

type taxDueView struct {
	Month     string `json:"month"`
	Amount    int64  `json:"amount"`
	DueOn     string `json:"due_on"`
	IsOverdue bool   `json:"is_overdue"`
}

type summaryView struct {
	Period         periodRangeView    `json:"period"`
	Cash           int64              `json:"cash"`
	Receivables    int64              `json:"receivables"`
	Payables       int64              `json:"payables"`
	Revenue        int64              `json:"revenue"`
	NetProfit      int64              `json:"net_profit"`
	ConfirmedRatio int64              `json:"confirmed_ratio_permil"`
	EntryCount     int                `json:"entry_count"`
	TrialDebit     int64              `json:"trial_debit"`
	TrialCredit    int64              `json:"trial_credit"`
	Months         []monthRevenueView `json:"months"`
	TaxDue         *taxDueView        `json:"tax_due"`
}

func (h *Handler) summary(c fiber.Ctx) error {
	summary, err := h.service.Summary(c.Context(), actorOf(c))
	view := summaryView{
		Period: periodRangeOf(summary.Period), Cash: summary.Balances.Cash, Receivables: summary.Balances.Receivables,
		Payables: summary.Balances.Payables, Revenue: summary.Revenue, NetProfit: summary.NetProfit, ConfirmedRatio: summary.ConfirmedRatio,
		EntryCount: summary.EntryCount, TrialDebit: summary.TrialDebit, TrialCredit: summary.TrialCredit,
		Months: make([]monthRevenueView, 0, len(summary.Months)),
	}
	for _, month := range summary.Months {
		view.Months = append(view.Months, monthRevenueView{Month: month.Month.Format(monthLayout), Revenue: month.Revenue})
	}
	if due := summary.TaxDue; due != nil {
		view.TaxDue = &taxDueView{Month: due.Month.Format(monthLayout), Amount: due.Tax, DueOn: due.DueOn.Format(dateLayout), IsOverdue: summary.Period.To.After(due.DueOn)}
	}
	return h.responder.Result(c, h.logger, view, err)
}
