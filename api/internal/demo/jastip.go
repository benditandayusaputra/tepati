package demo

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	jastipdomain "github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	jastipusecase "github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

const (
	dayLength          = 24 * time.Hour
	sessionQuota       = 15
	sessionUnitQuota   = 100
	feeBPS             = 1000
	depositBPS         = 5000
	compensationBPS    = 1000
	shippingEstimate   = 45_000
	shippingCap        = 55_000
	approvalMinutes    = 60
	approvalDayMinutes = 24 * 60
	passwordStepUp     = "PASSWORD"
	buyerAddress       = "Jl. Contoh No. 2, Kebayoran Baru"
	friendAddress      = "Jl. Contoh No. 5, Gubeng"
)

type catalogEntry struct {
	name     string
	place    string
	estimate int64
}

type sessionPlan struct {
	title           string
	description     string
	created         time.Time
	deadline        time.Time
	shopStart       time.Time
	shopEnd         time.Time
	arriveFrom      time.Time
	arriveTo        time.Time
	approvalMinutes int
}

type openedSession struct {
	id    uuid.UUID
	code  string
	items []uuid.UUID
}

var malangCatalog = []catalogEntry{
	{"Apel Malang 1 kg", "Pasar Batu", 30_000},
	{"Keripik Tempe 250 g", "Sanan", 25_000},
	{"Strudel Apel", "Toko oleh-oleh Batu", 55_000},
}

func (s *seeder) runJastip() error {
	for _, step := range []func() error{s.finishedSession, s.shoppingSession, s.openJastip} {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) openJastip() error {
	now := s.Today
	session, err := s.openSession(sessionPlan{
		title: "Jastip oleh-oleh Malang ke Jakarta", description: "Belanja oleh-oleh khas Malang dan Batu, dikirim ke Jakarta.",
		created: now, deadline: now.Add(3 * dayLength), shopStart: now.Add(4 * dayLength), shopEnd: now.Add(5 * dayLength),
		arriveFrom: now.Add(6 * dayLength), arriveTo: now.Add(8 * dayLength), approvalMinutes: approvalMinutes,
	})
	if err != nil {
		return err
	}
	if _, err := s.placeOrder(session, s.cast.buyer, []int64{2, 1, 0}); err != nil {
		return err
	}
	friendOrder, err := s.placeOrder(session, s.cast.friend, []int64{0, 2, 1})
	if err != nil {
		return err
	}
	_, err = s.pay(s.cast.friend, friendOrder)
	return err
}

func (s *seeder) openSession(plan sessionPlan) (openedSession, error) {
	return s.openSessionOf(s.cast.jastiper.userID, malangCatalog, plan)
}

func (s *seeder) openSessionOf(ownerID uuid.UUID, catalog []catalogEntry, plan sessionPlan) (openedSession, error) {
	s.Clock.Set(plan.created)
	jastiper := jastipusecase.Actor{UserID: ownerID}
	sessionID, err := s.Services.Jastip.CreateSession(s.ctx, jastiper, sessionInputOf(plan))
	if err != nil {
		return openedSession{}, fmt.Errorf("create jastip session: %w", err)
	}
	session := openedSession{id: sessionID, items: make([]uuid.UUID, 0, len(catalog))}
	for _, entry := range catalog {
		id, err := s.Services.Jastip.AddItem(s.ctx, jastiper, jastipusecase.Item{
			SessionID: sessionID, Name: entry.name, Place: entry.place, Estimate: entry.estimate,
		})
		if err != nil {
			return openedSession{}, fmt.Errorf("add jastip item: %w", err)
		}
		session.items = append(session.items, id)
	}
	if err := s.Services.Jastip.Open(s.ctx, signerOf(ownerID), sessionID); err != nil {
		return openedSession{}, fmt.Errorf("open jastip session: %w", err)
	}
	detail, _, err := s.Services.Jastip.SessionDetail(s.ctx, jastiper, sessionID)
	session.code = detail.Session.Code
	return session, err
}

func sessionInputOf(plan sessionPlan) jastipusecase.SessionInput {
	return jastipusecase.SessionInput{SessionInput: jastipdomain.SessionInput{
		Title: plan.title, OrderDeadline: plan.deadline, ShopStart: plan.shopStart, ShopEnd: plan.shopEnd,
		ArriveFrom: plan.arriveFrom, ArriveTo: plan.arriveTo, Handover: jastipdomain.HandExpedit,
		Schemes: []string{jastipdomain.SchemeDeposit}, OrderQuota: sessionQuota, UnitQuota: sessionUnitQuota,
		Terms: jastipdomain.Terms{
			FeeModel: jastipdomain.FeePercent, FeeBPS: feeBPS, ShippingModel: jastipdomain.ShipCapped, ShippingEstimate: shippingEstimate,
			ShippingCap: shippingCap, DepositBPS: depositBPS, CompensationBPS: compensationBPS,
		},
	}, Description: plan.description, ApprovalMinutes: plan.approvalMinutes}
}

func (s *seeder) placeOrder(session openedSession, buyer uuid.UUID, quantities []int64) (uuid.UUID, error) {
	lines := []jastipusecase.OrderLineInput{}
	for index, qty := range quantities {
		if qty > 0 {
			lines = append(lines, jastipusecase.OrderLineInput{ItemID: session.items[index], Qty: qty})
		}
	}
	address := buyerAddress
	if buyer == s.cast.friend {
		address = friendAddress
	}
	orderID, err := s.Services.Jastip.PlaceOrder(s.ctx, signerOf(buyer), jastipusecase.OrderInput{
		Code: session.code, Scheme: jastipdomain.SchemeDeposit, Address: address, Lines: lines,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("place jastip order: %w", err)
	}
	return orderID, nil
}

func signerOf(userID uuid.UUID) jastipusecase.Signer {
	return jastipusecase.Signer{UserID: userID, IsVerified: true, HasFreshStepUp: true, StepUpMethod: passwordStepUp}
}
