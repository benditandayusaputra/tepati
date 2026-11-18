package domain

import (
	"strings"
	"testing"
)

func TestFR_AKT_03_SubaccountCodeAndRollUp(t *testing.T) {
	if ParentCode("1102.01") != Bank || ParentCode(Bank) != Bank {
		t.Fatal("parent code must cut at the dot")
	}
	if !BelongsTo("1102.01", Bank) || !BelongsTo(Bank, Bank) || BelongsTo("1101", Bank) {
		t.Fatal("belongs to must match the account and its subaccounts")
	}
	cases := map[string]bool{"1509.01": false, "3102.01": true, "7201.01": true, "1102.01": true, "2101.03": false}
	for code, want := range cases {
		if got := IsDebitNormal(code); got != want {
			t.Errorf("IsDebitNormal(%s) = %v, want %v", code, got, want)
		}
	}
	balances := []AccountBalance{{Code: Cash, Debit: 100}, {Code: "3201.01", Credit: 100}}
	position := FinancialPositionOf(balances, 0)
	if position.TotalAssets != position.TotalLiabilitiesEquity {
		t.Fatalf("retained subaccount: %d != %d", position.TotalAssets, position.TotalLiabilitiesEquity)
	}
}

func TestBR_AKT_01_RenameKeepsGroupAndSystemStaysActive(t *testing.T) {
	chart := ChartOf(RoleConsignor, []CustomAccount{
		{Code: Bank, Name: "Rekening usaha", IsActive: true},
		{Code: "1102.01", ParentCode: Bank, Name: "BCA usaha", IsActive: true},
		{Code: "9999.01", ParentCode: "9999", Name: "Liar", IsActive: true},
		{Code: "2102", Name: "Bukan milik penitip", IsActive: true},
	})
	bank, _ := chart.Find(Bank)
	if bank.Name != "Rekening usaha" || bank.DefaultName != "Bank dan dompet digital" || !bank.IsSystem || !bank.IsActive {
		t.Fatalf("bank = %+v", bank)
	}
	sub, found := chart.Find("1102.01")
	if !found || sub.Group != GroupCurrentAsset || sub.IsSystem || sub.ParentCode != Bank {
		t.Fatalf("subaccount = %+v", sub)
	}
	if _, found := chart.Find("9999.01"); found {
		t.Fatal("subaccount of an unknown parent must be ignored")
	}
	if _, found := chart.Find("2102"); found {
		t.Fatal("rename outside the role chart must be ignored")
	}
	accounts := chart.Accounts()
	for index := 1; index < len(accounts); index++ {
		if accounts[index-1].Code >= accounts[index].Code {
			t.Fatalf("accounts not sorted at %s", accounts[index].Code)
		}
	}
}

func TestBR_AKT_02_InactiveSubaccountRejectedByEnsure(t *testing.T) {
	chart := ChartOf(RoleConsignor, []CustomAccount{{Code: "1102.01", ParentCode: Bank, Name: "BCA usaha"}})
	if err := chart.Ensure([]Line{{Account: "1102.01", Debit: 1}}); !isInvalid(err, "ACCOUNT_INACTIVE") {
		t.Fatalf("inactive err = %v", err)
	}
	if err := chart.Ensure([]Line{{Account: "1102.02", Debit: 1}}); !isInvalid(err, "ACCOUNT_UNKNOWN") {
		t.Fatalf("unknown err = %v", err)
	}
	if err := chart.Ensure([]Line{{Account: Cash, Debit: 1}}); err != nil {
		t.Fatalf("system account err = %v", err)
	}
	named := chart.Named([]AccountBalance{{Code: "1102.01"}, {Code: "2102"}})
	if named[0].Name != "BCA usaha" || named[1].Name != "Utang kepada penitip" {
		t.Fatalf("named = %+v", named)
	}
}

func TestFR_AKT_03_SubaccountLimitNinetyNine(t *testing.T) {
	if code, err := SubaccountCode(Bank, 1); err != nil || code != "1102.01" {
		t.Fatalf("first = %s %v", code, err)
	}
	if code, err := SubaccountCode(Bank, 99); err != nil || code != "1102.99" {
		t.Fatalf("last = %s %v", code, err)
	}
	if _, err := SubaccountCode(Bank, 100); !isRule(err, "SUBACCOUNT_LIMIT") {
		t.Fatalf("limit err = %v", err)
	}
	if name, err := AccountName("  BCA usaha "); err != nil || name != "BCA usaha" {
		t.Fatalf("name = %q %v", name, err)
	}
	for _, name := range []string{"B", strings.Repeat("a", 81)} {
		if _, err := AccountName(name); !isInvalid(err, "ACCOUNT_NAME_LENGTH") {
			t.Errorf("%d runes err = %v", len(name), err)
		}
	}
}

func TestAK_12_TrialBalanceAndPositionBalanceWithSubaccounts(t *testing.T) {
	journal := NewBuilder().Move(Cash, OwnerCapital, 100_000, "").Move("1102.01", Cash, 40_000, "").
		Move("6199.01", "1102.01", 15_000, "").Move(Drawings, Cash, 5_000, "").Move(StoreReceivable, ConsignmentSales, 31_500, "")
	balances := balancesOf(journal.Lines())
	trial := TrialBalanceOf(balances)
	if trial.TotalDebit != trial.TotalCredit {
		t.Fatalf("trial %d != %d", trial.TotalDebit, trial.TotalCredit)
	}
	profit := IncomeStatementOf(balances).NetProfit
	if profit != 16_500 {
		t.Fatalf("profit = %d, want 16500", profit)
	}
	position := FinancialPositionOf(balances, profit)
	if position.TotalAssets != position.TotalLiabilitiesEquity || position.TotalAssets != 111_500 {
		t.Fatalf("position %d != %d", position.TotalAssets, position.TotalLiabilitiesEquity)
	}
}
