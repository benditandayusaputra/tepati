package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

func (h *Handler) registerTax(group fiber.Router) {
	group.Get("/tax", h.taxYear)
	group.Post("/tax/payments", h.taxPayment)
}

type taxMonthView struct {
	Month            string  `json:"month"`
	Revenue          int64   `json:"revenue"`
	CumulativeBefore int64   `json:"cumulative_before"`
	TaxableBase      int64   `json:"taxable_base"`
	Tax              int64   `json:"tax"`
	Status           string  `json:"status"`
	DueOn            string  `json:"due_on"`
	PaidOn           *string `json:"paid_on"`
	PaidAmount       int64   `json:"paid_amount"`
	NTPN             string  `json:"ntpn"`
}

type taxYearView struct {
	Year        int            `json:"year"`
	Form        string         `json:"taxpayer_form"`
	IsEligible  bool           `json:"is_eligible"`
	Notice      string         `json:"notice"`
	Limit       string         `json:"limit"`
	Cumulative  int64          `json:"cumulative_revenue"`
	LimitAmount int64          `json:"limit_amount"`
	LimitPermil int64          `json:"limit_permil"`
	DueDay      int            `json:"due_day"`
	TotalTax    int64          `json:"total_tax"`
	UnpaidTax   int64          `json:"unpaid_tax"`
	Months      []taxMonthView `json:"months"`
}

func (h *Handler) taxYear(c fiber.Ctx) error {
	year := queryInt(c, "year")
	if year <= 0 {
		return h.responder.Error(c, h.logger, kernel.Invalid("year", "DATE_INVALID"))
	}
	tax, err := h.service.TaxYear(c.Context(), actorOf(c), year)
	view := taxYearView{
		Year: year, Form: tax.Form, IsEligible: tax.IsEligible, Notice: tax.Notice, Limit: tax.Limit, Cumulative: tax.Cumulative,
		LimitAmount: domain.EntityRevenueLimit, LimitPermil: tax.LimitPermil, DueDay: domain.TaxDueDay, TotalTax: tax.TotalTax,
		UnpaidTax: tax.UnpaidTax, Months: make([]taxMonthView, 0, len(tax.Months)),
	}
	for _, month := range tax.Months {
		view.Months = append(view.Months, taxMonthViewOf(month))
	}
	return h.responder.Result(c, h.logger, view, err)
}

func taxMonthViewOf(month domain.TaxMonth) taxMonthView {
	view := taxMonthView{
		Month: month.Month.Format(monthLayout), Revenue: month.Revenue, CumulativeBefore: month.CumulativeBefore,
		TaxableBase: month.TaxableBase, Tax: month.Tax, Status: month.Status, DueOn: month.DueOn.Format(dateLayout),
	}
	if record := month.Record; record != nil && record.IsPaid {
		view.PaidOn, view.PaidAmount, view.NTPN = optionalDate(record.PaidOn), record.PaidAmount, record.NTPN
	}
	return view
}

type taxPaymentBody struct {
	Month       string `json:"month"`
	PaidOn      string `json:"paid_on"`
	Amount      int64  `json:"amount"`
	NTPN        string `json:"ntpn"`
	CashAccount string `json:"cash_account"`
}

func (h *Handler) taxPayment(c fiber.Ctx) error {
	var body taxPaymentBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	month, err := parseMonth(body.Month, "month")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	paidOn, err := parseDate(body.PaidOn, "paid_on")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input := usecase.TaxPaymentInput{Month: month, PaidOn: paidOn, Amount: body.Amount, NTPN: body.NTPN, CashAccount: body.CashAccount}
	entryID, err := h.service.RecordTaxPayment(c.Context(), actorOf(c), input)
	return h.responder.Result(c, h.logger, fiber.Map{"entry_id": entryID}, err)
}
