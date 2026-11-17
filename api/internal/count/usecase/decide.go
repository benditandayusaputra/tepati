package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/count/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	confirmManual = "MANUAL"
	confirmAuto   = "AUTO"
)

type openCount struct {
	scope
	count CountRecord
}

func (s *Service) lockCount(ctx context.Context, repo Repository, actor Actor, countID uuid.UUID) (openCount, error) {
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return openCount{}, err
	}
	visible, err := repo.Count(ctx, countID, own.ID)
	if err != nil {
		return openCount{}, err
	}
	partnership, err := repo.LockPartnership(ctx, visible.PartnershipID, own.ID)
	if err != nil {
		return openCount{}, err
	}
	count, err := repo.LockCount(ctx, countID)
	if err != nil {
		return openCount{}, err
	}
	sc := scope{own: own, partnership: partnership}
	if count.Status != domain.StatusRecorded || sc.side() == count.RecorderSide {
		return openCount{}, domain.ErrAlreadyDecided
	}
	return openCount{scope: sc, count: count}, nil
}

func (s *Service) Confirm(ctx context.Context, actor Actor, countID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.lockCount(ctx, repo, actor, countID)
		if err != nil {
			return err
		}
		return s.confirm(ctx, repo, open.count, confirmation{byUser: &actor.UserID, method: confirmManual})
	})
}

type confirmation struct {
	byUser *uuid.UUID
	method string
}

func (s *Service) confirm(ctx context.Context, repo Repository, count CountRecord, by confirmation) error {
	now := s.Clock.Now()
	err := repo.UpdateStatus(ctx, StatusChange{CountID: count.ID, Status: domain.StatusConfirmed, ConfirmedBy: by.byUser, ConfirmMethod: by.method, At: now})
	if err != nil {
		return err
	}
	if err := s.journal().CountConfirmed(ctx, count.ID); err != nil {
		return err
	}
	if err := repo.CancelDeadlines(ctx, count.ID, now); err != nil {
		return err
	}
	return repo.Notify(ctx, count.RecorderOrgID, Notice{
		Type: "COUNT_CONFIRMED", Title: "Hitung Sisa " + count.Number + " dikonfirmasi", Link: countLink + count.ID.String(), At: now,
	})
}

type RejectInput struct {
	Reason          string
	Note            string
	Proposal        map[string]int64
	EvidenceFileIDs []uuid.UUID
}

func (s *Service) Reject(ctx context.Context, actor Actor, countID uuid.UUID, input RejectInput) error {
	if fields := domain.ValidateRejection(input.Reason, input.Note); len(fields) > 0 {
		return kernel.ValidationError{Fields: fields}
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.lockCount(ctx, repo, actor, countID)
		if err != nil {
			return err
		}
		if err := ensureNotPaid(ctx, repo, countID); err != nil {
			return err
		}
		disputeID, err := s.openDispute(ctx, repo, open, disputeRequest{actor: actor, input: input})
		if err != nil {
			return err
		}
		if err := s.holdForStore(ctx, repo, open, disputeID); err != nil {
			return err
		}
		now := s.Clock.Now()
		if err := repo.UpdateStatus(ctx, StatusChange{CountID: countID, Status: domain.StatusDisputed, At: now}); err != nil {
			return err
		}
		return repo.CancelDeadlines(ctx, countID, now)
	})
}

func ensureNotPaid(ctx context.Context, repo Repository, countID uuid.UUID) error {
	settlement, err := repo.SettlementOf(ctx, countID)
	if err != nil {
		return err
	}
	if settlement != nil && settlement.HasConfirmedPayment {
		return domain.ErrLockedByPayment
	}
	return nil
}

type disputeRequest struct {
	actor Actor
	input RejectInput
}

func (s *Service) openDispute(ctx context.Context, repo Repository, open openCount, request disputeRequest) (uuid.UUID, error) {
	lines, err := repo.Lines(ctx, open.count.ID)
	if err != nil {
		return uuid.Nil, err
	}
	isBounded, err := domain.ClassifyRejection(request.input.Reason, rejectionLines(lines), request.input.Proposal)
	if err != nil {
		return uuid.Nil, err
	}
	return s.Disputes.Open(ctx, DisputeRequest{
		SubjectID: open.count.ID, SubjectNumber: open.count.Number, PartnershipID: open.count.PartnershipID, ClaimantSide: open.side(),
		Reason: request.input.Reason, Note: request.input.Note, Proposal: request.input.Proposal, IsBounded: isBounded,
		EvidenceFileIDs: request.input.EvidenceFileIDs, OpenedBy: request.actor.UserID,
	})
}

func rejectionLines(lines []LineView) []domain.RejectionLine {
	converted := make([]domain.RejectionLine, 0, len(lines))
	for _, line := range lines {
		converted = append(converted, domain.RejectionLine{
			ProductKey: line.ProductID.String(), Recorded: line.Recorded, Remaining: line.Remaining, Returned: line.Returned,
		})
	}
	return converted
}

func (s *Service) holdForStore(ctx context.Context, repo Repository, open openCount, disputeID uuid.UUID) error {
	if open.side() != domain.SideStore {
		return nil
	}
	settlementIDs, err := repo.HoldAllocations(ctx, open.count.ID, disputeID)
	if err != nil {
		return err
	}
	for _, settlementID := range settlementIDs {
		if err := s.Settlements.Rebuild(ctx, settlementID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ConfirmByDeadline(ctx context.Context, countID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		partnershipID, storeID, err := repo.CountOwners(ctx, countID)
		if err != nil {
			return err
		}
		if _, err := repo.LockPartnership(ctx, partnershipID, storeID); err != nil {
			return err
		}
		count, err := repo.LockCount(ctx, countID)
		if err != nil {
			return err
		}
		if count.Status != domain.StatusRecorded || s.Clock.Now().Before(count.ReceivedAt.Add(domain.ConfirmWindow)) {
			return nil
		}
		return s.confirm(ctx, repo, count, confirmation{method: confirmAuto})
	})
}

type SheetLine struct {
	ProductID   uuid.UUID
	ProductName string
	SKU         string
	Unit        string
	Recorded    int
	Terms       domain.Terms
	Batches     []Batch
	StoreFault  string
}

type Sheet struct {
	Partnership     Partnership
	MySide          string
	Lines           []SheetLine
	PendingWaybills int
}

func (s *Service) Sheet(ctx context.Context, actor Actor, partnershipID uuid.UUID) (Sheet, error) {
	repo := s.Store.Reader()
	var sheet Sheet
	err := s.Store.InTx(ctx, func(ctx context.Context, tx Repository) error {
		sc, err := s.open(ctx, tx, actor, partnershipID)
		if err != nil {
			return err
		}
		sheet.Partnership, sheet.MySide = sc.partnership, sc.side()
		sheet.PendingWaybills, err = tx.PendingWaybills(ctx, partnershipID)
		return err
	})
	if err != nil {
		return Sheet{}, err
	}
	batches, err := repo.Batches(ctx, partnershipID)
	if err != nil {
		return Sheet{}, err
	}
	sheet.Lines = sheetLines(batches)
	faults, err := repo.StoreFaultClosures(ctx, partnershipID)
	if err != nil {
		return Sheet{}, err
	}
	for index := range sheet.Lines {
		sheet.Lines[index].StoreFault = faults[sheet.Lines[index].ProductID]
	}
	return sheet, nil
}

func sheetLines(batches []Batch) []SheetLine {
	lines := []SheetLine{}
	index := map[uuid.UUID]int{}
	for _, batch := range batches {
		if batch.Remaining <= 0 {
			continue
		}
		position, found := index[batch.ProductID]
		if !found {
			index[batch.ProductID] = len(lines)
			lines = append(lines, SheetLine{ProductID: batch.ProductID, ProductName: batch.ProductName, SKU: batch.SKU, Unit: batch.Unit, Terms: batch.Terms})
			position = len(lines) - 1
		}
		lines[position].Recorded += batch.Remaining
		lines[position].Batches = append(lines[position].Batches, batch)
	}
	return lines
}

type Detail struct {
	Count      CountRecord
	MySide     string
	Lines      []LineView
	Total      domain.Money
	Settlement *SettlementRef
	CanDecide  bool
	DeemedAt   *time.Time
}

func (s *Service) Get(ctx context.Context, actor Actor, countID uuid.UUID) (Detail, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return Detail{}, err
	}
	count, err := repo.Count(ctx, countID, own.ID)
	if err != nil {
		return Detail{}, err
	}
	lines, err := repo.Lines(ctx, countID)
	if err != nil {
		return Detail{}, err
	}
	settlement, err := repo.SettlementOf(ctx, countID)
	if err != nil {
		return Detail{}, err
	}
	side := domain.SideConsignor
	if own.ID == count.StoreID {
		side = domain.SideStore
	}
	detail := Detail{Count: count, MySide: side, Lines: lines, Settlement: settlement}
	for _, line := range lines {
		detail.Total = detail.Total.Add(line.Money)
	}
	if count.Status == domain.StatusRecorded {
		deemed := count.ReceivedAt.Add(domain.ConfirmWindow)
		detail.DeemedAt, detail.CanDecide = &deemed, side != count.RecorderSide
	}
	return detail, nil
}

func (s *Service) List(ctx context.Context, actor Actor, partnershipID *uuid.UUID) ([]CountRecord, uuid.UUID, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return nil, uuid.Nil, err
	}
	counts, err := repo.Counts(ctx, own.ID, partnershipID)
	return counts, own.ID, err
}
