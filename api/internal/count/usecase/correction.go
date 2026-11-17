package usecase

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/count/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	movementSale   = "SALE"
	movementAdjust = "ADJUSTMENT"
)

type CorrectionInput struct {
	DisputeID     uuid.UUID
	DisputeNumber string
	CountID       uuid.UUID
	Reason        string
	Proposal      map[string]int64
	At            time.Time
}

type LineChange struct {
	ProductName string
	Before      int
	After       int
	Moved       int
}

type correctionScope struct {
	input       CorrectionInput
	count       CountRecord
	partnership Partnership
	repo        Repository
	created     []uuid.UUID
	changes     []LineChange
}

type corrector func(ctx context.Context, sc *correctionScope, line LineView, proposed int) error

func (s *Service) correctors() map[string]corrector {
	return map[string]corrector{
		domain.RejectReturnedQty:  s.correctReturned,
		domain.RejectReturnReason: s.correctReturnReason,
		domain.RejectRemainingQty: s.correctRemaining,
	}
}

func (s *Service) ApplyCorrection(ctx context.Context, input CorrectionInput) ([]LineChange, error) {
	var changes []LineChange
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		count, partnership, err := s.lockForCorrection(ctx, repo, input.CountID)
		if err != nil {
			return err
		}
		sc := &correctionScope{input: input, count: count, partnership: partnership, repo: repo, created: []uuid.UUID{}, changes: []LineChange{}}
		if err := s.correctLines(ctx, sc); err != nil {
			return err
		}
		changes = sc.changes
		if err := s.journal().CountCorrected(ctx, input.DisputeID); err != nil {
			return err
		}
		return s.finishDispute(ctx, repo, finish{count: count, disputeID: input.DisputeID, created: sc.created})
	})
	return changes, err
}

func (s *Service) correctLines(ctx context.Context, sc *correctionScope) error {
	correct, isStructured := s.correctors()[sc.input.Reason]
	if !isStructured {
		return nil
	}
	lines, err := sc.repo.Lines(ctx, sc.count.ID)
	if err != nil {
		return err
	}
	for _, line := range lines {
		proposed, found := sc.input.Proposal[line.ProductID.String()]
		if !found {
			continue
		}
		if err := correct(ctx, sc, line, int(proposed)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ReleaseDispute(ctx context.Context, countID, disputeID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		count, _, err := s.lockForCorrection(ctx, repo, countID)
		if err != nil {
			return err
		}
		return s.finishDispute(ctx, repo, finish{count: count, disputeID: disputeID, created: []uuid.UUID{}})
	})
}

type finish struct {
	count     CountRecord
	disputeID uuid.UUID
	created   []uuid.UUID
}

func (s *Service) finishDispute(ctx context.Context, repo Repository, f finish) error {
	released, err := repo.ReleaseHeld(ctx, f.disputeID)
	if err != nil {
		return err
	}
	if err := repo.UpdateStatus(ctx, StatusChange{CountID: f.count.ID, Status: domain.StatusResolved, At: s.Clock.Now()}); err != nil {
		return err
	}
	allocations := slices.Concat(f.created, released)
	if len(allocations) == 0 {
		return nil
	}
	return s.Settlements.FollowUp(ctx, f.count.PartnershipID, allocations)
}

func (s *Service) lockForCorrection(ctx context.Context, repo Repository, countID uuid.UUID) (CountRecord, Partnership, error) {
	partnershipID, storeID, err := repo.CountOwners(ctx, countID)
	if err != nil {
		return CountRecord{}, Partnership{}, err
	}
	partnership, err := repo.LockPartnership(ctx, partnershipID, storeID)
	if err != nil {
		return CountRecord{}, Partnership{}, err
	}
	count, err := repo.LockCount(ctx, countID)
	return count, partnership, err
}

func (s *Service) correctReturned(ctx context.Context, sc *correctionScope, line LineView, proposed int) error {
	moved := line.Returned - proposed
	if moved <= 0 {
		return nil
	}
	portions, err := sc.repo.LineReturns(ctx, line.LineID)
	if err != nil {
		return err
	}
	for _, portion := range take(portions, moved) {
		err := sc.repo.InsertReturnCorrection(ctx, ReturnCorrection{
			LineID: line.LineID, BatchID: portion.BatchID, DisputeID: sc.input.DisputeID, Qty: -portion.Qty, Reason: line.Reason,
		})
		if err != nil {
			return err
		}
		if err := s.addSale(ctx, sc, saleChange{line: line, portion: portion}); err != nil {
			return err
		}
	}
	sc.changes = append(sc.changes, LineChange{ProductName: line.ProductName, Before: line.Returned, After: proposed, Moved: moved})
	return nil
}

func (s *Service) correctReturnReason(ctx context.Context, sc *correctionScope, line LineView, proposed int) error {
	portions, err := sc.repo.LineReturns(ctx, line.LineID)
	if err != nil {
		return err
	}
	for _, portion := range take(portions, proposed) {
		if err := s.addSale(ctx, sc, saleChange{line: line, portion: portion, isStoreFault: true}); err != nil {
			return err
		}
	}
	sc.changes = append(sc.changes, LineChange{ProductName: line.ProductName, Before: 0, After: proposed, Moved: proposed})
	return nil
}

type saleChange struct {
	line         LineView
	portion      Portion
	isStoreFault bool
	isReversal   bool
}

func (s *Service) addSale(ctx context.Context, sc *correctionScope, change saleChange) error {
	qty, money := change.portion.Qty, domain.MoneyOf(change.portion.Terms, change.portion.Qty)
	if change.isReversal {
		qty, money = -qty, domain.Money{Gross: -money.Gross, Store: -money.Store, Consignor: -money.Consignor}
	}
	id, err := sc.repo.InsertCorrection(ctx, CorrectionSale{
		PartnershipID: sc.partnership.ID, LineID: change.line.LineID, BatchID: change.portion.BatchID, DisputeID: sc.input.DisputeID,
		Qty: qty, Money: money, StoreFault: change.isStoreFault, At: sc.count.OccurredAt,
	})
	if err != nil {
		return err
	}
	sc.created = append(sc.created, id)
	return nil
}

func take(portions []Portion, wanted int) []Portion {
	taken := []Portion{}
	for _, portion := range portions {
		if wanted <= 0 {
			break
		}
		portion.Qty = min(portion.Qty, wanted)
		wanted -= portion.Qty
		taken = append(taken, portion)
	}
	return taken
}

func (s *Service) correctRemaining(ctx context.Context, sc *correctionScope, line LineView, proposed int) error {
	difference := line.Remaining - proposed
	var err error
	if difference > 0 {
		err = s.sellMore(ctx, sc, line, difference)
	} else if difference < 0 {
		err = s.sellLess(ctx, sc, line, -difference)
	}
	if err != nil {
		return err
	}
	sc.changes = append(sc.changes, LineChange{ProductName: line.ProductName, Before: line.Remaining, After: proposed, Moved: difference})
	return nil
}

func (s *Service) sellMore(ctx context.Context, sc *correctionScope, line LineView, qty int) error {
	batches, err := sc.repo.LockBatches(ctx, sc.partnership.ID)
	if err != nil {
		return err
	}
	stock := []kernel.Batch[Portion]{}
	for _, batch := range batches {
		if batch.ProductID == line.ProductID && batch.Remaining > 0 {
			portion := Portion{BatchID: batch.ID, ProductID: batch.ProductID, Terms: batch.Terms}
			stock = append(stock, kernel.Batch[Portion]{Key: portion, ExpiresOn: batch.ExpiresOn, ReceivedAt: batch.StockedAt, Remaining: batch.Remaining})
		}
	}
	allocations, err := kernel.AllocateFEFO(stock, qty)
	if err != nil {
		return domain.ErrExceedsStock
	}
	for _, allocation := range allocations {
		portion := allocation.Key
		portion.Qty = allocation.Qty
		if err := s.moveStock(ctx, sc, portion, movementSale); err != nil {
			return err
		}
		if err := s.addSale(ctx, sc, saleChange{line: line, portion: portion}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) sellLess(ctx context.Context, sc *correctionScope, line LineView, qty int) error {
	portions, err := sc.repo.LineSales(ctx, line.LineID)
	if err != nil {
		return err
	}
	for _, portion := range take(portions, qty) {
		if err := s.moveStock(ctx, sc, portion, movementAdjust); err != nil {
			return err
		}
		if err := s.addSale(ctx, sc, saleChange{line: line, portion: portion, isReversal: true}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) moveStock(ctx context.Context, sc *correctionScope, portion Portion, kind string) error {
	qty := portion.Qty
	if kind == movementSale {
		qty = -qty
	}
	return sc.repo.MoveCorrectionStock(ctx, CorrectionMove{
		PartnershipID: sc.partnership.ID, ProductID: portion.ProductID, BatchID: portion.BatchID, Kind: kind, Qty: qty,
		DisputeID: sc.input.DisputeID, DisputeNumber: sc.input.DisputeNumber, At: sc.input.At,
	})
}
