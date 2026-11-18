package domain

import (
	"slices"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	StatusIssued        = "ISSUED"
	StatusPartiallyPaid = "PARTIALLY_PAID"
	StatusPaid          = "PAID"
	StatusDisputed      = "DISPUTED"
	StatusReplaced      = "REPLACED"
	StatusVoid          = "VOID"

	KindRegular       = "REGULAR"
	KindReplacement   = "REPLACEMENT"
	KindSupplementary = "SUPPLEMENTARY"

	ScheduleOnCount = "ON_COUNT"
	ScheduleDaily   = "DAILY"
	ScheduleWeekly  = "WEEKLY"
	ScheduleMonthly = "MONTHLY"

	MethodCash = "CASH"

	PaymentPending   = "PENDING_CONFIRMATION"
	PaymentConfirmed = "CONFIRMED"
	PaymentRejected  = "REJECTED"

	CashTolerance      = 500
	WriteOffLimit      = 500
	PaymentReviewSpan  = 72 * time.Hour
	daysPerWeek        = 7
	maxRejectionNote   = 500
	minRejectionLength = 0
	minDisputeNote     = 20
	maxDisputeNote     = 1000
)

var (
	ErrExceedsRemaining = kernel.Rule("PAYMENT_EXCEEDS_REMAINING")
	ErrProofRequired    = kernel.Rule("PROOF_REQUIRED")
	ErrNotPayable       = kernel.Rule("PAYMENT_NOT_ALLOWED")
	ErrWriteOffTooLarge = kernel.Rule("WRITE_OFF_TOO_LARGE")
	ErrAlreadyDecided   = kernel.Rule("ALREADY_DECIDED")
	ErrNotDisputable    = kernel.Rule("SETTLEMENT_NOT_DISPUTABLE")

	storeDisputeReasons     = []string{"AMOUNT_TOO_HIGH"}
	consignorDisputeReasons = []string{"TERMS_WRONG", "OTHER"}

	rejectionReasons = []string{"AMOUNT_WRONG", "NOT_RECEIVED", "WRONG_ACCOUNT", "PROOF_UNREADABLE", "OTHER"}
)

type Totals struct {
	Gross     int64
	Store     int64
	Consignor int64
}

func Sum(lines []Totals) Totals {
	total := Totals{}
	for _, line := range lines {
		total.Gross += line.Gross
		total.Store += line.Store
		total.Consignor += line.Consignor
	}
	return total
}

type Bill struct {
	Totals
	Charges       int64
	CreditApplied int64
	AmountDue     int64
}

func BillOf(totals Totals, charges, availableCredit int64) Bill {
	owed := totals.Consignor + charges
	applied := min(max(availableCredit, 0), owed)
	return Bill{Totals: totals, Charges: charges, CreditApplied: applied, AmountDue: owed - applied}
}

type Payment struct {
	Remaining int64
	Amount    int64
	Method    string
	HasProof  bool
	NeedProof bool
}

type PaymentOutcome struct {
	Overpaid int64
}

func CheckPayment(payment Payment) (PaymentOutcome, error) {
	if payment.Amount < 1 {
		return PaymentOutcome{}, kernel.Invalid("amount", "AMOUNT_RANGE")
	}
	if payment.NeedProof && !payment.HasProof && payment.Method != MethodCash {
		return PaymentOutcome{}, ErrProofRequired
	}
	if payment.Remaining <= 0 {
		return PaymentOutcome{}, ErrExceedsRemaining.With("Rp", kernel.FormatRupiah(max(payment.Remaining, 0)))
	}
	overpaid := payment.Amount - payment.Remaining
	if overpaid <= 0 {
		return PaymentOutcome{}, nil
	}
	if payment.Method == MethodCash && overpaid <= CashTolerance {
		return PaymentOutcome{Overpaid: overpaid}, nil
	}
	return PaymentOutcome{}, ErrExceedsRemaining.With("Rp", kernel.FormatRupiah(payment.Remaining))
}

func StatusFor(paid, due int64) string {
	switch {
	case paid >= due:
		return StatusPaid
	case paid > 0:
		return StatusPartiallyPaid
	}
	return StatusIssued
}

func CanWriteOff(remaining int64) bool {
	return remaining > 0 && remaining <= WriteOffLimit
}

func IsPayable(status string) bool {
	return status == StatusIssued || status == StatusPartiallyPaid
}

func ValidateRejection(reason, note string) []kernel.FieldError {
	errors := []kernel.FieldError{}
	if !slices.Contains(rejectionReasons, reason) {
		errors = append(errors, kernel.FieldError{Field: "reason", Code: "OPTION_UNKNOWN"})
	}
	if length := len([]rune(note)); length < minRejectionLength || length > maxRejectionNote {
		errors = append(errors, kernel.FieldError{Field: "note", Code: "TEXT_TOO_LONG"})
	}
	return errors
}

type Period struct {
	Start time.Time
	End   time.Time
}

type PeriodRule struct {
	Schedule     string
	CutoffMinute int
}

func ClosedPeriod(rule PeriodRule, now time.Time, zone *time.Location) (Period, bool) {
	local := now.In(zone)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, zone)
	isMidnightRun := local.Hour() == 0
	switch rule.Schedule {
	case ScheduleDaily:
		end := today.Add(time.Duration(rule.CutoffMinute) * time.Minute)
		return Period{Start: end.AddDate(0, 0, -1), End: end}, local.Hour() == end.Hour()
	case ScheduleWeekly:
		return Period{Start: today.AddDate(0, 0, -daysPerWeek), End: today}, isMidnightRun && today.Weekday() == time.Monday
	case ScheduleMonthly:
		return Period{Start: today.AddDate(0, -1, 0), End: today}, isMidnightRun && today.Day() == 1
	}
	return Period{}, false
}

func DueDate(issuedAt time.Time, zone *time.Location, termDays int) time.Time {
	local := issuedAt.In(zone)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, termDays)
}

func IsOverdue(status string, dueDate, now time.Time, zone *time.Location) bool {
	if status == StatusPaid {
		return false
	}
	local := now.In(zone)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
	return today.After(dueDate)
}

func ValidateValueDispute(isStore bool, reason, note string) []kernel.FieldError {
	reasons := consignorDisputeReasons
	if isStore {
		reasons = storeDisputeReasons
	}
	errors := []kernel.FieldError{}
	if !slices.Contains(reasons, reason) {
		errors = append(errors, kernel.FieldError{Field: "reason", Code: "OPTION_UNKNOWN"})
	}
	if length := len([]rune(note)); length < minDisputeNote || length > maxDisputeNote {
		errors = append(errors, kernel.FieldError{Field: "note", Code: "NOTE_LENGTH"})
	}
	return errors
}
