package demo

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	countdomain "github.com/benditandayusaputra/tepati/api/internal/count/domain"
	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/demo/demodb"
	disputeusecase "github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	settlementusecase "github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
)

const (
	bakeMinute       = 5 * 60
	morningMinute    = 6*60 + 30
	eveningMinute    = 20 * 60
	confirmMinute    = 20*60 + 30
	payDelay         = 15 * time.Minute
	sriDailyBread    = 20
	dartoDailyBread  = 15
	chipsDrop        = 30
	leftoverCycle    = 4
	unpaidRecentDays = 3
	partialDivisor   = 2
	disputeNote      = "Sisa roti belum kami terima saat antar pagi tadi."
)

type closing func(line route, countID uuid.UUID) error

type route struct {
	partnershipID uuid.UUID
	store         member
	supplier      member
	productID     uuid.UUID
	qty           int
	special       map[int]closing
}

func (s *seeder) runHistory() error {
	s.at(1, morningMinute)
	if err := s.deliver(s.chipsRoute()); err != nil {
		return err
	}
	days := s.openDays()
	routes := []route{
		{s.goods.sriBread, s.cast.store, s.cast.consignor, s.goods.bread, sriDailyBread, s.sriClosings(days)},
		{s.goods.dartoBread, s.cast.darto, s.cast.consignor, s.goods.bread, dartoDailyBread, map[int]closing{}},
	}
	for _, day := range days {
		if err := s.runDay(day, routes); err != nil {
			return fmt.Errorf("demo day %d: %w", day, err)
		}
	}
	return nil
}

func (s *seeder) openDays() []int {
	days := []int{}
	for day := 1; day < historyDays; day++ {
		if s.dayAt(day, 0).In(s.zone).Weekday() != time.Sunday {
			days = append(days, day)
		}
	}
	return days
}

func (s *seeder) sriClosings(days []int) map[int]closing {
	last := len(days) - 1
	return map[int]closing{
		days[last-1]:  s.openDispute,
		days[last-5]:  s.payPart,
		days[last-8]:  s.confirmOnly,
		days[last-10]: s.settleDispute,
	}
}

func (s *seeder) runDay(day int, routes []route) error {
	if err := s.issueWeekly(day); err != nil {
		return err
	}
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
	return s.closeChipsWeek(day)
}

func (s *seeder) deliver(line route) error {
	photoID, err := s.evidence(line.store.userID)
	if err != nil {
		return err
	}
	dropID, err := s.Services.Drops.RecordByStore(s.ctx, dropusecase.Actor{UserID: line.store.userID}, dropusecase.StoreRecordInput{
		PartnershipID: line.partnershipID, Lines: []dropusecase.LineInput{{ProductID: line.productID, Qty: line.qty}},
		PhotoFileIDs: []uuid.UUID{photoID}, IdempotencyKey: newKey(),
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
	return s.closingOf(day, line)(line, countID)
}

func (s *seeder) closingOf(day int, line route) closing {
	if special, found := line.special[day]; found {
		return special
	}
	if day >= historyDays-unpaidRecentDays {
		return s.confirmOnly
	}
	return s.confirmAndPay
}

func (s *seeder) confirmOnly(line route, countID uuid.UUID) error {
	if err := s.Services.Counts.Confirm(s.ctx, countusecase.Actor{UserID: line.supplier.userID}, countID); err != nil {
		return fmt.Errorf("confirm count: %w", err)
	}
	return nil
}

func (s *seeder) confirmAndPay(line route, countID uuid.UUID) error {
	if err := s.confirmOnly(line, countID); err != nil {
		return err
	}
	s.Clock.Set(s.Clock.Now().Add(payDelay))
	return s.receiveCash(line, 1)
}

func (s *seeder) payPart(line route, countID uuid.UUID) error {
	if err := s.confirmOnly(line, countID); err != nil {
		return err
	}
	s.Clock.Set(s.Clock.Now().Add(payDelay))
	return s.receiveCash(line, partialDivisor)
}

func (s *seeder) openDispute(line route, countID uuid.UUID) error {
	err := s.Services.Counts.Reject(s.ctx, countusecase.Actor{UserID: line.supplier.userID}, countID, countusecase.RejectInput{
		Reason: countdomain.RejectReturnedQty, Note: disputeNote, Proposal: map[string]int64{line.productID.String(): 0},
	})
	if err != nil {
		return fmt.Errorf("reject count: %w", err)
	}
	return nil
}

func (s *seeder) settleDispute(line route, countID uuid.UUID) error {
	if err := s.openDispute(line, countID); err != nil {
		return err
	}
	disputeID, err := demodb.New(s.Pool).DisputeOfSubject(s.ctx, countID)
	if err != nil {
		return fmt.Errorf("find dispute: %w", err)
	}
	s.Clock.Set(s.Clock.Now().Add(payDelay))
	store := disputeusecase.Actor{UserID: line.store.userID, IsVerified: true, HasFreshStepUp: true}
	if err := s.Services.Disputes.Accept(s.ctx, store, disputeID); err != nil {
		return fmt.Errorf("accept dispute: %w", err)
	}
	s.Clock.Set(s.Clock.Now().Add(payDelay))
	return s.receiveCash(line, 1)
}

func (s *seeder) count(day int, line route) (uuid.UUID, error) {
	stock, err := demodb.New(s.Pool).CurrentStock(s.ctx, demodb.CurrentStockParams{PartnershipID: line.partnershipID, ProductID: line.productID})
	if err != nil {
		return uuid.Nil, fmt.Errorf("current stock: %w", err)
	}
	leftover := min(1+day%leftoverCycle, int(stock))
	returned := leftover
	if day == historyDays-1 {
		returned = 0
	}
	countID, err := s.Services.Counts.Record(s.ctx, countusecase.Actor{UserID: line.store.userID}, countusecase.RecordInput{
		PartnershipID: line.partnershipID, NoteKind: "STORE_CLOSING", IdempotencyKey: newKey(),
		Lines: []countusecase.LineInput{{
			ProductID: line.productID, ExpectedQty: int(stock), RemainingQty: leftover, ReturnedQty: returned, ReturnReason: countdomain.ReasonUnsold,
		}},
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("record count: %w", err)
	}
	return countID, nil
}

func (s *seeder) receiveCash(line route, divisor int64) error {
	open, err := demodb.New(s.Pool).LatestOpenSettlement(s.ctx, line.partnershipID)
	if err != nil {
		return fmt.Errorf("latest settlement: %w", err)
	}
	_, err = s.Services.Settlements.ReceiveCash(s.ctx, settlementusecase.Actor{UserID: line.supplier.userID}, open.ID, settlementusecase.PaymentInput{
		Amount: open.Remaining / divisor, Method: "CASH", PaidOn: s.Clock.Now(), IdempotencyKey: newKey(),
	})
	if err != nil {
		return fmt.Errorf("receive cash: %w", err)
	}
	return nil
}
