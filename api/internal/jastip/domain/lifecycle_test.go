package domain

import (
	"testing"
	"time"
)

var lifecycleNow = time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)

func TestFR_JST_06_ActionsBeforeAndAfterShopStart(t *testing.T) {
	shopStart := lifecycleNow.Add(48 * time.Hour)
	cases := []struct {
		name   string
		facts  SessionFacts
		expect SessionActions
	}{
		{"sesi buka sebelum belanja bisa diubah, ditutup, dibatalkan", SessionFacts{Status: SessionOpen, ShopStart: shopStart, Now: lifecycleNow}, SessionActions{CanAdjust: true, CanClose: true, CanCancel: true}},
		{"sesi ditutup tetap bisa diubah dan dibatalkan", SessionFacts{Status: SessionClosed, ShopStart: shopStart, Now: lifecycleNow}, SessionActions{CanAdjust: true, CanCancel: true}},
		{"draf hanya bisa dibatalkan", SessionFacts{Status: SessionDraft, ShopStart: shopStart, Now: lifecycleNow}, SessionActions{CanCancel: true}},
		{"setelah belanja mulai tidak bisa diubah atau dibatalkan", SessionFacts{Status: SessionOpen, ShopStart: lifecycleNow, Now: lifecycleNow}, SessionActions{CanClose: true}},
		{"sesi berbelanja tanpa aksi", SessionFacts{Status: SessionShopping, ShopStart: shopStart, Now: lifecycleNow}, SessionActions{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ActionsOf(tc.facts); got != tc.expect {
				t.Fatalf("actions = %+v, want %+v", got, tc.expect)
			}
		})
	}
}

func Test17_13_SessionWithPurchasesCannotBeCancelled(t *testing.T) {
	facts := SessionFacts{Status: SessionOpen, ShopStart: lifecycleNow.Add(time.Hour), Now: lifecycleNow, HasPurchases: true}
	if ActionsOf(facts).CanCancel {
		t.Fatal("session with bought lines must not be cancellable")
	}
}

func adjustFacts() AdjustFacts {
	current := Limits{OrderDeadline: lifecycleNow.Add(24 * time.Hour), OrderQuota: 10, UnitQuota: 50}
	return AdjustFacts{Status: SessionOpen, Current: current, Next: current, ShopStart: lifecycleNow.Add(72 * time.Hour), Now: lifecycleNow}
}

func TestBR_JST_11_AdjustOnlyExtendsDeadlineAndRaisesQuota(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Limits)
		field  string
	}{
		{"tanpa perubahan sah", func(*Limits) {}, ""},
		{"batas pesan diperpanjang sah", func(l *Limits) { l.OrderDeadline = l.OrderDeadline.Add(24 * time.Hour) }, ""},
		{"batas pesan dimajukan ditolak", func(l *Limits) { l.OrderDeadline = l.OrderDeadline.Add(-time.Hour) }, "order_deadline"},
		{"batas pesan melewati mulai belanja ditolak", func(l *Limits) { l.OrderDeadline = l.OrderDeadline.Add(96 * time.Hour) }, "order_deadline"},
		{"kuota diturunkan ditolak", func(l *Limits) { l.OrderQuota = 9 }, "order_quota"},
		{"kuota unit di atas batas ditolak", func(l *Limits) { l.UnitQuota = maxUnitQuota + 1 }, "order_quota"},
		{"deskripsi terlalu panjang ditolak", func(l *Limits) { l.Description = string(make([]rune, maxDescription+1)) }, "description"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			facts := adjustFacts()
			tc.change(&facts.Next)
			fields := ValidateAdjust(facts)
			if tc.field == "" && len(fields) != 0 || tc.field != "" && (len(fields) != 1 || fields[0].Field != tc.field) {
				t.Fatalf("fields = %+v, want %q", fields, tc.field)
			}
		})
	}
}

func TestFR_JST_06_ClosedSessionReopensWhenWidened(t *testing.T) {
	facts := adjustFacts()
	facts.Status = SessionClosed
	if StatusAfterAdjust(facts) != SessionClosed {
		t.Fatal("unchanged limits must keep the session closed")
	}
	facts.Next.OrderQuota = 20
	if StatusAfterAdjust(facts) != SessionOpen {
		t.Fatal("raised quota must reopen the session")
	}
	facts.Now = facts.Next.OrderDeadline
	if StatusAfterAdjust(facts) != SessionClosed {
		t.Fatal("a passed deadline must keep the session closed")
	}
}

func TestFR_JST_09_DuplicateShiftsWholeDaysAndKeepsDurations(t *testing.T) {
	old := SessionInput{
		OrderDeadline: lifecycleNow.Add(-50 * time.Hour), ShopStart: lifecycleNow.Add(-26 * time.Hour), ShopEnd: lifecycleNow.Add(-2 * time.Hour),
		ArriveFrom: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), ArriveTo: time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC),
	}
	shifted := ShiftForDuplicate(old, lifecycleNow)
	if shifted.OrderDeadline.Before(lifecycleNow.Add(duplicateLead)) {
		t.Fatalf("deadline %v is before now + 24h", shifted.OrderDeadline)
	}
	days := shifted.OrderDeadline.Sub(old.OrderDeadline)
	if days != 4*24*time.Hour || shifted.ShopEnd.Sub(old.ShopEnd) != days || shifted.ArriveTo.Sub(old.ArriveTo) != days {
		t.Fatalf("shift = %v, input %+v, output %+v", days, old, shifted)
	}
	future := ShiftForDuplicate(shifted, lifecycleNow)
	if !future.OrderDeadline.Equal(shifted.OrderDeadline) || !future.ArriveTo.Equal(shifted.ArriveTo) {
		t.Fatal("a future schedule must stay unchanged")
	}
}

func TestBR_JST_35_ShoppingWindow(t *testing.T) {
	shopStart, shopEnd := lifecycleNow.Add(48*time.Hour), lifecycleNow.Add(72*time.Hour)
	cases := []struct {
		name   string
		now    time.Time
		isOpen bool
	}{
		{"lebih dari 24 jam sebelum belanja tertutup", shopStart.Add(-25 * time.Hour), false},
		{"24 jam sebelum belanja terbuka", shopStart.Add(-ShoppingLead), true},
		{"48 jam setelah belanja selesai terbuka", shopEnd.Add(UndecidedAfter), true},
		{"lewat 48 jam setelah belanja tertutup", shopEnd.Add(UndecidedAfter + time.Minute), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if ShoppingWindowOpen(shopStart, shopEnd, tc.now) != tc.isOpen {
				t.Fatalf("window at %v, want %v", tc.now, tc.isOpen)
			}
		})
	}
}
