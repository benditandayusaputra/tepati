package domain

import (
	"strings"
	"testing"
)

func notesFor(role Role, toDate []AccountBalance) NotesInput {
	return NotesInput{
		Book:  NotesBook{Name: "Usaha Uji", Address: "Jl. Pandanaran 12", TaxpayerForm: TaxpayerIndividual, Method: MethodStraightLine, Role: role},
		Chart: ChartOf(role, nil), ToDate: toDate,
		Deposits:  []SessionAmount{{Code: "SBY-1124", Title: "Titip oleh-oleh Surabaya", Amount: 127_000}},
		Consigned: []ConsignedGoods{{ConsignorName: "Roti Mas Anton", Units: 18, RetailValue: 36_000}},
	}
}

func TestFR_AKT_14_NotesFollow18A8PerRole(t *testing.T) {
	cases := []struct {
		role                      Role
		policies                  int
		hasDeposits, hasConsigned bool
	}{
		{RoleConsignor, 8, false, false},
		{RoleStore, 6, false, true},
		{RoleJastiper, 7, true, false},
	}
	for _, testCase := range cases {
		notes := NotesOf(notesFor(testCase.role, []AccountBalance{{Code: BuyerDeposits, Credit: 127_000}, {Code: Cash, Debit: 127_000}}))
		if len(notes.Policies) != testCase.policies || (len(notes.Deposits) > 0) != testCase.hasDeposits || (len(notes.Consigned) > 0) != testCase.hasConsigned {
			t.Errorf("%s: policies %d deposits %v consigned %v", testCase.role, len(notes.Policies), notes.Deposits, notes.Consigned)
		}
		if !strings.Contains(notes.Policies[2], "garis lurus") || notes.General.FormLabel != "Orang pribadi" || notes.Statement == "" {
			t.Errorf("%s: general %+v policy %q", testCase.role, notes.General, notes.Policies[2])
		}
		if len(notes.Cash) != 1 || notes.Cash[0].Name != "Kas" || notes.Cash[0].Amount != 127_000 {
			t.Errorf("%s: cash %+v", testCase.role, notes.Cash)
		}
	}
}

func TestFR_AKT_14_FixedAssetMovementFromBalances(t *testing.T) {
	input := notesFor(RoleConsignor, []AccountBalance{{Code: "1503", Debit: 6_000_000}, {Code: AccumDepreciation, Credit: 250_000}})
	input.Before = []AccountBalance{{Code: "1503", Debit: 6_000_000}, {Code: AccumDepreciation, Credit: 125_000}}
	input.InPeriod = []AccountBalance{{Code: AccumDepreciation, Credit: 125_000}}
	movement := NotesOf(input).FixedAssets
	if len(movement.Rows) != 1 || movement.Rows[0] != (AssetCostRow{Code: "1503", Name: "Peralatan dan mesin", Opening: 6_000_000, Closing: 6_000_000}) {
		t.Fatalf("rows = %+v", movement.Rows)
	}
	if movement.Accumulated != (AccumulatedMovement{Opening: 125_000, Depreciation: 125_000, Closing: 250_000}) || movement.BookValue != 5_750_000 {
		t.Fatalf("movement = %+v", movement)
	}
}

func TestFR_AKT_14_StoreInventoryRemainderRow(t *testing.T) {
	input := notesFor(RoleConsignor, []AccountBalance{{Code: GoodsAtStores, Debit: 3_000}, {Code: FinishedGoods, Debit: 25_820}, {Code: RawMaterials}})
	input.StoreInventory = []PartnerAmount{{Name: "Warung Bu Sri", Amount: 2_582}}
	inventory := NotesOf(input).Inventory
	if len(inventory) != 3 || inventory[0].Code != FinishedGoods {
		t.Fatalf("inventory = %+v", inventory)
	}
	if inventory[1].Location != "Warung Bu Sri" || inventory[1].Amount != 2_582 || inventory[2].Location != "Tanpa mitra" || inventory[2].Amount != 418 {
		t.Fatalf("store rows = %+v", inventory[1:])
	}
}

func TestFR_AKT_14_DepositsWithoutSessionRemainderRow(t *testing.T) {
	notes := NotesOf(notesFor(RoleJastiper, []AccountBalance{{Code: BuyerDeposits, Credit: 150_000}, {Code: "2104.01", Credit: 10_000}}))
	if len(notes.Deposits) != 2 || notes.Deposits[1].Title != "Tanpa sesi" || notes.Deposits[1].Amount != 33_000 {
		t.Fatalf("deposits = %+v", notes.Deposits)
	}
	exact := NotesOf(notesFor(RoleJastiper, []AccountBalance{{Code: BuyerDeposits, Credit: 127_000}}))
	if len(exact.Deposits) != 1 {
		t.Fatalf("exact deposits = %+v", exact.Deposits)
	}
}
