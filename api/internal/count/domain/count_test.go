package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

var roti = Terms{PricingModel: "FIXED_DEPOSIT", RetailPrice: 2000, DepositPrice: 1750}

func date(day int) *time.Time {
	at := time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)
	return &at
}

func TestBR_CNT_08_ExampleSection13(t *testing.T) {
	batches := []Batch{{Key: "B1", ExpiresOn: date(3), Remaining: 20, Terms: roti}}
	line := Line{ProductKey: "roti", Expected: 20, Remaining: 2, Returned: 2, ReturnReason: ReasonUnsold}
	if err := ValidateLine(0, line, 20); err != nil {
		t.Fatal(err)
	}
	result, err := Allocate(line, batches)
	if err != nil {
		t.Fatal(err)
	}
	want := Money{Gross: 36000, Store: 4500, Consignor: 31500}
	if result.Sold != 18 || result.Total != want || result.Returns[0].Qty != 2 {
		t.Fatalf("result = %+v", result)
	}
}

func TestBR_CNT_FEFOAcrossBatches(t *testing.T) {
	batches := []Batch{
		{Key: "B2", ExpiresOn: date(20), Remaining: 12, Terms: roti},
		{Key: "B1", ExpiresOn: date(10), Remaining: 5, Terms: roti},
	}
	line := Line{Expected: 17, Remaining: 9, Returned: 4, ReturnReason: ReasonUnsold}
	result, err := Allocate(line, batches)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Sales) != 2 || result.Sales[0].BatchKey != "B1" || result.Sales[0].Qty != 5 || result.Sales[1].Qty != 3 {
		t.Fatalf("sales = %+v", result.Sales)
	}
	if len(result.Returns) != 1 || result.Returns[0].BatchKey != "B2" || result.Returns[0].Qty != 4 {
		t.Fatalf("returns = %+v", result.Returns)
	}
}

func TestBR_CNT_01_02_LineRules(t *testing.T) {
	cases := []struct {
		name string
		line Line
		want error
		code string
	}{
		{"sisa sama dengan stok", Line{Expected: 20, Remaining: 20}, nil, ""},
		{"EC-11 sisa melebihi stok", Line{Expected: 20, Remaining: 21}, ErrExceedsStock, ""},
		{"stok berubah sejak dibuka", Line{Expected: 19, Remaining: 2}, ErrStockChanged, ""},
		{"kembali melebihi sisa", Line{Expected: 20, Remaining: 2, Returned: 3, ReturnReason: ReasonUnsold}, nil, "RETURNED_ABOVE_REMAINING"},
		{"kembali tanpa alasan", Line{Expected: 20, Remaining: 2, Returned: 1}, nil, "RETURN_REASON_REQUIRED"},
		{"BR-CNT-11 musnah sebelum 72 jam", Line{Expected: 20, Remaining: 2, Returned: 2, ReturnReason: ReasonDisposed}, ErrDisposal, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateLine(0, tc.line, 20)
			var validation kernel.ValidationError
			switch {
			case tc.code != "":
				if !errors.As(err, &validation) || validation.Fields[0].Code != tc.code {
					t.Fatalf("err = %v, want field code %s", err, tc.code)
				}
			case !errors.Is(err, tc.want):
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestBR_CNT_15_StoreFaultExpiryIsPaid(t *testing.T) {
	batches := []Batch{{Key: "B1", ExpiresOn: date(2), Remaining: 6, Terms: roti}}
	line := Line{Expected: 6, Remaining: 6, Returned: 6, ReturnReason: ReasonExpiredStoreSide}
	result, err := Allocate(line, batches)
	if err != nil {
		t.Fatal(err)
	}
	if result.Sold != 0 || len(result.Sales) != 1 || !result.Sales[0].StoreFault || result.Total.Consignor != 10500 {
		t.Fatalf("result = %+v", result)
	}
}

func TestBR_STL_04_MoneyPerModel(t *testing.T) {
	keripik := Terms{PricingModel: ModelCommission, RetailPrice: 15000, CommissionBPS: 2000}
	if got := MoneyOf(keripik, 27); got != (Money{Gross: 405000, Store: 81000, Consignor: 324000}) {
		t.Fatalf("keripik = %+v", got)
	}
}
