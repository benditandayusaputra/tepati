//go:build integration

package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func (h *harness) secondJastiper() (usecase.Actor, uuid.UUID) {
	h.t.Helper()
	actor := usecase.Actor{UserID: h.seed.User("Bima Santoso")}
	orgID := h.seed.Organization(testkit.Organization{Owner: actor.UserID, Type: "JASTIPER", Name: "Jastip Bima", CityCode: testkit.CitySemarang})
	return actor, orgID
}

func (h *harness) slugOf(name string) string {
	h.t.Helper()
	var slug string
	h.must(h.pool.QueryRow(h.ctx, "SELECT slug FROM organizations WHERE name = $1", name).Scan(&slug))
	return slug
}

func (h *harness) openCodes(filter usecase.SessionFilter) map[string]bool {
	h.t.Helper()
	cards, err := h.jastip.OpenSessions(h.ctx, filter)
	h.must(err)
	codes := map[string]bool{}
	for _, card := range cards {
		codes[card.Session.Code] = true
	}
	return codes
}

func TestFR_JST_23_OrdersAcrossSessionsOnlyOwn(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := h.seed.User("Dimas Saputra")
	first := h.j1Order(buyer)
	h.items = nil
	h.openSession(caseJ1())
	h.clock.Set(jastipNow.Add(time.Minute))
	second := h.j1Order(buyer)
	other, _ := h.secondJastiper()
	orders, err := h.jastip.JastiperOrders(h.ctx, h.jastiper)
	h.must(err)
	if len(orders) != 2 || orders[0].ID != second || orders[1].ID != first || orders[0].BuyerName != "Dimas Saputra" {
		t.Fatalf("orders = %+v", orders)
	}
	if theirs, err := h.jastip.JastiperOrders(h.ctx, other); err != nil || len(theirs) != 0 {
		t.Fatalf("other jastiper sees %d orders, err %v", len(theirs), err)
	}
}

func TestFR_JST_24_ShoppingListHoldsActiveOrderLines(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	h.paidOrder(h.seed.User("Dimas Saputra"))
	h.j1Order(h.seed.User("Ayu Lestari"))
	list, err := h.jastip.ShoppingList(h.ctx, h.jastiper, h.session)
	h.must(err)
	if !list.IsRecordingOpen || len(list.Lines) != 3 || list.Lines[0].BuyerName != "Dimas Saputra" || list.Lines[0].OrderStatus != domain.OrderActive {
		t.Fatalf("list = %+v", list)
	}
	other, _ := h.secondJastiper()
	if _, err := h.jastip.ShoppingList(h.ctx, other, h.session); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("other jastiper err = %v", err)
	}
}

func TestFR_JST_33_MoneyListsPaymentsAndRefundsOwed(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	cancelled := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	cancelledID := h.paidOrder(cancelled.UserID)
	waiting := h.seed.User("Ayu Lestari")
	h.pay(waiting, h.j1Order(waiting))
	h.must(h.cancelOrder(cancelled, cancelledID))
	money, err := h.jastip.Money(h.ctx, h.jastiper)
	h.must(err)
	if len(money.RefundsOwed) != 1 || money.RefundsOwed[0].RefundOwed != 127_000 || money.RefundsOwed[0].Order.ID != cancelledID {
		t.Fatalf("refunds owed = %+v", money.RefundsOwed)
	}
	statuses := map[string]int{}
	for _, payment := range money.Payments {
		statuses[payment.Status]++
	}
	if len(money.Payments) != 2 || statuses[domain.PaymentPending] != 1 || money.Payments[0].BuyerName == "" {
		t.Fatalf("payments = %+v", money.Payments)
	}
}

func TestFR_JST_02_OrderHeldAddsUpToTrustMeter(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	defaulter := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	payer := h.seed.User("Ayu Lestari")
	keptID := h.paidOrder(payer)
	defaultedID := h.approvedJ1(defaulter)
	h.clock.Set(jastipNow.Add(domain.DefaultAfter))
	h.must(h.jastip.DeclareDefault(h.ctx, h.jastiper, defaultedID))
	h.refundAndConfirm(defaulter, defaultedID)
	orders, err := h.jastip.JastiperOrders(h.ctx, h.jastiper)
	h.must(err)
	var sum int64
	for _, order := range orders {
		sum += order.Held
	}
	money, err := h.jastip.Money(h.ctx, h.jastiper)
	h.must(err)
	if sum != h.dashboardHeld() || sum != 127_000 || len(money.HeldOrders) != 1 || money.HeldOrders[0].ID != keptID {
		t.Fatalf("held sum %d meter %d held orders %+v", sum, h.dashboardHeld(), money.HeldOrders)
	}
}

func TestFR_JST_13_SearchFiltersHandoverDepositTierArrival(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	expedition := h.code
	h.jastiper, _ = h.secondJastiper()
	h.items = nil
	h.openSession(sessionSpec{handover: domain.HandMeetup, scheme: domain.SchemeFull, quota: 5, items: map[string]int64{"Bakpia": 40_000}, order: []string{"Bakpia"}})
	_, err := h.pool.Exec(h.ctx, `UPDATE jastip_sessions SET arrive_to = '2026-12-04' WHERE id = $1`, h.session)
	h.must(err)
	arriveBy := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		filter usecase.SessionFilter
		want   map[string]bool
	}{
		{"tanpa saringan", usecase.SessionFilter{}, map[string]bool{expedition: true, h.code: true}},
		{"ketemuan", usecase.SessionFilter{Handover: domain.HandMeetup}, map[string]bool{h.code: true}},
		{"bisa bayar DP", usecase.SessionFilter{DepositOnly: true}, map[string]bool{expedition: true}},
		{"tingkat 2 ke atas", usecase.SessionFilter{MinTier: 2}, map[string]bool{}},
		{"tiba paling lambat 4 Desember", usecase.SessionFilter{ArriveBy: &arriveBy}, map[string]bool{h.code: true}},
		{"cari nama barang katalog", usecase.SessionFilter{Text: "bakpia"}, map[string]bool{h.code: true}},
		{"cari nama jastiper", usecase.SessionFilter{Text: "bima"}, map[string]bool{h.code: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := h.openCodes(tc.filter)
			if len(got) != len(tc.want) {
				t.Fatalf("codes = %v, want %v", got, tc.want)
			}
			for code := range tc.want {
				if !got[code] {
					t.Fatalf("codes = %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestBR_JST_10_FrozenJastiperSessionsHidden(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	_, err := h.pool.Exec(h.ctx, `INSERT INTO jastiper_profiles (organization_id, tier_since, frozen_at, frozen_reason, updated_at)
		SELECT id, $1, $1, 'Ada pengembalian dana lewat tempo', $1 FROM organizations WHERE name = 'Jastip Mbak Laras'
		ON CONFLICT (organization_id) DO UPDATE SET frozen_at = EXCLUDED.frozen_at`, jastipNow)
	h.must(err)
	if codes := h.openCodes(usecase.SessionFilter{}); len(codes) != 0 {
		t.Fatalf("frozen session listed: %v", codes)
	}
}

func TestBR_JST_10_FullSessionHidden(t *testing.T) {
	h := newHarness(t)
	spec := caseJ1()
	spec.quota = 1
	h.openSession(spec)
	h.j1Order(h.seed.User("Dimas Saputra"))
	public, err := h.jastip.Public(h.ctx, h.code)
	h.must(err)
	profile, err := h.jastip.Jastiper(h.ctx, h.slugOf("Jastip Mbak Laras"))
	h.must(err)
	if public.IsOpen || len(h.openCodes(usecase.SessionFilter{})) != 0 || len(profile.Sessions) != 0 {
		t.Fatalf("full session still open: %v, profile %d", public.IsOpen, len(profile.Sessions))
	}
	h.items = nil
	h.openSession(caseJ1())
	_, err = h.pool.Exec(h.ctx, `UPDATE jastip_sessions SET unit_quota = 3 WHERE id = $1`, h.session)
	h.must(err)
	_, err = h.order(h.seed.User("Ayu Lestari"), []usecase.OrderLineInput{{ItemID: h.items[0], Qty: 3}}, domain.SchemeDeposit)
	h.must(err)
	if public, err = h.jastip.Public(h.ctx, h.code); err != nil || public.IsOpen || len(h.openCodes(usecase.SessionFilter{})) != 0 {
		t.Fatalf("unit-full session still open: %v %v", public.IsOpen, err)
	}
}

func TestBR_JST_61_ProfileRatingNeedsThreeReviews(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	slug := h.slugOf("Jastip Mbak Laras")
	for index, rating := range []int{5, 4, 5} {
		buyer := usecase.Actor{UserID: h.seed.User([]string{"Dimas Saputra", "Ayu Lestari", "Rina Wati"}[index])}
		orderID := h.completeJ1(buyer)
		h.must(h.jastip.ReviewOrder(h.ctx, buyer, orderID, usecase.Review{Rating: rating, Comment: "Rapi."}))
		profile, err := h.jastip.Jastiper(h.ctx, slug)
		h.must(err)
		if index < domain.MinRatedReviews-1 && profile.Rating != nil {
			t.Fatalf("rating shown after %d reviews", index+1)
		}
		if len(profile.Reviews) != index+1 {
			t.Fatalf("reviews = %d", len(profile.Reviews))
		}
	}
	profile, err := h.jastip.Jastiper(h.ctx, slug)
	h.must(err)
	if profile.Rating == nil || profile.Rating.AverageTenths != 47 || profile.Rating.Count != 3 {
		t.Fatalf("rating = %+v", profile.Rating)
	}
}

func TestFR_JST_14_NearestSortShowsDistanceFromOrigin(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	origin := &kernel.Point{Latitude: -6.99, Longitude: 110.42}
	cards, err := h.jastip.OpenSessions(h.ctx, usecase.SessionFilter{Sort: "distance", Origin: origin})
	h.must(err)
	if len(cards) != 1 || cards[0].Place.DistanceMeters == nil || cards[0].Place.CityName == "" {
		t.Fatalf("cards = %+v", cards)
	}
	plain, err := h.jastip.OpenSessions(h.ctx, usecase.SessionFilter{})
	h.must(err)
	if plain[0].Place.DistanceMeters != nil {
		t.Fatalf("distance without origin = %v", *plain[0].Place.DistanceMeters)
	}
}
