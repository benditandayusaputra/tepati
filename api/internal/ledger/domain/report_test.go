package domain

import "testing"

func TestFR_AKT_14_IncomeStatementShowsExpenseAndOtherSubtotals(t *testing.T) {
	report := IncomeStatementOf([]AccountBalance{
		{Code: "4101", Credit: 100_000},
		{Code: "5101", Debit: 40_000},
		{Code: "6101", Debit: 15_000},
		{Code: "6201", Debit: 5_000},
		{Code: "7101", Credit: 3_000},
		{Code: "7201", Debit: 1_000},
		{Code: "8101", Debit: 500},
	})
	cases := []struct {
		name      string
		got, want int64
	}{
		{"beban usaha dijumlah", report.TotalExpenses, 20_000},
		{"pendapatan dan beban lain bersih", report.TotalOther, 2_000},
		{"laba usaha memakai jumlah beban", report.OperatingProfit, 40_000},
		{"laba sebelum pajak memakai jumlah lain", report.ProfitBeforeTax, 42_000},
		{"laba bersih", report.NetProfit, 41_500},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Fatalf("got %d, want %d", tc.got, tc.want)
			}
		})
	}
}
