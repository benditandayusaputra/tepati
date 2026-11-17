package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/count/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	countLink       = "/app/hitung/"
	statusActive    = "ACTIVE"
	statusEnding    = "ENDING"
	scheduleOnCount = "ON_COUNT"
	defaultNoteKind = "STORE_CLOSING"
)

type Service struct {
	Store       Store
	Settlements SettlementIssuer
	Disputes    DisputeOpener
	Journal     Journal
	Clock       Clock
	IDs         IDGenerator
}

type LineInput struct {
	ProductID    uuid.UUID
	ExpectedQty  int
	RemainingQty int
	ReturnedQty  int
	ReturnReason string
	ReturnNote   string
}

type RecordInput struct {
	PartnershipID  uuid.UUID
	OccurredAt     *time.Time
	NoteKind       string
	Lines          []LineInput
	IdempotencyKey string
}

type scope struct {
	own         Organization
	partnership Partnership
}

func (s scope) side() string {
	if s.own.ID == s.partnership.StoreID {
		return domain.SideStore
	}
	return domain.SideConsignor
}

func (s scope) partner() uuid.UUID {
	if s.own.ID == s.partnership.StoreID {
		return s.partnership.ConsignorID
	}
	return s.partnership.StoreID
}

func (s *Service) open(ctx context.Context, repo Repository, actor Actor, partnershipID uuid.UUID) (scope, error) {
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return scope{}, err
	}
	partnership, err := repo.LockPartnership(ctx, partnershipID, own.ID)
	if err != nil {
		return scope{}, err
	}
	if partnership.Status != statusActive && partnership.Status != statusEnding {
		return scope{}, domain.ErrNotActive
	}
	return scope{own: own, partnership: partnership}, nil
}

func (s *Service) Record(ctx context.Context, actor Actor, input RecordInput) (uuid.UUID, error) {
	var countID uuid.UUID
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		sc, err := s.open(ctx, repo, actor, input.PartnershipID)
		if err != nil {
			return err
		}
		if existing, err := repo.CountByIdempotency(ctx, sc.own.ID, input.IdempotencyKey); err != nil || existing != nil {
			if existing != nil {
				countID = *existing
			}
			return err
		}
		if err := s.ensureReady(ctx, repo, sc, input); err != nil {
			return err
		}
		count, err := s.newCount(ctx, repo, sc, actor, input)
		if err != nil {
			return err
		}
		countID = count.ID
		return s.apply(ctx, repo, sc, count, input.Lines)
	})
	return countID, err
}

func (s *Service) ensureReady(ctx context.Context, repo Repository, sc scope, input RecordInput) error {
	if sc.side() == domain.SideStore {
		pending, err := repo.PendingWaybills(ctx, sc.partnership.ID)
		if err != nil {
			return err
		}
		if pending > 0 {
			return domain.ErrPendingDropFirst
		}
	}
	if input.NoteKind != "" && !domain.IsKnownNoteKind(input.NoteKind) {
		return kernel.Invalid("note_kind", "OPTION_UNKNOWN")
	}
	if input.OccurredAt == nil {
		return nil
	}
	last, err := repo.LastDocumentAt(ctx, sc.partnership.ID)
	if err != nil {
		return err
	}
	if fields := domain.ValidateOccurredAt(*input.OccurredAt, s.Clock.Now(), last); len(fields) > 0 {
		return kernel.ValidationError{Fields: fields}
	}
	return nil
}

func (s *Service) newCount(ctx context.Context, repo Repository, sc scope, actor Actor, input RecordInput) (CountRecord, error) {
	now := s.Clock.Now()
	count := CountRecord{
		ID: s.IDs.NewID(), PartnershipID: sc.partnership.ID, AgreementID: sc.partnership.AgreementID, StoreID: sc.partnership.StoreID,
		ConsignorID: sc.partnership.ConsignorID, RecorderSide: sc.side(), RecorderOrgID: sc.own.ID, Status: domain.StatusRecorded,
		NoteKind: input.NoteKind, OccurredAt: now, ReceivedAt: now, RecordedBy: actor.UserID, IdempotencyKey: input.IdempotencyKey,
	}
	if count.NoteKind == "" {
		count.NoteKind = defaultNoteKind
	}
	if input.OccurredAt != nil {
		count.OccurredAt = *input.OccurredAt
	}
	number, err := repo.NextCountNumber(ctx, sc.partnership, now)
	count.Number = number
	if err != nil {
		return CountRecord{}, err
	}
	return count, repo.InsertCount(ctx, count)
}

func (s *Service) apply(ctx context.Context, repo Repository, sc scope, count CountRecord, inputs []LineInput) error {
	batches, err := repo.LockBatches(ctx, sc.partnership.ID)
	if err != nil {
		return err
	}
	byProduct := groupByProduct(batches)
	if err := ensureCovers(byProduct, inputs); err != nil {
		return err
	}
	hasSale := false
	for index, input := range inputs {
		isSale, err := s.applyLine(ctx, repo, count, lineRequest{index: index, input: input, batches: byProduct[input.ProductID]})
		if err != nil {
			return err
		}
		hasSale = hasSale || isSale
	}
	if err := s.journal().CountRecorded(ctx, count.ID); err != nil {
		return err
	}
	return s.afterRecord(ctx, repo, sc, count, hasSale)
}

func groupByProduct(batches []Batch) map[uuid.UUID][]Batch {
	grouped := map[uuid.UUID][]Batch{}
	for _, batch := range batches {
		if batch.Remaining > 0 {
			grouped[batch.ProductID] = append(grouped[batch.ProductID], batch)
		}
	}
	return grouped
}

func ensureCovers(byProduct map[uuid.UUID][]Batch, inputs []LineInput) error {
	seen := map[uuid.UUID]bool{}
	for _, input := range inputs {
		if _, hasStock := byProduct[input.ProductID]; !hasStock || seen[input.ProductID] {
			return domain.ErrStockChanged
		}
		seen[input.ProductID] = true
	}
	if len(seen) != len(byProduct) {
		return domain.ErrStockChanged
	}
	if len(inputs) == 0 {
		return kernel.Invalid("lines", "ITEMS_REQUIRED")
	}
	return nil
}

type lineRequest struct {
	index   int
	input   LineInput
	batches []Batch
}

func (s *Service) applyLine(ctx context.Context, repo Repository, count CountRecord, request lineRequest) (bool, error) {
	line := domain.Line{
		ProductKey: request.input.ProductID.String(), Expected: request.input.ExpectedQty, Remaining: request.input.RemainingQty,
		Returned: request.input.ReturnedQty, ReturnReason: request.input.ReturnReason, ReturnNote: request.input.ReturnNote,
	}
	domainBatches, recorded := toDomain(request.batches)
	if err := domain.ValidateLine(request.index, line, recorded); err != nil {
		return false, err
	}
	result, err := domain.Allocate(line, domainBatches)
	if err != nil {
		return false, err
	}
	record := LineRecord{ID: s.IDs.NewID(), CountID: count.ID, ProductID: request.input.ProductID, Recorded: recorded, Sold: result.Sold, Line: line}
	if err := repo.InsertLine(ctx, record); err != nil {
		return false, err
	}
	return len(result.Sales) > 0, s.persistAllocations(ctx, repo, count, record, result)
}

func toDomain(batches []Batch) ([]domain.Batch, int) {
	converted := make([]domain.Batch, 0, len(batches))
	recorded := 0
	for _, batch := range batches {
		converted = append(converted, domain.Batch{Key: batch.ID.String(), ExpiresOn: batch.ExpiresOn, ReceivedAt: batch.StockedAt, Remaining: batch.Remaining, Terms: batch.Terms})
		recorded += batch.Remaining
	}
	return converted, recorded
}

func (s *Service) persistAllocations(ctx context.Context, repo Repository, count CountRecord, line LineRecord, result domain.LineResult) error {
	for _, sale := range result.Sales {
		err := repo.RecordSale(ctx, SaleRecord{
			PartnershipID: count.PartnershipID, LineID: line.ID, BatchID: uuid.MustParse(sale.BatchKey), ProductID: line.ProductID,
			Allocation: sale, CountID: count.ID, CountNumber: count.Number, At: count.OccurredAt,
		})
		if err != nil {
			return err
		}
	}
	for _, returned := range result.Returns {
		err := repo.RecordReturn(ctx, ReturnRecord{
			PartnershipID: count.PartnershipID, LineID: line.ID, BatchID: uuid.MustParse(returned.BatchKey), ProductID: line.ProductID,
			Qty: returned.Qty, Reason: line.Line.ReturnReason, CountID: count.ID, CountNumber: count.Number, At: count.OccurredAt,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) afterRecord(ctx context.Context, repo Repository, sc scope, count CountRecord, hasSale bool) error {
	now := s.Clock.Now()
	if err := repo.ScheduleDeemed(ctx, count.ID, now.Add(domain.ConfirmWindow)); err != nil {
		return err
	}
	notice := Notice{Type: "COUNT_RECORDED", Title: sc.own.Name + " mencatat Hitung Sisa " + count.Number, Link: countLink + count.ID.String(), At: now}
	if err := repo.Notify(ctx, sc.partner(), notice); err != nil {
		return err
	}
	if err := s.Disputes.SupersedeRemaining(ctx, sc.partnership.ID); err != nil {
		return err
	}
	if !hasSale || sc.partnership.Schedule != scheduleOnCount {
		return nil
	}
	return s.Settlements.IssueOnCount(ctx, sc.partnership.ID, now)
}
