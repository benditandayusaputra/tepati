package domain

import (
	"testing"
	"time"
)

func TestFR_AKT_03_BalanceSummaryIncludesSubaccounts(t *testing.T) {
	summary := BalanceSummaryOf([]AccountBalance{
		{Code: Cash, Debit: 1_000},
		{Code: "1102.01", Debit: 500},
		{Code: StoreReceivable, Debit: 300},
		{Code: "1201.01", Debit: 20},
		{Code: AccountsPayable, Credit: 120},
		{Code: PayableToConsignor, Credit: 30},
		{Code: OwnerCapital, Credit: 1_670},
	})
	if summary.Cash != 1_500 || summary.Receivables != 320 || summary.Payables != 150 {
		t.Fatalf("summary = %+v", summary)
	}
}

func TestINS_17_TaxDueForLastMonthUnlessPaidOrZero(t *testing.T) {
	last := monthOf(2026, time.October)
	cases := []struct {
		status string
		tax    int64
		isDue  bool
	}{
		{TaxStatusRecorded, 3_400, true},
		{TaxStatusUnrecorded, 3_400, true},
		{TaxStatusPaid, 3_400, false},
		{TaxStatusNoTax, 0, false},
		{TaxStatusRunning, 3_400, false},
	}
	for _, testCase := range cases {
		year := TaxYear{Months: []TaxMonth{{Month: last, Tax: testCase.tax, Status: testCase.status}}}
		due := TaxDueOf(year, last)
		if (due != nil) != testCase.isDue {
			t.Errorf("%s = %v", testCase.status, due)
		}
	}
	other := TaxYear{Months: []TaxMonth{{Month: monthOf(2026, time.September), Tax: 1_000, Status: TaxStatusUnrecorded}}}
	if TaxDueOf(other, last) != nil {
		t.Fatal("only the last month is due")
	}
}
