package domain

import (
	"regexp"
	"strings"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	TaxStatusNoTax       = "NO_TAX"
	TaxStatusRunning     = "NOT_DUE"
	TaxStatusUnrecorded  = "UNRECORDED"
	TaxStatusRecorded    = "RECORDED"
	TaxStatusPaid        = "PAID"
	TaxNoticeNone        = "NONE"
	TaxNoticeCooperative = "COOPERATIVE_LIMIT"
	TaxNoticeNotEligible = "NOT_ELIGIBLE"
	LimitNone            = "NONE"
	LimitNear            = "NEAR_LIMIT"
	LimitOver            = "OVER_LIMIT"
	EntityRevenueLimit   = 4_800_000_000
	nearLimitPermil      = 800
	TaxDueDay            = 15
)

var (
	ErrNTPNInvalid = kernel.Invalid("ntpn", "NTPN_INVALID")
	ErrTaxPaidOn   = kernel.Invalid("paid_on", "TAX_PAID_ON_RANGE")
	ntpnPattern    = regexp.MustCompile(`^[0-9A-Z]{16}$`)
)

type MonthAmount struct {
	Month  time.Time
	Amount int64
}

type TaxRecord struct {
	Month              time.Time
	Tax                int64
	IsEstimateReversed bool
	IsPaid             bool
	PaidOn             *time.Time
	PaidAmount         int64
	NTPN               string
}

type TaxYearInput struct {
	Form         string
	Year         int
	CurrentMonth time.Time
	Revenues     []MonthAmount
	Records      []TaxRecord
}

type TaxMonth struct {
	Month                                       time.Time
	Revenue, CumulativeBefore, TaxableBase, Tax int64
	Status                                      string
	DueOn                                       time.Time
	Record                                      *TaxRecord
}

type TaxYear struct {
	Year                int
	Form, Notice, Limit string
	IsEligible          bool
	Cumulative          int64
	LimitPermil         int64
	Months              []TaxMonth
	TotalTax, UnpaidTax int64
}

func IsTaxEligible(form string) bool {
	return form == TaxpayerIndividual || form == TaxpayerSoleCompany || form == TaxpayerCooperative
}

func MonthTax(form string, before, revenue int64) (base, tax int64) {
	if !IsTaxEligible(form) {
		return 0, 0
	}
	if form == TaxpayerIndividual {
		return IndividualTaxBase(before, revenue), FinalTaxIndividual(before, revenue)
	}
	base = max(0, revenue)
	return base, FinalTaxEntity(base)
}

func TaxYearOf(input TaxYearInput) TaxYear {
	year := TaxYear{Year: input.Year, Form: input.Form, IsEligible: IsTaxEligible(input.Form), Months: []TaxMonth{}}
	year.Notice = noticeOf(input.Form)
	revenues := monthAmounts(input.Revenues)
	records := taxRecords(input.Records)
	last := time.Date(input.Year, time.December, 1, 0, 0, 0, 0, time.UTC)
	if input.CurrentMonth.Before(last) {
		last = input.CurrentMonth
	}
	for month := time.Date(input.Year, time.January, 1, 0, 0, 0, 0, time.UTC); !month.After(last); month = month.AddDate(0, 1, 0) {
		row := taxMonthOf(input, month, year.Cumulative, revenues[month])
		row.Record = records[month]
		row.Status = statusOf(row, input.CurrentMonth)
		year.Cumulative += row.Revenue
		year.addTotals(row)
		if year.IsEligible {
			year.Months = append(year.Months, row)
		}
	}
	year.LimitPermil = year.Cumulative * perMille / EntityRevenueLimit
	year.Limit = limitOf(year.Cumulative, year.LimitPermil)
	return year
}

func noticeOf(form string) string {
	switch {
	case !IsTaxEligible(form):
		return TaxNoticeNotEligible
	case form == TaxpayerCooperative:
		return TaxNoticeCooperative
	}
	return TaxNoticeNone
}

func monthAmounts(amounts []MonthAmount) map[time.Time]int64 {
	byMonth := make(map[time.Time]int64, len(amounts))
	for _, amount := range amounts {
		byMonth[amount.Month] += amount.Amount
	}
	return byMonth
}

func taxRecords(records []TaxRecord) map[time.Time]*TaxRecord {
	byMonth := make(map[time.Time]*TaxRecord, len(records))
	for index := range records {
		byMonth[records[index].Month] = &records[index]
	}
	return byMonth
}

func taxMonthOf(input TaxYearInput, month time.Time, before, revenue int64) TaxMonth {
	base, tax := MonthTax(input.Form, before, revenue)
	return TaxMonth{
		Month: month, Revenue: revenue, CumulativeBefore: before, TaxableBase: base, Tax: tax,
		DueOn: month.AddDate(0, 1, TaxDueDay-1),
	}
}

func statusOf(row TaxMonth, current time.Time) string {
	switch {
	case !row.Month.Before(current):
		return TaxStatusRunning
	case row.Record != nil && row.Record.IsPaid:
		return TaxStatusPaid
	case row.Record != nil:
		return TaxStatusRecorded
	case row.Tax == 0:
		return TaxStatusNoTax
	}
	return TaxStatusUnrecorded
}

func (y *TaxYear) addTotals(row TaxMonth) {
	if row.Status == TaxStatusRunning {
		return
	}
	y.TotalTax += row.Tax
	if row.Status == TaxStatusRecorded || row.Status == TaxStatusUnrecorded {
		y.UnpaidTax += row.Tax
	}
}

func limitOf(cumulative, permil int64) string {
	switch {
	case cumulative >= EntityRevenueLimit:
		return LimitOver
	case permil >= nearLimitPermil:
		return LimitNear
	}
	return LimitNone
}

func TaxEstimateJournal(tax int64) *Builder {
	return NewBuilder().Move(IncomeTaxExpense, TaxPayable, tax, "")
}

func TaxPaymentJournal(accrued, paid int64, cashAccount string) *Builder {
	return NewBuilder().Debit(TaxPayable, accrued, "").Debit(IncomeTaxExpense, paid-accrued, "").Credit(cashAccount, paid, "")
}

func NTPNOf(raw string) (string, error) {
	ntpn := strings.ToUpper(strings.TrimSpace(raw))
	if !ntpnPattern.MatchString(ntpn) {
		return "", ErrNTPNInvalid
	}
	return ntpn, nil
}

func TaxDueOf(year TaxYear, lastMonth time.Time) *TaxMonth {
	for index := range year.Months {
		month := year.Months[index]
		isDue := month.Status == TaxStatusRecorded || month.Status == TaxStatusUnrecorded
		if month.Month.Equal(lastMonth) && month.Tax > 0 && isDue {
			return &month
		}
	}
	return nil
}

func PaidOnInRange(month, paidOn, today time.Time) bool {
	lastDay := month.AddDate(0, 1, -1)
	return paidOn.After(lastDay) && !paidOn.After(today)
}
