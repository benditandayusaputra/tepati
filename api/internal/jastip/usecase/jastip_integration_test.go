//go:build integration

package usecase_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	jastipdocuments "github.com/benditandayusaputra/tepati/api/internal/jastip/adapter/documents"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	ledgerusecase "github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var jastipNow = time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)

type harness struct {
	t        *testing.T
	ctx      context.Context
	pool     *pgxpool.Pool
	clock    *testkit.ManualClock
	seed     testkit.Seeder
	jastip   *usecase.Service
	ledger   *ledgerusecase.Service
	jastiper usecase.Actor
	code     string
	session  uuid.UUID
	items    []uuid.UUID
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	clock := testkit.NewClock(jastipNow)
	h := &harness{t: t, ctx: context.Background(), pool: pool, clock: clock, seed: testkit.Seeder{T: t, Pool: pool, At: jastipNow}}
	ops := testkit.NewOperations(t, pool, clock)
	h.jastip, h.ledger = ops.Jastip, ops.Ledger
	h.jastip.Publisher = jastipdocuments.Publisher{Service: testkit.NewDocuments(t, pool, clock)}
	h.jastiper = usecase.Actor{UserID: h.seed.User("Laras Pratiwi")}
	h.seed.Organization(testkit.Organization{Owner: h.jastiper.UserID, Type: "JASTIPER", Name: "Jastip Mbak Laras", CityCode: testkit.CitySemarang})
	return h
}

func signer(userID uuid.UUID) usecase.Signer {
	return usecase.Signer{UserID: userID, IsVerified: true, HasFreshStepUp: true, StepUpMethod: "PASSWORD"}
}

type sessionSpec struct {
	handover string
	scheme   string
	quota    int
	items    map[string]int64
	order    []string
}

func (h *harness) openSession(spec sessionSpec) {
	h.t.Helper()
	sessionID := h.draftSession(spec)
	if err := h.jastip.Open(h.ctx, signer(h.jastiper.UserID), sessionID); err != nil {
		h.t.Fatalf("open session: %v", err)
	}
	detail, _, err := h.jastip.SessionDetail(h.ctx, h.jastiper, sessionID)
	if err != nil {
		h.t.Fatal(err)
	}
	h.session, h.code = sessionID, detail.Session.Code
}

func (h *harness) draftSession(spec sessionSpec) uuid.UUID {
	h.t.Helper()
	input := usecase.SessionInput{SessionInput: domain.SessionInput{
		Title: "Jastip Malang ke Jakarta", OrderDeadline: jastipNow.Add(2 * time.Hour), ShopStart: jastipNow.Add(3 * time.Hour),
		ShopEnd: jastipNow.Add(27 * time.Hour), ArriveFrom: time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC), ArriveTo: time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC),
		Handover: spec.handover, Schemes: []string{spec.scheme}, OrderQuota: spec.quota, UnitQuota: 100,
		Terms: domain.Terms{FeeModel: domain.FeePercent, FeeBPS: 1000, ShippingModel: domain.ShipCapped, ShippingEstimate: 45_000, ShippingCap: 55_000, DepositBPS: 5000, CompensationBPS: 1000},
	}, ApprovalMinutes: 60}
	sessionID, err := h.jastip.CreateSession(h.ctx, h.jastiper, input)
	if err != nil {
		h.t.Fatalf("create session: %v", err)
	}
	for _, name := range spec.order {
		itemID, err := h.jastip.AddItem(h.ctx, h.jastiper, usecase.Item{SessionID: sessionID, Name: name, Estimate: spec.items[name]})
		if err != nil {
			h.t.Fatalf("add item: %v", err)
		}
		h.items = append(h.items, itemID)
	}
	return sessionID
}

func caseJ1() sessionSpec {
	return sessionSpec{
		handover: domain.HandExpedit, scheme: domain.SchemeDeposit, quota: 15,
		items: map[string]int64{"Keripik Tempe 250 g": 25_000, "Apel 1 kg": 30_000, "Strudel": 55_000},
		order: []string{"Keripik Tempe 250 g", "Apel 1 kg", "Strudel"},
	}
}

func (h *harness) order(buyer uuid.UUID, lines []usecase.OrderLineInput, scheme string) (uuid.UUID, error) {
	return h.jastip.PlaceOrder(h.ctx, signer(buyer), usecase.OrderInput{Code: h.code, Scheme: scheme, Address: "Jl. Contoh No. 2, Jakarta", Lines: lines})
}

func (h *harness) pay(buyer, orderID uuid.UUID) uuid.UUID {
	h.t.Helper()
	proof := h.seed.EvidenceFile(buyer, filesdomain.SourceCamera)
	paymentID, err := h.jastip.Pay(h.ctx, usecase.Actor{UserID: buyer}, usecase.PaymentInput{OrderID: orderID, Method: "BANK_TRANSFER", ProofFileID: &proof})
	if err != nil {
		h.t.Fatalf("pay: %v", err)
	}
	return paymentID
}

func (h *harness) view(actor usecase.Actor, orderID uuid.UUID) usecase.OrderView {
	h.t.Helper()
	view, err := h.jastip.OrderFor(h.ctx, actor, orderID)
	if err != nil {
		h.t.Fatal(err)
	}
	return view
}

func isRule(err error, code string) bool {
	var rule kernel.RuleError
	return errors.As(err, &rule) && rule.Code == code
}

func TestEC_33_TwoBuyersRaceForLastQuota(t *testing.T) {
	h := newHarness(t)
	spec := caseJ1()
	spec.quota = 1
	h.openSession(spec)
	buyers := []uuid.UUID{h.seed.User("Dimas Saputra"), h.seed.User("Ayu Lestari")}
	results := make([]error, len(buyers))
	var wait sync.WaitGroup
	for index, buyer := range buyers {
		wait.Add(1)
		go func() {
			defer wait.Done()
			_, results[index] = h.order(buyer, []usecase.OrderLineInput{{ItemID: h.items[0], Qty: 1}}, domain.SchemeDeposit)
		}()
	}
	wait.Wait()
	succeeded, rejected := 0, 0
	for _, err := range results {
		switch {
		case err == nil:
			succeeded++
		case isRule(err, "QUOTA_FULL"):
			rejected++
		default:
			t.Fatalf("unexpected err: %v", err)
		}
	}
	if succeeded != 1 || rejected != 1 {
		t.Fatalf("succeeded %d rejected %d", succeeded, rejected)
	}
}

func TestEC_34_DepositBeyondTrustLimitRejected(t *testing.T) {
	h := newHarness(t)
	h.openSession(sessionSpec{handover: domain.HandMeetup, scheme: domain.SchemeFull, quota: 15, items: map[string]int64{"Tas kulit": 600_000}, order: []string{"Tas kulit"}})
	first := h.seed.User("Dimas Saputra")
	orderID, err := h.order(first, []usecase.OrderLineInput{{ItemID: h.items[0], Qty: 1}}, domain.SchemeFull)
	if err != nil {
		t.Fatal(err)
	}
	h.pay(first, orderID)
	_, err = h.order(h.seed.User("Ayu Lestari"), []usecase.OrderLineInput{{ItemID: h.items[0], Qty: 1}}, domain.SchemeFull)
	if !isRule(err, "TRUST_LIMIT_REACHED") {
		t.Fatalf("second order err = %v", err)
	}
}

func TestBR_JST_13_OtherJastiperAndStrangerGetNotFound(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := h.seed.User("Dimas Saputra")
	orderID, err := h.order(buyer, []usecase.OrderLineInput{{ItemID: h.items[0], Qty: 1}}, domain.SchemeDeposit)
	if err != nil {
		t.Fatal(err)
	}
	stranger := usecase.Actor{UserID: h.seed.User("Orang Lain")}
	if _, err := h.jastip.OrderFor(h.ctx, stranger, orderID); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("stranger reads order: %v", err)
	}
	if _, _, err := h.jastip.SessionDetail(h.ctx, stranger, h.session); err == nil {
		t.Fatal("stranger reads session detail")
	}
}
