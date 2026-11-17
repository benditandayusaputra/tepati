package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

func (s *Service) countRecorded(ctx context.Context, repo Repository, countID uuid.UUID) error {
	facts, err := repo.Count(ctx, countID)
	if err != nil {
		return err
	}
	return s.postCount(ctx, repo, facts, countPosting{sourceType: EventCountRecorded, description: "Hitung Sisa " + facts.Number})
}

func (s *Service) countCorrected(ctx context.Context, repo Repository, disputeID uuid.UUID) error {
	facts, err := repo.Correction(ctx, disputeID)
	if err != nil {
		return err
	}
	return s.postCount(ctx, repo, facts, countPosting{sourceType: EventCountCorrected, description: "Koreksi dari sanggahan " + facts.Number, confirmation: domain.CounterpartyConfirmed})
}

type countPosting struct {
	sourceType   string
	description  string
	confirmation string
}

func (s *Service) postCount(ctx context.Context, repo Repository, facts CountFacts, posting countPosting) error {
	domainFacts := domain.CountFacts{Tag: tagOf(facts.PartnershipID), Sales: facts.Sales, Moves: domain.SaleMoves(facts.Sales, facts.Returns)}
	entry := autoEntry{sourceType: posting.sourceType, sourceID: facts.ID, sourceNumber: facts.Number, description: posting.description, confirmation: posting.confirmation}
	entry.orgID = facts.ConsignorID
	if err := s.postConsignorCount(ctx, repo, entry, domainFacts); err != nil {
		return err
	}
	entry.orgID = facts.StoreID
	book, isNew, err := s.activeBook(ctx, repo, entry)
	if err != nil || !isNew {
		return err
	}
	return s.postAuto(ctx, repo, book, entry, domain.StoreCountJournal(domainFacts, domain.Cash))
}

func (s *Service) postConsignorCount(ctx context.Context, repo Repository, entry autoEntry, facts domain.CountFacts) error {
	book, isNew, err := s.activeBook(ctx, repo, entry)
	if err != nil || !isNew {
		return err
	}
	batchIDs := batchIDsOfMoves(facts.Moves)
	pools, err := repo.LockBatchPools(ctx, batchIDs)
	if err != nil {
		return err
	}
	keyed := map[string]domain.Pools{}
	restockedBefore := map[uuid.UUID]domain.Stock{}
	for _, id := range batchIDs {
		keyed[id.String()] = poolsOf(pools, id)
		restockedBefore[id] = pools[id][domain.PoolRestocked]
	}
	journal := domain.ConsignorCountJournal(facts, keyed)
	if err := s.restockReturned(ctx, repo, book.OrgID, pools, restockedBefore); err != nil {
		return err
	}
	if err := repo.SaveBatchPools(ctx, book.OrgID, pools); err != nil {
		return err
	}
	return s.postAuto(ctx, repo, book, entry, journal)
}

func batchIDsOfMoves(moves []domain.UnitMove) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(moves))
	for _, move := range moves {
		if id, err := uuid.Parse(move.Batch); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

func (s *Service) restockReturned(ctx context.Context, repo Repository, orgID uuid.UUID, pools map[uuid.UUID]domain.Pools, before map[uuid.UUID]domain.Stock) error {
	products, err := repo.BatchProducts(ctx, keysOf(before))
	if err != nil {
		return err
	}
	for batchID, previous := range before {
		after := pools[batchID][domain.PoolRestocked]
		added := domain.Stock{Qty: after.Qty - previous.Qty, Value: after.Value - previous.Value}
		if added.Qty == 0 && added.Value == 0 {
			continue
		}
		stock, err := repo.LockProductStock(ctx, products[batchID])
		if err != nil {
			return err
		}
		if err := repo.SaveProductStock(ctx, orgID, products[batchID], stock.Restock(added.Qty, added.Value)); err != nil {
			return err
		}
	}
	return nil
}

func keysOf(stocks map[uuid.UUID]domain.Stock) []uuid.UUID {
	keys := make([]uuid.UUID, 0, len(stocks))
	for key := range stocks {
		keys = append(keys, key)
	}
	return keys
}

func (s *Service) paymentConfirmed(ctx context.Context, repo Repository, paymentID uuid.UUID) error {
	payment, err := repo.Payment(ctx, paymentID)
	if err != nil || !payment.IsConfirmed {
		return err
	}
	cash := domain.CashAccountFor(payment.Method)
	tag := tagOf(payment.PartnershipID)
	consignor := domain.NewBuilder().Move(cash, domain.StoreReceivable, payment.Amount, tag)
	store := domain.NewBuilder().Move(domain.PayableToConsignor, cash, payment.Amount, tag)
	if payment.IsFromConsignor {
		consignor, store = store.Reversed(), consignor.Reversed()
	}
	entry := autoEntry{sourceType: EventPaymentConfirmed, sourceID: payment.ID, sourceNumber: payment.Number, description: "Pembayaran Setoran " + payment.Number, confirmation: domain.CounterpartyConfirmed}
	return s.postBoth(ctx, repo, entry, payment.Parties, sidedJournals{consignor: consignor, store: store})
}

type sidedJournals struct {
	consignor *domain.Builder
	store     *domain.Builder
}

func (s *Service) postBoth(ctx context.Context, repo Repository, entry autoEntry, parties Parties, journals sidedJournals) error {
	for orgID, journal := range map[uuid.UUID]*domain.Builder{parties.ConsignorID: journals.consignor, parties.StoreID: journals.store} {
		entry.orgID = orgID
		book, isNew, err := s.activeBook(ctx, repo, entry)
		if err != nil {
			return err
		}
		if !isNew {
			continue
		}
		if err := s.postAuto(ctx, repo, book, entry, journal); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) failedCharged(ctx context.Context, repo Repository, failedID uuid.UUID) error {
	charge, err := repo.FailedCharge(ctx, failedID)
	if err != nil || !charge.IsCharged || charge.Amount == 0 {
		return err
	}
	tag := tagOf(charge.PartnershipID)
	entry := autoEntry{sourceType: EventFailedCharged, sourceID: charge.ID, description: "Kompensasi antar gagal", confirmation: domain.CounterpartyConfirmed}
	return s.postBoth(ctx, repo, entry, charge.Parties, sidedJournals{
		consignor: domain.NewBuilder().Move(domain.StoreReceivable, domain.CompensationIncome, charge.Amount, tag),
		store:     domain.NewBuilder().Move(domain.CompensationExpense, domain.PayableToConsignor, charge.Amount, tag),
	})
}
