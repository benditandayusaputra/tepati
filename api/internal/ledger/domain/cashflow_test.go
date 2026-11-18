package domain

import (
	"reflect"
	"strconv"
	"testing"
)

type cashEntry struct {
	kind    string
	journal *Builder
}

func cashLines(entries ...cashEntry) []CashEntryLine {
	lines := []CashEntryLine{}
	for index, entry := range entries {
		for _, line := range entry.journal.Lines() {
			lines = append(lines, CashEntryLine{EntryID: strconv.Itoa(index), Kind: entry.kind, Account: line.Account, Debit: line.Debit, Credit: line.Credit})
		}
	}
	return lines
}

func auto(journal *Builder) cashEntry {
	return cashEntry{kind: KindAuto, journal: journal}
}

func items(flow CashFlow, kind string) []CashItem {
	for _, activity := range flow.Activities {
		if activity.Kind == kind {
			return activity.Items
		}
	}
	return nil
}

func TestAK_13_CashFlowDirectMethodConsignor(t *testing.T) {
	scale := NewBuilder().Debit(Bank, 400_000, "").Debit(AccumDepreciation, 300_000, "").Credit("1503", 800_000, "").Debit(DisposalGainLoss, 100_000, "")
	oven := NewBuilder().Debit("1503", 6_000_000, "").Credit(Cash, 1_000_000, "").Credit(AccountsPayable, 5_000_000, "")
	flow := CashFlowOf(ChartOf(RoleConsignor, nil), CashFlowInput{Lines: cashLines(
		cashEntry{kind: KindOpening, journal: NewBuilder().Move(Cash, OwnerCapital, 50_000, "")},
		auto(NewBuilder().Move(Cash, OwnerCapital, 2_000_000, "")),
		auto(NewBuilder().Move(RawMaterials, Cash, 312_500, "")),
		auto(oven),
		auto(NewBuilder().Move(Cash, StoreReceivable, 31_500, "")),
		auto(NewBuilder().Move(Bank, Cash, 200_000, "")),
		auto(scale),
	)})
	want := map[string][]CashItem{
		ActivityOperating: {{"Penerimaan dari toko mitra", 31_500}, {"Pembelian bahan dan kemasan", -312_500}},
		ActivityInvesting: {{"Penjualan aset tetap", 400_000}, {"Pembelian aset tetap", -1_000_000}},
		ActivityFinancing: {{"Setoran modal pemilik", 2_000_000}},
	}
	for kind, expected := range want {
		if got := items(flow, kind); !reflect.DeepEqual(got, expected) {
			t.Errorf("%s = %+v, want %+v", kind, got, expected)
		}
	}
	if flow.Beginning != 50_000 || flow.NetChange != 1_119_000 || flow.Ending != 1_169_000 {
		t.Fatalf("flow = %d %d %d", flow.Beginning, flow.NetChange, flow.Ending)
	}
	totals := []int64{-281_000, -600_000, 2_000_000}
	for index, activity := range flow.Activities {
		if activity.Total != totals[index] {
			t.Errorf("%s total = %d, want %d", activity.Kind, activity.Total, totals[index])
		}
	}
}

func TestAK_14_CashFlowJastipAllocatesCashOnly(t *testing.T) {
	flow := CashFlowOf(ChartOf(RoleJastiper, nil), CashFlowInput{Lines: cashLines(
		auto(NewBuilder().Move(Cash, BuyerDeposits, 127_000, "")),
		auto(NewBuilder().Move(Cash, BuyerDeposits, 86_000, "")),
		auto(NewBuilder().Move(BuyerReceivable, Cash, 78_000, "")),
		auto(NewBuilder().Move(BuyerReceivable, Cash, 72_000, "")),
		auto(NewBuilder().Move(BuyerReceivable, Cash, 48_000, "")),
		auto(NewBuilder().Debit(BuyerDeposits, 213_000, "").Credit(BuyerReceivable, 198_000, "").Credit(JastipFeeRevenue, 15_000, "")),
	)})
	want := []CashItem{{"Dana pemesan diterima", 213_000}, {"Belanja titipan dan ongkir untuk pemesan", -198_000}}
	if got := items(flow, ActivityOperating); !reflect.DeepEqual(got, want) || flow.NetChange != 15_000 {
		t.Fatalf("AK-5 operating = %+v net %d", got, flow.NetChange)
	}
	refund := NewBuilder().Debit(BuyerDeposits, 127_000, "").Credit(JastipFeeRevenue, 15_000, "").Credit(CompensationIncome, 15_000, "").Credit(Cash, 97_000, "")
	defaulted := CashFlowOf(ChartOf(RoleJastiper, nil), CashFlowInput{Lines: cashLines(
		auto(NewBuilder().Move(Merchandise, BuyerReceivable, 150_000, "")), auto(refund),
	)})
	if got := items(defaulted, ActivityOperating); !reflect.DeepEqual(got, []CashItem{{"Pengembalian dana pemesan", -97_000}}) {
		t.Fatalf("AK-6 operating = %+v", got)
	}
}

func TestAK_14_CashAllocationRoundsCumulatively(t *testing.T) {
	lines := []CashEntryLine{
		{EntryID: "e", Kind: KindManual, Account: Cash, Debit: 100},
		{EntryID: "e", Kind: KindManual, Account: "6199", Debit: 200},
		{EntryID: "e", Kind: KindManual, Account: OtherPayable, Credit: 200},
		{EntryID: "e", Kind: KindManual, Account: DirectSales, Credit: 100},
	}
	flow := CashFlowOf(ChartOf(RoleConsignor, nil), CashFlowInput{Lines: lines})
	want := []CashItem{{"Penerimaan penjualan", 33}, {"Penerimaan utang lain-lain", 67}}
	if got := items(flow, ActivityOperating); !reflect.DeepEqual(got, want) {
		t.Fatalf("operating = %+v, want %+v", got, want)
	}
}

func TestFR_AKT_22_TransferBetweenCashIsNotAFlow(t *testing.T) {
	flow := CashFlowOf(ChartOf(RoleConsignor, nil), CashFlowInput{Beginning: 500, Lines: cashLines(
		auto(NewBuilder().Move(Bank, Cash, 200, "")), auto(NewBuilder().Move("1102.01", Bank, 100, "")),
	)})
	if flow.NetChange != 0 || flow.Ending != 500 {
		t.Fatalf("flow = %+v", flow)
	}
	for _, activity := range flow.Activities {
		if len(activity.Items) != 0 {
			t.Fatalf("%s items = %+v", activity.Kind, activity.Items)
		}
	}
}

func TestFR_AKT_22_OpeningEntryAddsToBeginning(t *testing.T) {
	opening := cashEntry{kind: KindOpening, journal: NewBuilder().Move(Cash, OwnerCapital, 700, "").Move(Bank, OwnerCapital, 300, "")}
	flow := CashFlowOf(ChartOf(RoleStore, nil), CashFlowInput{Beginning: 100, Lines: cashLines(opening)})
	if flow.Beginning != 1_100 || flow.NetChange != 0 || flow.Ending != 1_100 {
		t.Fatalf("flow = %+v", flow)
	}
	if got := CashBalance([]AccountBalance{{Code: Cash, Debit: 700}, {Code: "1102.01", Debit: 400, Credit: 100}, {Code: OwnerCapital, Credit: 900}}); got != 1_000 {
		t.Fatalf("cash balance = %d", got)
	}
}

func TestFR_AKT_22_LabelKeepsAcronyms(t *testing.T) {
	chart := ChartOf(RoleConsignor, []CustomAccount{{Code: "6199.01", ParentCode: "6199", Name: "BPJS karyawan", IsActive: true}})
	cases := []struct {
		code     string
		isInflow bool
		want     string
	}{
		{"6105", false, "Pembayaran beban listrik, air, dan gas"},
		{"6199.01", false, "Pembayaran BPJS karyawan"},
		{"1401", true, "Penerimaan uang muka dan biaya dibayar di muka"},
		{"1504", false, "Pembelian aset tetap"},
		{"3102.01", false, "Pengambilan prive"},
	}
	for _, testCase := range cases {
		if got := labelOf(chart, testCase.code, testCase.isInflow); got != testCase.want {
			t.Errorf("%s = %q, want %q", testCase.code, got, testCase.want)
		}
	}
	if activityOf("1509") != ActivityInvesting || activityOf("3102.01") != ActivityFinancing || activityOf("6105") != ActivityOperating {
		t.Fatal("activity mapping")
	}
}
