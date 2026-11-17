package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

const (
	EventDropDeparted     = "DROP_DEPARTED"
	EventDropStocked      = "DROP_STOCKED"
	EventDropCancelled    = "DROP_CANCELLED"
	EventDropConfirmed    = "DROP_CONFIRMED"
	EventCountRecorded    = "COUNT_RECORDED"
	EventCountConfirmed   = "COUNT_CONFIRMED"
	EventCountCorrected   = "COUNT_CORRECTED"
	EventPaymentConfirmed = "PAYMENT_CONFIRMED"
	EventFailedCharged    = "FAILED_DELIVERY_CHARGED"
)

type eventHandler func(ctx context.Context, repo Repository, sourceID uuid.UUID) error

func (s *Service) Record(ctx context.Context, event string, sourceID uuid.UUID) error {
	handler, found := s.handlers()[event]
	if !found {
		return ErrUnknownEvent.With("event", event)
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		return handler(ctx, repo, sourceID)
	})
}

func (s *Service) handlers() map[string]eventHandler {
	handlers := s.consignmentHandlers()
	for event, handler := range s.jastipHandlers() {
		handlers[event] = handler
	}
	return handlers
}

func (s *Service) consignmentHandlers() map[string]eventHandler {
	return map[string]eventHandler{
		EventDropDeparted:     s.dropDeparted,
		EventDropStocked:      s.dropStocked,
		EventDropCancelled:    s.dropCancelled,
		EventDropConfirmed:    confirmSources(EventDropStocked),
		EventCountRecorded:    s.countRecorded,
		EventCountConfirmed:   confirmSources(EventCountRecorded),
		EventCountCorrected:   s.countCorrected,
		EventPaymentConfirmed: s.paymentConfirmed,
		EventFailedCharged:    s.failedCharged,
	}
}

func confirmSources(sourceType string) eventHandler {
	return func(ctx context.Context, repo Repository, sourceID uuid.UUID) error {
		return repo.ConfirmSource(ctx, sourceType, sourceID)
	}
}

type autoEntry struct {
	orgID        uuid.UUID
	sourceType   string
	sourceID     uuid.UUID
	sourceNumber string
	description  string
	confirmation string
}

func (s *Service) activeBook(ctx context.Context, repo Repository, entry autoEntry) (Book, bool, error) {
	book, found, err := repo.Book(ctx, entry.orgID)
	if err != nil || !found {
		return Book{}, false, err
	}
	exists, err := repo.HasAutoEntry(ctx, entry.orgID, entry.sourceType, entry.sourceID)
	return book, !exists, err
}

func (s *Service) postAuto(ctx context.Context, repo Repository, book Book, entry autoEntry, journal *domain.Builder) error {
	confirmation := entry.confirmation
	if confirmation == "" {
		confirmation = domain.SelfRecorded
	}
	_, err := s.post(ctx, repo, book, draft{
		orgID: book.OrgID, at: s.Clock.Now(), kind: domain.KindAuto, sourceType: entry.sourceType, sourceID: entry.sourceID,
		sourceNumber: entry.sourceNumber, confirmation: confirmation, description: entry.description, lines: journal.Lines(),
	})
	return err
}

func (s *Service) dropDeparted(ctx context.Context, repo Repository, dropID uuid.UUID) error {
	drop, err := repo.Drop(ctx, dropID)
	if err != nil {
		return err
	}
	entry := autoEntry{orgID: drop.ConsignorID, sourceType: EventDropDeparted, sourceID: drop.ID, sourceNumber: drop.Number, description: "Surat Jalan " + drop.Number + " berangkat"}
	book, isNew, err := s.activeBook(ctx, repo, entry)
	if err != nil || !isNew {
		return err
	}
	journal, err := s.issueToPool(ctx, repo, drop, domain.PoolTransit)
	if err != nil {
		return err
	}
	return s.postAuto(ctx, repo, book, entry, journal)
}

func (s *Service) issueToPool(ctx context.Context, repo Repository, drop DropFacts, pool domain.Pool) (*domain.Builder, error) {
	pools, err := repo.LockBatchPools(ctx, batchIDsOf(drop.Items))
	if err != nil {
		return nil, err
	}
	journal := domain.NewBuilder()
	for _, item := range drop.Items {
		qty := item.Declared
		if pool == domain.PoolStore {
			qty = item.Received
		}
		value, err := s.issueProduct(ctx, repo, drop.ConsignorID, item.ProductID, qty)
		if err != nil {
			return nil, err
		}
		batch := poolsOf(pools, item.BatchID)
		batch[pool] = batch[pool].Put(qty, value)
		journal.Move(domain.PoolAccount(pool), domain.FinishedGoods, value, tagOf(drop.PartnershipID))
	}
	return journal, repo.SaveBatchPools(ctx, drop.ConsignorID, pools)
}

func (s *Service) issueProduct(ctx context.Context, repo Repository, orgID, productID uuid.UUID, qty int64) (int64, error) {
	stock, err := repo.LockProductStock(ctx, productID)
	if err != nil {
		return 0, err
	}
	fallback, err := s.standardUnitCost(ctx, repo, orgID, productID)
	if err != nil {
		return 0, err
	}
	stock, value := stock.Issue(qty, fallback)
	return value, repo.SaveProductStock(ctx, orgID, productID, stock)
}

func batchIDsOf(items []DropItem) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.BatchID)
	}
	return ids
}

func poolsOf(pools map[uuid.UUID]domain.Pools, batchID uuid.UUID) domain.Pools {
	if pools[batchID] == nil {
		pools[batchID] = domain.Pools{}
	}
	return pools[batchID]
}

func (s *Service) dropStocked(ctx context.Context, repo Repository, dropID uuid.UUID) error {
	drop, err := repo.Drop(ctx, dropID)
	if err != nil {
		return err
	}
	entry := autoEntry{orgID: drop.ConsignorID, sourceType: EventDropStocked, sourceID: drop.ID, sourceNumber: drop.Number, description: "Titipan Masuk " + drop.Number}
	if drop.IsWaybill {
		entry.confirmation = domain.CounterpartyConfirmed
	}
	book, isNew, err := s.activeBook(ctx, repo, entry)
	if err != nil || !isNew {
		return err
	}
	if !drop.IsWaybill {
		journal, err := s.issueToPool(ctx, repo, drop, domain.PoolStore)
		if err != nil {
			return err
		}
		return s.postAuto(ctx, repo, book, entry, journal)
	}
	journal, err := s.shiftDrop(ctx, repo, drop, func(item DropItem) map[domain.Pool]int64 {
		return map[domain.Pool]int64{domain.PoolTransit: -item.Received, domain.PoolStore: item.Received}
	})
	if err != nil {
		return err
	}
	return s.postAuto(ctx, repo, book, entry, journal)
}

func (s *Service) shiftDrop(ctx context.Context, repo Repository, drop DropFacts, deltas func(DropItem) map[domain.Pool]int64) (*domain.Builder, error) {
	pools, err := repo.LockBatchPools(ctx, batchIDsOf(drop.Items))
	if err != nil {
		return nil, err
	}
	journal := domain.NewBuilder()
	for _, item := range drop.Items {
		poolsOf(pools, item.BatchID).Shift(deltas(item), journal, tagOf(drop.PartnershipID))
	}
	return journal, repo.SaveBatchPools(ctx, drop.ConsignorID, pools)
}

func (s *Service) dropCancelled(ctx context.Context, repo Repository, dropID uuid.UUID) error {
	drop, err := repo.Drop(ctx, dropID)
	if err != nil {
		return err
	}
	entry := autoEntry{orgID: drop.ConsignorID, sourceType: EventDropCancelled, sourceID: drop.ID, sourceNumber: drop.Number, description: "Titipan " + drop.Number + " batal, barang kembali"}
	book, isNew, err := s.activeBook(ctx, repo, entry)
	if err != nil || !isNew {
		return err
	}
	pools, err := repo.LockBatchPools(ctx, batchIDsOf(drop.Items))
	if err != nil {
		return err
	}
	journal := domain.NewBuilder()
	for _, item := range drop.Items {
		if err := s.returnPools(ctx, repo, drop, item, poolsOf(pools, item.BatchID), journal); err != nil {
			return err
		}
	}
	if err := repo.SaveBatchPools(ctx, drop.ConsignorID, pools); err != nil {
		return err
	}
	return s.postAuto(ctx, repo, book, entry, journal)
}

func (s *Service) returnPools(ctx context.Context, repo Repository, drop DropFacts, item DropItem, batch domain.Pools, journal *domain.Builder) error {
	stock, err := repo.LockProductStock(ctx, item.ProductID)
	if err != nil {
		return err
	}
	for _, pool := range []domain.Pool{domain.PoolTransit, domain.PoolStore} {
		held := batch[pool]
		stock = stock.Restock(held.Qty, held.Value)
		journal.Move(domain.FinishedGoods, domain.PoolAccount(pool), held.Value, tagOf(drop.PartnershipID))
		batch[pool] = domain.Stock{}
	}
	return repo.SaveProductStock(ctx, drop.ConsignorID, item.ProductID, stock)
}
