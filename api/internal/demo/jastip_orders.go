package demo

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	fileusecase "github.com/benditandayusaputra/tepati/api/internal/files/usecase"
	jastipusecase "github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

const (
	transferMethod   = "BANK_TRANSFER"
	billShipping     = 40_000
	lateBillShipping = 35_000
	overCapPercent   = 140
	wholePercent     = 100
	excellentRating  = 5
	billLead         = 2 * time.Hour
	approvalLead     = 20 * time.Minute
)

type shopping struct {
	orderID  uuid.UUID
	position int
	isBought bool
	percent  int64
}

func (s *seeder) jastiper() jastipusecase.Actor {
	return jastipusecase.Actor{UserID: s.cast.jastiper.userID}
}

func (s *seeder) evidence(ownerID uuid.UUID) (uuid.UUID, error) {
	photo, err := s.Services.Files.Upload(s.ctx, fileusecase.UploadInput{
		OwnerUserID: ownerID, Purpose: filesdomain.PurposeEvidence, Source: filesdomain.SourceCamera, Data: evidencePhoto(),
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("upload evidence: %w", err)
	}
	return photo.ID, nil
}

func (s *seeder) pay(buyer, orderID uuid.UUID) (uuid.UUID, error) {
	proof, err := s.evidence(buyer)
	if err != nil {
		return uuid.Nil, err
	}
	paymentID, err := s.Services.Jastip.Pay(s.ctx, jastipusecase.Actor{UserID: buyer}, jastipusecase.PaymentInput{
		OrderID: orderID, Method: transferMethod, ProofFileID: &proof,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("pay jastip order: %w", err)
	}
	return paymentID, nil
}

func (s *seeder) payConfirmed(buyer, orderID uuid.UUID) error {
	paymentID, err := s.pay(buyer, orderID)
	if err != nil {
		return err
	}
	s.Clock.Set(s.Clock.Now().Add(time.Hour))
	if err := s.Services.Jastip.ConfirmPayment(s.ctx, s.jastiper(), paymentID); err != nil {
		return fmt.Errorf("confirm jastip payment: %w", err)
	}
	return nil
}

func (s *seeder) orderPaid(session openedSession, buyer uuid.UUID, quantities []int64) (uuid.UUID, error) {
	orderID, err := s.placeOrder(session, buyer, quantities)
	if err != nil {
		return uuid.Nil, err
	}
	s.Clock.Set(s.Clock.Now().Add(time.Hour))
	return orderID, s.payConfirmed(buyer, orderID)
}

func (s *seeder) shop(step shopping) error {
	view, err := s.Services.Jastip.OrderFor(s.ctx, s.jastiper(), step.orderID)
	if err != nil {
		return fmt.Errorf("read jastip order: %w", err)
	}
	line := view.Order.Lines[step.position]
	input := jastipusecase.ShoppingInput{LineID: line.ID, IsBought: step.isBought, Note: "Stok habis di toko"}
	if step.isBought {
		receipt, err := s.evidence(s.cast.jastiper.userID)
		if err != nil {
			return err
		}
		input.Qty, input.Total, input.ReceiptFileID, input.Note = line.Qty, line.Qty*line.Estimate*step.percent/wholePercent, &receipt, ""
	}
	if err := s.Services.Jastip.RecordShopping(s.ctx, s.jastiper(), input); err != nil {
		return fmt.Errorf("record jastip shopping: %w", err)
	}
	return nil
}

func (s *seeder) movePhase(at time.Time, sessionID uuid.UUID, move func(context.Context, uuid.UUID) error) error {
	s.Clock.Set(at)
	if err := move(s.ctx, sessionID); err != nil {
		return fmt.Errorf("move jastip phase: %w", err)
	}
	return nil
}
