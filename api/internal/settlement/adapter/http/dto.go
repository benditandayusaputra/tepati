package http

import (
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
)

type summaryView struct {
	ID            uuid.UUID `json:"id"`
	Number        string    `json:"number"`
	Status        string    `json:"status"`
	PartnershipID uuid.UUID `json:"partnership_id"`
	PartnerName   string    `json:"partner_name"`
	MySide        string    `json:"my_side"`
	AmountDue     int64     `json:"amount_due"`
	PaidTotal     int64     `json:"paid_total"`
	Remaining     int64     `json:"remaining"`
	DueDate       string    `json:"due_date"`
	IssuedAt      time.Time `json:"issued_at"`
	IsOverdue     bool      `json:"is_overdue"`
}

func summaryViewOf(summary usecase.Summary) summaryView {
	partner := summary.StoreName
	if summary.MySide == "STORE" {
		partner = summary.ConsignorName
	}
	return summaryView{
		ID: summary.ID, Number: summary.Number, Status: summary.Status, PartnershipID: summary.PartnershipID, PartnerName: partner,
		MySide: summary.MySide, AmountDue: summary.Bill.AmountDue, PaidTotal: summary.PaidTotal, Remaining: summary.Remaining(),
		DueDate: summary.DueDate.Format(dateLayout), IssuedAt: summary.IssuedAt, IsOverdue: summary.IsOverdue,
	}
}

type lineView struct {
	ProductName   string `json:"product_name"`
	PricingModel  string `json:"pricing_model"`
	RetailPrice   int64  `json:"retail_price"`
	DepositPrice  *int64 `json:"deposit_price"`
	CommissionBPS *int   `json:"commission_bps"`
	Qty           int    `json:"qty"`
	Gross         int64  `json:"gross_amount"`
	Store         int64  `json:"store_amount"`
	Consignor     int64  `json:"consignor_amount"`
}

type countView struct {
	ID         uuid.UUID `json:"id"`
	Number     string    `json:"number"`
	OccurredAt time.Time `json:"occurred_at"`
}

type paymentView struct {
	ID            uuid.UUID  `json:"id"`
	Amount        int64      `json:"amount"`
	Method        string     `json:"method"`
	PaidOn        string     `json:"paid_on"`
	ProofFileID   *uuid.UUID `json:"proof_file_id"`
	Status        string     `json:"status"`
	ConfirmMethod string     `json:"confirm_method"`
	RejectReason  string     `json:"rejection_reason"`
	RecorderSide  string     `json:"recorder_side"`
	CreatedAt     time.Time  `json:"created_at"`
	DeemedAt      time.Time  `json:"deemed_at"`
}

type methodView struct {
	Method        string     `json:"method"`
	BankName      string     `json:"bank_name"`
	AccountHolder string     `json:"account_holder"`
	CoolingUntil  *time.Time `json:"cooling_until"`
}

type detailView struct {
	summaryView
	ConsignorName  string        `json:"consignor_name"`
	StoreName      string        `json:"store_name"`
	StoreTimezone  string        `json:"store_timezone"`
	Schedule       string        `json:"schedule"`
	PeriodStart    time.Time     `json:"period_start"`
	PeriodEnd      time.Time     `json:"period_end"`
	Gross          int64         `json:"gross_amount"`
	Store          int64         `json:"store_amount"`
	Consignor      int64         `json:"consignor_amount"`
	Charges        int64         `json:"charges_total"`
	CreditApplied  int64         `json:"credit_applied"`
	PendingTotal   int64         `json:"pending_total"`
	Lines          []lineView    `json:"lines"`
	Counts         []countView   `json:"counts"`
	Payments       []paymentView `json:"payments"`
	Methods        []methodView  `json:"payment_methods"`
	CanRecordPay   bool          `json:"can_record_payment"`
	CanReceiveCash bool          `json:"can_receive_cash"`
	CanWriteOff    bool          `json:"can_write_off"`
}

const paymentReviewSpan = 72 * time.Hour

func detailViewOf(detail usecase.Detail) detailView {
	view := detailView{
		summaryView: summaryViewOf(detail.Summary), ConsignorName: detail.ConsignorName, StoreName: detail.StoreName,
		Schedule: detail.Schedule, PeriodStart: detail.Period.Start, PeriodEnd: detail.Period.End, Gross: detail.Bill.Gross,
		Store: detail.Bill.Store, Consignor: detail.Bill.Consignor, Charges: detail.Bill.Charges, CreditApplied: detail.Bill.CreditApplied,
		PendingTotal: detail.PendingTotal, CanRecordPay: detail.CanRecordPay, CanReceiveCash: detail.CanReceiveCash,
		CanWriteOff: detail.CanWriteOff, Lines: []lineView{}, Counts: []countView{}, Payments: []paymentView{}, Methods: []methodView{},
	}
	if detail.StoreZone != nil {
		view.StoreTimezone = detail.StoreZone.String()
	}
	for _, line := range detail.Lines {
		view.Lines = append(view.Lines, lineView{
			ProductName: line.ProductName, PricingModel: line.PricingModel, RetailPrice: line.RetailPrice, DepositPrice: line.DepositPrice,
			CommissionBPS: line.CommissionBPS, Qty: line.Qty, Gross: line.Totals.Gross, Store: line.Totals.Store, Consignor: line.Totals.Consignor,
		})
	}
	for _, count := range detail.Counts {
		view.Counts = append(view.Counts, countView(count))
	}
	for _, payment := range detail.Payments {
		view.Payments = append(view.Payments, paymentView{
			ID: payment.ID, Amount: payment.Amount, Method: payment.Method, PaidOn: payment.PaidOn.Format(dateLayout),
			ProofFileID: payment.ProofFileID, Status: payment.Status, ConfirmMethod: payment.ConfirmMethod, RejectReason: payment.RejectReason,
			RecorderSide: payment.RecorderSide, CreatedAt: payment.CreatedAt, DeemedAt: payment.CreatedAt.Add(paymentReviewSpan),
		})
	}
	for _, method := range detail.Methods {
		view.Methods = append(view.Methods, methodView(method))
	}
	return view
}
