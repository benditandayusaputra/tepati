package demo

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/demo/demodb"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	fileusecase "github.com/benditandayusaputra/tepati/api/internal/files/usecase"
	settlementusecase "github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
)

const (
	bakeMinute       = 5 * 60
	morningMinute    = 6*60 + 30
	eveningMinute    = 20 * 60
	confirmMinute    = 20*60 + 30
	payMinute        = 21 * 60
	sriDailyBread    = 20
	dartoDailyBread  = 15
	chipsDrop        = 30
	leftoverCycle    = 4
	unpaidRecentDays = 3
)

type route struct {
	partnershipID uuid.UUID
	store         member
	supplier      member
	productID     uuid.UUID
	qty           int
}

func (s *seeder) runHistory() error {
	s.at(1, morningMinute)
	chips := route{s.goods.sriChips, s.cast.store, s.cast.lilis, s.goods.chips, chipsDrop}
	if err := s.deliver(chips); err != nil {
		return err
	}
	routes := []route{
		{s.goods.sriBread, s.cast.store, s.cast.consignor, s.goods.bread, sriDailyBread},
		{s.goods.dartoBread, s.cast.darto, s.cast.consignor, s.goods.bread, dartoDailyBread},
	}
	for day := 1; day < historyDays; day++ {
		if s.dayAt(day, 0).In(s.zone).Weekday() == time.Sunday {
			continue
		}
		if err := s.runDay(day, routes); err != nil {
			return fmt.Errorf("demo day %d: %w", day, err)
		}
	}
	return nil
}

func (s *seeder) runDay(day int, routes []route) error {
	s.at(day, bakeMinute)
	if err := s.bake(); err != nil {
		return err
	}
	for _, line := range routes {
		s.at(day, morningMinute)
		if err := s.deliver(line); err != nil {
			return err
		}
		if err := s.closeDay(day, line); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) deliver(line route) error {
	photo, err := s.Services.Files.Upload(s.ctx, fileusecase.UploadInput{
		OwnerUserID: line.store.userID, Purpose: filesdomain.PurposeEvidence, Source: filesdomain.SourceCamera, Data: evidencePhoto(),
	})
	if err != nil {
		return fmt.Errorf("upload evidence: %w", err)
	}
	dropID, err := s.Services.Drops.RecordByStore(s.ctx, dropusecase.Actor{UserID: line.store.userID}, dropusecase.StoreRecordInput{
		PartnershipID: line.partnershipID, Lines: []dropusecase.LineInput{{ProductID: line.productID, Qty: line.qty}},
		PhotoFileIDs: []uuid.UUID{photo.ID}, IdempotencyKey: newKey(),
	})
	if err != nil {
		return fmt.Errorf("record drop: %w", err)
	}
	return s.Services.Drops.ConfirmByConsignor(s.ctx, dropusecase.Actor{UserID: line.supplier.userID}, dropID)
}

func (s *seeder) closeDay(day int, line route) error {
	s.at(day, eveningMinute)
	countID, err := s.count(day, line)
	if err != nil || day == historyDays-1 {
		return err
	}
	s.at(day, confirmMinute)
	if err := s.Services.Counts.Confirm(s.ctx, countusecase.Actor{UserID: line.supplier.userID}, countID); err != nil {
		return fmt.Errorf("confirm count: %w", err)
	}
	if day >= historyDays-unpaidRecentDays {
		return nil
	}
	s.at(day, payMinute)
	return s.receiveCash(line)
}

func (s *seeder) count(day int, line route) (uuid.UUID, error) {
	stock, err := demodb.New(s.Pool).CurrentStock(s.ctx, demodb.CurrentStockParams{PartnershipID: line.partnershipID, ProductID: line.productID})
	if err != nil {
		return uuid.Nil, fmt.Errorf("current stock: %w", err)
	}
	leftover := min(1+day%leftoverCycle, int(stock))
	countID, err := s.Services.Counts.Record(s.ctx, countusecase.Actor{UserID: line.store.userID}, countusecase.RecordInput{
		PartnershipID: line.partnershipID, NoteKind: "STORE_CLOSING", IdempotencyKey: newKey(),
		Lines: []countusecase.LineInput{{
			ProductID: line.productID, ExpectedQty: int(stock), RemainingQty: leftover, ReturnedQty: leftover, ReturnReason: "UNSOLD",
		}},
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("record count: %w", err)
	}
	return countID, nil
}

func (s *seeder) receiveCash(line route) error {
	open, err := demodb.New(s.Pool).LatestOpenSettlement(s.ctx, line.partnershipID)
	if err != nil {
		return fmt.Errorf("latest settlement: %w", err)
	}
	_, err = s.Services.Settlements.ReceiveCash(s.ctx, settlementusecase.Actor{UserID: line.supplier.userID}, open.ID, settlementusecase.PaymentInput{
		Amount: open.Remaining, Method: "CASH", PaidOn: s.Clock.Now(), IdempotencyKey: newKey(),
	})
	if err != nil {
		return fmt.Errorf("receive cash: %w", err)
	}
	return nil
}
