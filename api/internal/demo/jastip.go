package demo

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	jastipdomain "github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	jastipusecase "github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

const (
	dayLength        = 24 * time.Hour
	sessionQuota     = 15
	sessionUnitQuota = 100
	feeBPS           = 1000
	depositBPS       = 5000
	compensationBPS  = 1000
	shippingEstimate = 45_000
	shippingCap      = 55_000
	approvalMinutes  = 60
	passwordStepUp   = "PASSWORD"
	buyerAddress     = "Jl. Contoh No. 2, Jakarta Selatan"
)

type catalogEntry struct {
	name     string
	place    string
	estimate int64
}

var malangCatalog = []catalogEntry{
	{"Apel Malang 1 kg", "Pasar Batu", 30_000},
	{"Keripik Tempe 250 g", "Sanan", 25_000},
	{"Strudel Apel", "Toko oleh-oleh Batu", 55_000},
}

func (s *seeder) openJastip() error {
	s.Clock.Set(s.Today)
	jastiper := jastipusecase.Actor{UserID: s.cast.jastiper.userID}
	sessionID, err := s.Services.Jastip.CreateSession(s.ctx, jastiper, s.sessionInput())
	if err != nil {
		return fmt.Errorf("create jastip session: %w", err)
	}
	items := make([]uuid.UUID, 0, len(malangCatalog))
	for _, entry := range malangCatalog {
		id, err := s.Services.Jastip.AddItem(s.ctx, jastiper, jastipusecase.Item{
			SessionID: sessionID, Name: entry.name, Place: entry.place, Estimate: entry.estimate,
		})
		if err != nil {
			return fmt.Errorf("add jastip item: %w", err)
		}
		items = append(items, id)
	}
	if err := s.Services.Jastip.Open(s.ctx, signerOf(s.cast.jastiper.userID), sessionID); err != nil {
		return fmt.Errorf("open jastip session: %w", err)
	}
	return s.placeOrder(sessionID, items)
}

func (s *seeder) sessionInput() jastipusecase.SessionInput {
	now := s.Today
	return jastipusecase.SessionInput{SessionInput: jastipdomain.SessionInput{
		Title: "Jastip oleh-oleh Malang ke Jakarta", OrderDeadline: now.Add(3 * dayLength), ShopStart: now.Add(4 * dayLength),
		ShopEnd: now.Add(5 * dayLength), ArriveFrom: now.Add(6 * dayLength), ArriveTo: now.Add(8 * dayLength),
		Handover: jastipdomain.HandExpedit, Schemes: []string{jastipdomain.SchemeDeposit}, OrderQuota: sessionQuota, UnitQuota: sessionUnitQuota,
		Terms: jastipdomain.Terms{
			FeeModel: jastipdomain.FeePercent, FeeBPS: feeBPS, ShippingModel: jastipdomain.ShipCapped, ShippingEstimate: shippingEstimate,
			ShippingCap: shippingCap, DepositBPS: depositBPS, CompensationBPS: compensationBPS,
		},
	}, Description: "Belanja oleh-oleh khas Malang dan Batu, dikirim ke Jakarta.", ApprovalMinutes: approvalMinutes}
}

func (s *seeder) placeOrder(sessionID uuid.UUID, items []uuid.UUID) error {
	detail, _, err := s.Services.Jastip.SessionDetail(s.ctx, jastipusecase.Actor{UserID: s.cast.jastiper.userID}, sessionID)
	if err != nil {
		return fmt.Errorf("read jastip session: %w", err)
	}
	_, err = s.Services.Jastip.PlaceOrder(s.ctx, signerOf(s.cast.buyer), jastipusecase.OrderInput{
		Code: detail.Session.Code, Scheme: jastipdomain.SchemeDeposit, Address: buyerAddress,
		Lines: []jastipusecase.OrderLineInput{{ItemID: items[0], Qty: 2}, {ItemID: items[1], Qty: 1}},
	})
	if err != nil {
		return fmt.Errorf("place jastip order: %w", err)
	}
	return nil
}

func signerOf(userID uuid.UUID) jastipusecase.Signer {
	return jastipusecase.Signer{UserID: userID, IsVerified: true, HasFreshStepUp: true, StepUpMethod: passwordStepUp}
}
