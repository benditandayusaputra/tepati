package domain

import (
	"strings"
	"testing"
	"time"
)

var endingNow = time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC)

func Test17_13_CancelKindPerPartyAndStatus(t *testing.T) {
	later, earlier := endingNow.Add(time.Hour), endingNow.Add(-time.Hour)
	cases := []struct {
		name  string
		facts CancelFacts
		want  string
	}{
		{"pemesan sebelum belanja tanpa barang terbeli", CancelFacts{IsBuyer: true, Status: OrderActive, ShopStart: later, LateFrom: later, Now: endingNow}, CancelByBuyer},
		{"pemesan menunggu pembayaran awal", CancelFacts{IsBuyer: true, Status: OrderAgreed, ShopStart: later, LateFrom: later, Now: endingNow}, CancelByBuyer},
		{"pemesan setelah belanja mulai tidak bisa", CancelFacts{IsBuyer: true, Status: OrderActive, ShopStart: earlier, LateFrom: later, Now: endingNow}, ""},
		{"pemesan dengan barang terbeli tidak bisa", CancelFacts{IsBuyer: true, Status: OrderActive, HasBought: true, ShopStart: later, LateFrom: later, Now: endingNow}, ""},
		{"pemesan terlambat belum dikirim", CancelFacts{IsBuyer: true, Status: OrderFulfilling, HasBought: true, ShopStart: earlier, LateFrom: earlier, Now: endingNow}, CancelLate},
		{"pemesan terlambat sudah dikirim tidak bisa", CancelFacts{IsBuyer: true, Status: OrderFulfilling, IsShipped: true, ShopStart: earlier, LateFrom: earlier, Now: endingNow}, ""},
		{"jastiper sebelum ada barang terbeli", CancelFacts{Status: OrderActive, ShopStart: earlier, LateFrom: earlier, Now: endingNow}, CancelByJastiper},
		{"jastiper dengan barang terbeli tidak bisa", CancelFacts{Status: OrderActive, HasBought: true, ShopStart: later, LateFrom: later, Now: endingNow}, ""},
		{"jastiper setelah tagihan tidak bisa", CancelFacts{Status: OrderBilled, ShopStart: later, LateFrom: earlier, Now: endingNow}, ""},
		{"pesanan selesai tidak bisa", CancelFacts{IsBuyer: true, Status: OrderCompleted, ShopStart: later, LateFrom: earlier, Now: endingNow}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CancelKindOf(tc.facts); got != tc.want {
				t.Fatalf("kind = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBR_JST_50_LateFromIsArrivalPlusGraceInSessionZone(t *testing.T) {
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	got := LateFrom(time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC), jakarta)
	if want := time.Date(2026, 12, 8, 0, 0, 0, 0, jakarta); !got.Equal(want) {
		t.Fatalf("late from = %v, want %v", got, want)
	}
}

func TestBR_JST_51_DefaultOpensSevenDaysAfterApproval(t *testing.T) {
	approved := endingNow
	cases := []struct {
		name  string
		facts DefaultFacts
		want  bool
	}{
		{"sebelum 7 hari", DefaultFacts{Status: OrderFulfilling, Obligation: 86_000, BillApproved: &approved, Now: approved.Add(DefaultAfter - time.Minute)}, false},
		{"tepat 7 hari", DefaultFacts{Status: OrderFulfilling, Obligation: 86_000, BillApproved: &approved, Now: approved.Add(DefaultAfter)}, true},
		{"sudah lunas", DefaultFacts{Status: OrderFulfilling, BillApproved: &approved, Now: approved.Add(DefaultAfter)}, false},
		{"tagihan belum disetujui", DefaultFacts{Status: OrderBilled, Obligation: 86_000, Now: approved.Add(DefaultAfter)}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if CanDefault(tc.facts) != tc.want {
				t.Fatalf("can default, want %v", tc.want)
			}
		})
	}
}

func TestFR_JST_50_ReviewWindowThirtyDays(t *testing.T) {
	received := endingNow
	if !CanReview(OrderCompleted, &received, received.Add(ReviewWindow-time.Minute)) {
		t.Fatal("review must be open within 30 days")
	}
	if CanReview(OrderCompleted, &received, received.Add(ReviewWindow)) {
		t.Fatal("review must close after 30 days")
	}
	if CanReview(OrderDefaulted, &received, received) || CanReview(OrderCompleted, nil, received) {
		t.Fatal("only completed and received orders can be reviewed")
	}
}

func TestBR_JST_60_ReviewEditableForSevenDays(t *testing.T) {
	if !CanEditReview(endingNow, endingNow.Add(ReviewEditWindow-time.Minute)) || CanEditReview(endingNow, endingNow.Add(ReviewEditWindow)) {
		t.Fatal("review edit window must be 7 days")
	}
}

func TestBR_JST_61_RatingShownFromThreeReviews(t *testing.T) {
	if _, shown := RatingTenths(10, 2); shown {
		t.Fatal("rating must stay hidden below 3 reviews")
	}
	if tenths, shown := RatingTenths(47, 10); !shown || tenths != 47 {
		t.Fatalf("rating = %d, %v, want 47", tenths, shown)
	}
	if tenths, _ := RatingTenths(14, 3); tenths != 47 {
		t.Fatalf("rating of 14 stars over 3 = %d, want 47", tenths)
	}
}

func TestBR_JST_55_ReasonAndReplyLength(t *testing.T) {
	if ValidReason("ok") == nil || ValidReason(strings.Repeat("a", maxReason+1)) == nil || ValidReason("Salah pilih") != nil {
		t.Fatal("reason must be 3 to 500 characters")
	}
	if ValidReply("  ") == nil || ValidReply("Terima kasih.") != nil {
		t.Fatal("reply must be 1 to 500 characters")
	}
}
