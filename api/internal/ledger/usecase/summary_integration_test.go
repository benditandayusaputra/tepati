//go:build integration

package usecase_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

const testNTPN = "0123456789ABCDEF"

func (h *ledgerHarness) soldInDecember(form string) {
	h.t.Helper()
	h.enableAs(h.consignor, form)
	h.produceRoti()
	h.drop(20)
	h.count(2, 2)
}

func (h *ledgerHarness) payTax(amount int64, paidOn time.Time) (uuid.UUID, error) {
	return h.ledger.RecordTaxPayment(h.ctx, h.consignor, usecase.TaxPaymentInput{
		Month: december, PaidOn: paidOn, Amount: amount, NTPN: testNTPN, CashAccount: domain.Cash,
	})
}

func TestINS_17_SummaryShowsUnpaidTaxOfLastMonth(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.soldInDecember(domain.TaxpayerSoleCompany)
	h.clock.Set(january.Add(26 * time.Hour))
	summary, err := h.ledger.Summary(h.ctx, h.consignor)
	if err != nil || summary.TaxDue == nil || summary.TaxDue.Tax != 180 || !summary.TaxDue.Month.Equal(december) {
		t.Fatalf("tax due = %+v %v", summary.TaxDue, err)
	}
	if _, err := h.payTax(180, january.AddDate(0, 0, 1)); err != nil {
		t.Fatalf("pay = %v", err)
	}
	summary, err = h.ledger.Summary(h.ctx, h.consignor)
	if err != nil || summary.TaxDue != nil {
		t.Fatalf("tax due after payment = %+v %v", summary.TaxDue, err)
	}
}

func TestFR_AKT_14_SummaryFillsSixMonthsWithZeros(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.soldInDecember(domain.TaxpayerIndividual)
	summary, err := h.ledger.Summary(h.ctx, h.consignor)
	if err != nil || len(summary.Months) != 6 {
		t.Fatalf("months = %+v %v", summary.Months, err)
	}
	if !summary.Months[0].Month.Equal(time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)) || !summary.Months[5].Month.Equal(december) {
		t.Fatalf("range = %v to %v", summary.Months[0].Month, summary.Months[5].Month)
	}
	for _, month := range summary.Months[:5] {
		if month.Revenue != 0 {
			t.Fatalf("month %v revenue %d", month.Month, month.Revenue)
		}
	}
	if summary.Months[5].Revenue != 36_000 || summary.Revenue != 36_000 || summary.TaxDue != nil {
		t.Fatalf("summary = %+v", summary)
	}
}

func TestBR_AKT_32_SummaryTrialTotalsBalance(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.soldInDecember(domain.TaxpayerIndividual)
	summary, err := h.ledger.Summary(h.ctx, h.consignor)
	if err != nil || summary.TrialDebit != summary.TrialCredit || summary.TrialDebit == 0 {
		t.Fatalf("trial = %d %d %v", summary.TrialDebit, summary.TrialCredit, err)
	}
	nets := h.balances(h.consignor)
	if summary.Balances.Cash != nets[domain.Cash] || summary.Balances.Receivables != 31_500 || summary.EntryCount == 0 {
		t.Fatalf("summary = %+v nets %v", summary, nets)
	}
	if summary.NetProfit != 5_680 || !summary.Period.From.Equal(december) {
		t.Fatalf("income = %+v", summary)
	}
}
