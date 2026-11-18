//go:build integration

package usecase_test

import (
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

var firstOfJanuaryRun = time.Date(2026, 12, 31, 17, 30, 0, 0, time.UTC)

func (h *ledgerHarness) countSource(sourceType string) int {
	h.t.Helper()
	var count int
	if err := h.pool.QueryRow(h.ctx, "SELECT count(*) FROM journal_entries WHERE source_type = $1", sourceType).Scan(&count); err != nil {
		h.t.Fatal(err)
	}
	return count
}

func (h *ledgerHarness) decemberTax() domain.TaxMonth {
	h.t.Helper()
	year, err := h.ledger.TaxYear(h.ctx, h.consignor, 2026)
	if err != nil || len(year.Months) != 12 {
		h.t.Fatalf("tax year = %+v %v", year, err)
	}
	return year.Months[11]
}

func (h *ledgerHarness) runMonthStart() {
	h.t.Helper()
	h.clock.Set(firstOfJanuaryRun)
	if err := h.ledger.RunDepreciation(h.ctx, "Asia/Jakarta"); err != nil {
		h.t.Fatal(err)
	}
}

func TestFR_AKT_21_EstimatePostedOnFirstWithDepreciationRun(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.soldInDecember(domain.TaxpayerSoleCompany)
	h.runMonthStart()
	h.runMonthStart()
	if count := h.countSource("TAX_ESTIMATE"); count != 1 {
		t.Fatalf("estimates = %d", count)
	}
	expectNets(t, h.balances(h.consignor), map[string]int64{"8101": 180, "2105": -180})
	if month := h.decemberTax(); month.Status != domain.TaxStatusRecorded || month.Tax != 180 || month.TaxableBase != 36_000 {
		t.Fatalf("december = %+v", month)
	}
}

func TestBR_AKT_44_PaymentWithNTPNTruesUpAndMarksPaid(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.soldInDecember(domain.TaxpayerSoleCompany)
	h.runMonthStart()
	h.clock.Set(january.Add(26 * time.Hour))
	if _, err := h.ledger.RecordTaxPayment(h.ctx, h.consignor, usecase.TaxPaymentInput{Month: december, PaidOn: january.AddDate(0, 0, 1), Amount: 200, NTPN: "bad", CashAccount: domain.Cash}); !isInvalid(err, "NTPN_INVALID") {
		t.Fatalf("ntpn err = %v", err)
	}
	if _, err := h.payTax(200, december.AddDate(0, 0, 30)); !isInvalid(err, "TAX_PAID_ON_RANGE") {
		t.Fatalf("paid on err = %v", err)
	}
	if _, err := h.payTax(200, january.AddDate(0, 0, 1)); err != nil {
		t.Fatalf("pay = %v", err)
	}
	expectNets(t, h.balances(h.consignor), map[string]int64{"8101": 200, "2105": 0})
	month := h.decemberTax()
	if month.Status != domain.TaxStatusPaid || month.Record.NTPN != testNTPN || month.Record.PaidAmount != 200 {
		t.Fatalf("december = %+v %+v", month, month.Record)
	}
	if _, err := h.payTax(200, january.AddDate(0, 0, 1)); !isRule(err, "TAX_ALREADY_PAID") {
		t.Fatalf("second payment err = %v", err)
	}
}

func TestBR_AKT_44_ReversedPaymentAllowsNewPayment(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.soldInDecember(domain.TaxpayerSoleCompany)
	h.clock.Set(january.Add(26 * time.Hour))
	entryID, err := h.payTax(180, january.AddDate(0, 0, 1))
	if err != nil {
		t.Fatalf("pay = %v", err)
	}
	if _, err := h.ledger.Reverse(h.ctx, h.consignor, entryID); err != nil {
		t.Fatal(err)
	}
	if month := h.decemberTax(); month.Status != domain.TaxStatusRecorded {
		t.Fatalf("after reversal = %+v", month)
	}
	if _, err := h.payTax(180, january.AddDate(0, 0, 1)); err != nil {
		t.Fatalf("pay again = %v", err)
	}
	expectNets(t, h.balances(h.consignor), map[string]int64{"8101": 180, "2105": 0})
}

func TestEC_110_PaymentRejectedForOtherForm(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.soldInDecember(domain.TaxpayerOther)
	h.runMonthStart()
	if count := h.countSource("TAX_ESTIMATE"); count != 0 {
		t.Fatalf("estimates = %d", count)
	}
	if _, err := h.payTax(180, january); !isRule(err, "TAX_NOT_ELIGIBLE") {
		t.Fatalf("payment err = %v", err)
	}
	year, err := h.ledger.TaxYear(h.ctx, h.consignor, 2026)
	if err != nil || year.IsEligible || year.Notice != domain.TaxNoticeNotEligible || len(year.Months) != 0 {
		t.Fatalf("year = %+v %v", year, err)
	}
}

func TestBR_AKT_03_TaxPaymentInLockedMonthIsRejected(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.soldInDecember(domain.TaxpayerSoleCompany)
	h.clock.Set(time.Date(2027, 2, 2, 3, 0, 0, 0, time.UTC))
	h.closeMonth(december)
	h.closeMonth(january)
	if _, err := h.payTax(180, january.AddDate(0, 0, 9)); !isRule(err, "PERIOD_LOCKED") {
		t.Fatalf("locked payment err = %v", err)
	}
	if count := h.countSource("TAX_PAYMENT") + h.countSource("TAX_ESTIMATE"); count != 0 {
		t.Fatalf("posted = %d", count)
	}
}
