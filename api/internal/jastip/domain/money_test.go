package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

var caseJ1Terms = Terms{
	FeeModel: FeePercent, FeeBPS: 1000, ShippingModel: ShipCapped, ShippingEstimate: 45_000, ShippingCap: 55_000,
	DepositBPS: 5000, CompensationBPS: 1000,
}

func caseJ1Lines() []Line {
	return []Line{
		{Qty: 3, Estimate: 25_000, Cap: 28_000, Bought: 3, LineTotal: 78_000, IsBought: true},
		{Qty: 2, Estimate: 30_000, Cap: 35_000, Bought: 2, LineTotal: 72_000, IsBought: true},
		{Qty: 1, Estimate: 55_000, Cap: 60_000},
	}
}

func TestJ1_EstimateMaxDepositAndFinalBill(t *testing.T) {
	estimate := EstimateOf(caseJ1Lines(), caseJ1Terms, HandExpedit, SchemeDeposit)
	want := Estimate{Goods: 190_000, Fee: 19_000, Shipping: 45_000, Total: 254_000, Max: 290_400, Upfront: 127_000}
	if estimate != want {
		t.Fatalf("estimate = %+v, want %+v", estimate, want)
	}
	bill := BillOf(caseJ1Lines(), caseJ1Terms, HandExpedit, 48_000)
	if bill != (Bill{Goods: 150_000, Fee: 15_000, Shipping: 48_000, Total: 213_000}) {
		t.Fatalf("bill = %+v", bill)
	}
	if balance := bill.Total - estimate.Upfront; balance != 86_000 {
		t.Fatalf("balance = %d, want 86000", balance)
	}
}

func TestJ2_MeetupOnlyChipsBoughtRefunds41200(t *testing.T) {
	lines := caseJ1Lines()
	lines[1].IsBought = false
	bill := BillOf(lines, caseJ1Terms, HandMeetup, 0)
	if bill.Total != 85_800 || 127_000-bill.Total != 41_200 {
		t.Fatalf("bill = %+v", bill)
	}
}

func TestJ3_AND_J4_FeeRounding(t *testing.T) {
	percent := BillOf([]Line{{Bought: 1, LineTotal: 33_335, IsBought: true}}, Terms{FeeModel: FeePercent, FeeBPS: 1000}, HandMeetup, 0)
	if percent.Fee != 3_334 {
		t.Fatalf("J3 fee = %d", percent.Fee)
	}
	perUnit := BillOf([]Line{{Bought: 3, LineTotal: 1, IsBought: true}, {Bought: 2, LineTotal: 1, IsBought: true}}, Terms{FeeModel: FeePerUnit, FeePerUnit: 5_000}, HandMeetup, 0)
	if perUnit.Fee != 25_000 {
		t.Fatalf("J4 fee = %d", perUnit.Fee)
	}
}

func TestJ5_DefaultWithholdsFeeAndCompensation(t *testing.T) {
	bill := BillOf(caseJ1Lines(), caseJ1Terms, HandExpedit, 48_000)
	settlement := DefaultSettlement(bill, 127_000, caseJ1Terms.CompensationBPS)
	if settlement != (Default{Fee: 15_000, Compensation: 15_000, Withheld: 30_000, Refund: 97_000}) {
		t.Fatalf("default = %+v", settlement)
	}
}

func TestBR_JST_51_DefaultWithholdsFeeFirstWhenPaidIsSmall(t *testing.T) {
	bill := BillOf(caseJ1Lines(), caseJ1Terms, HandExpedit, 48_000)
	settlement := DefaultSettlement(bill, 20_000, caseJ1Terms.CompensationBPS)
	if settlement != (Default{Fee: 15_000, Compensation: 5_000, Withheld: 20_000, Refund: 0}) {
		t.Fatalf("default = %+v", settlement)
	}
}

func TestJ6_LockedShippingDifference(t *testing.T) {
	if ShippingRefund(48_000, 46_000) != 2_000 || !CanWaiveShippingRefund(2_000) || ShippingRefund(48_000, 50_000) != 0 {
		t.Fatal("J6 shipping refund rules broken")
	}
}

func TestJ7_NothingBoughtZeroBill(t *testing.T) {
	lines := caseJ1Lines()
	lines[0].IsBought, lines[1].IsBought = false, false
	bill := BillOf(lines, caseJ1Terms, HandExpedit, 48_000)
	if bill != (Bill{}) || 127_000-bill.Total != 127_000 {
		t.Fatalf("bill = %+v", bill)
	}
}

func TestBR_JST_19_DefaultCapRoundsUpToThousand(t *testing.T) {
	cases := map[int64]int64{25_000: 28_000, 30_000: 33_000, 55_000: 61_000, 12_345: 14_000}
	for estimate, want := range cases {
		if got := DefaultCap(estimate); got != want {
			t.Errorf("cap(%d) = %d, want %d", estimate, got, want)
		}
	}
}

func TestEC_34_AND_BR_JST_02_TrustLimitExactlyAtLimit(t *testing.T) {
	limit := TrustLimit(1)
	if err := CheckTrust(873_000, 127_000, limit); err != nil {
		t.Fatalf("exactly at limit rejected: %v", err)
	}
	var rule kernel.RuleError
	if err := CheckTrust(874_000, 127_000, limit); !errors.As(err, &rule) || rule.Code != "TRUST_LIMIT_REACHED" {
		t.Fatalf("over limit err = %v", err)
	}
}

func TestBR_JST_07_SessionValidation(t *testing.T) {
	now := time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	valid := SessionInput{
		Title: "Jastip Malang ke Jakarta", OrderDeadline: now.Add(48 * time.Hour), ShopStart: now.Add(72 * time.Hour),
		ShopEnd: now.Add(96 * time.Hour), ArriveFrom: now.Add(120 * time.Hour), ArriveTo: now.Add(168 * time.Hour),
		Handover: HandExpedit, Schemes: []string{SchemeDeposit}, Terms: caseJ1Terms, OrderQuota: 15, UnitQuota: 100,
	}
	if fields := ValidateSession(valid, now); len(fields) != 0 {
		t.Fatalf("valid session rejected: %v", fields)
	}
	invalid := valid
	invalid.Schemes = []string{SchemeOnHand}
	invalid.OrderDeadline = now.Add(30 * time.Minute)
	if fields := ValidateSession(invalid, now); len(fields) != 2 {
		t.Fatalf("fields = %v, want deadline and scheme", fields)
	}
}
