package demo

import (
	"fmt"
	"time"

	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/demo/demodb"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

const (
	chipsWeeklySold  = 5
	weeklyRunMinute  = 4 * 60
	chipsCountMinute = 21*60 + 30
	chipsPayMinute   = 21*60 + 45
)

func (s *seeder) chipsRoute() route {
	return route{partnershipID: s.goods.sriChips, store: s.cast.store, supplier: s.cast.lilis, productID: s.goods.chips, qty: chipsDrop}
}

func (s *seeder) weekdayOf(day int) time.Weekday {
	return s.dayAt(day, 0).In(s.zone).Weekday()
}

func (s *seeder) issueWeekly(day int) error {
	if s.weekdayOf(day) != time.Monday {
		return nil
	}
	s.at(day, weeklyRunMinute)
	if err := s.Services.Settlements.IssuePeriodic(s.ctx, zoneName); err != nil {
		return fmt.Errorf("issue weekly settlements: %w", err)
	}
	return nil
}

func (s *seeder) closeChipsWeek(day int) error {
	weekly := map[time.Weekday]func(int) error{time.Saturday: s.countChips, time.Monday: s.payChips}
	if step, found := weekly[s.weekdayOf(day)]; found {
		return step(day)
	}
	return nil
}

func (s *seeder) countChips(day int) error {
	line := s.chipsRoute()
	s.at(day, chipsCountMinute)
	stock, err := demodb.New(s.Pool).CurrentStock(s.ctx, demodb.CurrentStockParams{PartnershipID: line.partnershipID, ProductID: line.productID})
	if err != nil || stock <= chipsWeeklySold {
		return err
	}
	countID, err := s.Services.Counts.Record(s.ctx, countusecase.Actor{UserID: line.store.userID}, countusecase.RecordInput{
		PartnershipID: line.partnershipID, NoteKind: "STORE_CLOSING", IdempotencyKey: newKey(),
		Lines: []countusecase.LineInput{{ProductID: line.productID, ExpectedQty: int(stock), RemainingQty: int(stock) - chipsWeeklySold}},
	})
	if err != nil {
		return fmt.Errorf("record chips count: %w", err)
	}
	if day == historyDays-1 {
		return nil
	}
	return s.confirmOnly(line, countID)
}

func (s *seeder) payChips(day int) error {
	if day >= historyDays-unpaidRecentDays {
		return nil
	}
	line := s.chipsRoute()
	_, err := demodb.New(s.Pool).LatestOpenSettlement(s.ctx, line.partnershipID)
	if database.IsNoRows(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("latest chips settlement: %w", err)
	}
	s.at(day, chipsPayMinute)
	return s.receiveCash(line, 1)
}
