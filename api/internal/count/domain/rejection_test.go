package domain

import (
	"errors"
	"testing"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

func TestDSP_15_3_CountRejectionBounds(t *testing.T) {
	roti := RejectionLine{ProductKey: "roti", Recorded: 20, Remaining: 2, Returned: 2}
	cases := []struct {
		name      string
		reason    string
		proposal  map[string]int64
		isBounded bool
		wantErr   bool
	}{
		{"dikembalikan 1 dari 2 berbatas", RejectReturnedQty, map[string]int64{"roti": 1}, true, false},
		{"dikembalikan melebihi catatan ditolak", RejectReturnedQty, map[string]int64{"roti": 3}, false, true},
		{"usulan sama dengan catatan ditolak", RejectReturnedQty, map[string]int64{"roti": 2}, false, true},
		{"alasan keliru dua unit berbatas", RejectReturnReason, map[string]int64{"roti": 2}, true, false},
		{"sisa sama dengan catatan ditolak", RejectRemainingQty, map[string]int64{"roti": 2}, false, true},
		{"sisa di bawah dikembalikan ditolak", RejectRemainingQty, map[string]int64{"roti": 1}, false, true},
		{"produk asing ditolak", RejectReturnedQty, map[string]int64{"kue": 1}, false, true},
		{"lainnya selalu berjenis nilai", RejectOther, map[string]int64{}, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ClassifyRejection(tc.reason, []RejectionLine{roti}, tc.proposal)
			if (err != nil) != tc.wantErr || got != tc.isBounded {
				t.Fatalf("ClassifyRejection = %v, %v", got, err)
			}
		})
	}
}

func TestDSP_15_3_RemainingWithinTwoUnitsOrTenPercent(t *testing.T) {
	line := RejectionLine{ProductKey: "kue", Recorded: 50, Remaining: 20}
	near, err := ClassifyRejection(RejectRemainingQty, []RejectionLine{line}, map[string]int64{"kue": 15})
	if err != nil || !near {
		t.Fatalf("five of fifty = %v, %v, want bounded", near, err)
	}
	far, err := ClassifyRejection(RejectRemainingQty, []RejectionLine{line}, map[string]int64{"kue": 10})
	if err != nil || far {
		t.Fatalf("ten of fifty = %v, %v, want value", far, err)
	}
	var invalid kernel.ValidationError
	if _, err := ClassifyRejection(RejectRemainingQty, []RejectionLine{line}, map[string]int64{"kue": 51}); !errors.As(err, &invalid) {
		t.Fatalf("above recorded = %v, want validation error", err)
	}
}
