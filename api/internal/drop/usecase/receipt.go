package usecase

import (
	"context"
	"strconv"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/drop/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type ReceiptLine struct {
	ProductID   uuid.UUID
	QtyReceived int
	Condition   string
}

type ReceiptInput struct {
	Lines        []ReceiptLine
	PhotoFileIDs []uuid.UUID
	IsInPerson   bool
}

func (s *Service) SubmitReceipt(ctx context.Context, actor Actor, dropID uuid.UUID, input ReceiptInput) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.openDrop(ctx, repo, actor, dropID)
		if err != nil {
			return err
		}
		if open.side() != domain.SideStore || open.drop.RecorderSide != domain.SideConsignor {
			return kernel.ErrForbidden
		}
		if open.drop.Status == domain.StatusInTransit {
			if err := s.arrive(ctx, repo, open, Arrival{DropID: dropID, Method: arrivalByStoreScan, DistanceBucket: domain.BucketUnknown}); err != nil {
				return err
			}
			open.drop.Status = domain.StatusArrived
		}
		if open.drop.Status != domain.StatusArrived {
			return domain.ErrAlreadyDecided
		}
		return s.receive(ctx, repo, open, receiptRequest{actor: actor, input: input})
	})
}

type receiptRequest struct {
	actor Actor
	input ReceiptInput
}

func (s *Service) receive(ctx context.Context, repo Repository, open opened, request receiptRequest) error {
	photos, err := ownEvidence(ctx, repo, request.actor, request.input.PhotoFileIDs)
	if err != nil {
		return err
	}
	if !request.input.IsInPerson && len(photos) == 0 {
		return kernel.Invalid("photo_file_ids", "PHOTO_REQUIRED")
	}
	if err := requireCamera(photos); err != nil {
		return err
	}
	items, receipts, err := s.applyReceipt(ctx, repo, open.drop, request.input)
	if err != nil {
		return err
	}
	if err := s.stockIn(ctx, repo, open.drop, items); err != nil {
		return err
	}
	now := s.Clock.Now()
	if err := s.addEvidence(ctx, repo, open.drop, Evidence{Stage: stageReceipt, At: now, ByUser: request.actor.UserID}, photos); err != nil {
		return err
	}
	shortfall := domain.ShortfallOf(receipts)
	if err := s.record(ctx, repo, open.drop, Event{Kind: "RECEIPT", ByUser: &request.actor.UserID, ByOrg: open.own.ID, Payload: receiptPayload(receipts)}); err != nil {
		return err
	}
	return s.settleReceipt(ctx, repo, open, receiptOutcome{actor: request.actor, shortfall: shortfall, receipts: receipts, isInPerson: request.input.IsInPerson})
}

type receiptOutcome struct {
	actor      Actor
	shortfall  domain.Shortfall
	receipts   []domain.Receipt
	isInPerson bool
}

func (s *Service) settleReceipt(ctx context.Context, repo Repository, open opened, outcome receiptOutcome) error {
	method := domain.ConfirmManual
	if outcome.isInPerson {
		method = domain.ConfirmInPerson
	}
	if outcome.shortfall.Total == 0 || outcome.isInPerson {
		if outcome.shortfall.Total > 0 {
			payload := map[string]any{"qty": outcome.shortfall.Total}
			if err := s.record(ctx, repo, open.drop, Event{Kind: "RETURNED_BY_CONSIGNOR", ByOrg: open.own.ID, Payload: payload}); err != nil {
				return err
			}
		}
		return s.confirm(ctx, repo, open.drop, confirmation{method: method, byUser: &outcome.actor.UserID, byOrg: open.own.ID})
	}
	proposal := map[string]int64{}
	for _, line := range outcome.receipts {
		proposal[line.ProductKey] = int64(line.Received)
	}
	return s.dispute(ctx, repo, open.drop, DisputeRequest{
		ClaimantSide: domain.SideStore, Reason: outcome.shortfall.Reason(),
		Note:     "Diterima kurang " + strconv.Itoa(outcome.shortfall.Total) + " dari Surat Jalan " + open.drop.Number + ".",
		Proposal: proposal, IsBounded: isWithinTolerance(outcome.receipts), OpenedBy: outcome.actor.UserID,
	})
}

func isWithinTolerance(receipts []domain.Receipt) bool {
	for _, line := range receipts {
		if !kernel.IsWithinTolerance(line.Received-line.Declared, line.Declared) {
			return false
		}
	}
	return true
}

func (s *Service) applyReceipt(ctx context.Context, repo Repository, drop DropRecord, input ReceiptInput) ([]ItemRecord, []domain.Receipt, error) {
	items, err := repo.Items(ctx, drop.ID)
	if err != nil {
		return nil, nil, err
	}
	now := s.Clock.Now()
	receipts := make([]domain.Receipt, 0, len(items))
	for index, item := range items {
		line, found := lineFor(input.Lines, item.ProductID)
		if !found {
			return nil, nil, kernel.Invalid("lines", "ITEMS_REQUIRED")
		}
		receipts = append(receipts, domain.Receipt{
			ProductKey: item.ProductID.String(), Declared: item.QtyDeclared, Received: line.QtyReceived, Condition: line.Condition,
			HasPhoto: len(input.PhotoFileIDs) > 0, IsInPerson: input.IsInPerson,
		})
		received := line.QtyReceived
		items[index].QtyReceived, items[index].Condition, items[index].StockedAt = &received, line.Condition, &now
	}
	if fields := domain.ValidateReceipt(receipts); len(fields) > 0 {
		return nil, nil, kernel.ValidationError{Fields: fields}
	}
	for _, item := range items {
		if err := repo.SetReceived(ctx, item); err != nil {
			return nil, nil, err
		}
	}
	return items, receipts, nil
}

func lineFor(lines []ReceiptLine, productID uuid.UUID) (ReceiptLine, bool) {
	for _, line := range lines {
		if line.ProductID == productID {
			return line, true
		}
	}
	return ReceiptLine{}, false
}

func receiptPayload(receipts []domain.Receipt) map[string]any {
	lines := make([]any, 0, len(receipts))
	for _, receipt := range receipts {
		lines = append(lines, map[string]any{
			"product_id": receipt.ProductKey, "declared": receipt.Declared, "received": receipt.Received, "condition": receipt.Condition,
		})
	}
	return map[string]any{"lines": lines}
}

func (s *Service) ConfirmByDeadline(ctx context.Context, dropID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		drop, err := s.lockForSystem(ctx, repo, dropID)
		if err != nil {
			return err
		}
		if drop.Status != domain.StatusRecorded && drop.Status != domain.StatusArrived {
			return nil
		}
		if drop.Status == domain.StatusRecorded {
			return s.confirm(ctx, repo, drop, confirmation{method: domain.ConfirmAuto, byOrg: drop.RecorderOrgID})
		}
		return s.deemReceived(ctx, repo, drop)
	})
}

func (s *Service) deemReceived(ctx context.Context, repo Repository, drop DropRecord) error {
	due, err := s.dueSkippingClosed(ctx, drop, *drop.ArrivedAt, domain.ConfirmWindow)
	if err != nil {
		return err
	}
	if due.After(s.Clock.Now()) {
		return repo.ScheduleDeadline(ctx, DeadlineDeemed, drop.ID, due)
	}
	items, err := repo.Items(ctx, drop.ID)
	if err != nil {
		return err
	}
	now := s.Clock.Now()
	for index := range items {
		received := items[index].QtyDeclared
		items[index].QtyReceived, items[index].Condition, items[index].StockedAt = &received, domain.ConditionGood, &now
		if err := repo.SetReceived(ctx, items[index]); err != nil {
			return err
		}
	}
	if err := s.stockIn(ctx, repo, drop, items); err != nil {
		return err
	}
	return s.confirm(ctx, repo, drop, confirmation{method: domain.ConfirmAuto, byOrg: drop.StoreID})
}

func (s *Service) CancelStaleWaybill(ctx context.Context, dropID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		drop, err := s.lockForSystem(ctx, repo, dropID)
		if err != nil {
			return err
		}
		if drop.Status != domain.StatusInTransit || drop.DispatchedAt == nil {
			return nil
		}
		due, err := s.dueSkippingClosed(ctx, drop, *drop.DispatchedAt, domain.TransitCancel)
		if err != nil {
			return err
		}
		if due.After(s.Clock.Now()) {
			return repo.ScheduleDeadline(ctx, DeadlineTransit, drop.ID, due)
		}
		if err := s.cancel(ctx, repo, drop, cancellation{reason: "Tidak tercatat tiba"}); err != nil {
			return err
		}
		return repo.Notify(ctx, drop.RecorderOrgID, s.notice(drop, "WAYBILL_CANCELLED", "Surat Jalan "+drop.Number+" dibatalkan karena tidak tercatat tiba"))
	})
}

func (s *Service) lockForSystem(ctx context.Context, repo Repository, dropID uuid.UUID) (DropRecord, error) {
	partnershipID, storeID, err := repo.DropOwners(ctx, dropID)
	if err != nil {
		return DropRecord{}, err
	}
	partnership, err := repo.LockPartnership(ctx, partnershipID, storeID)
	if err != nil {
		return DropRecord{}, err
	}
	drop, err := repo.LockDrop(ctx, dropID)
	drop.ConsignorID, drop.StoreZone = partnership.ConsignorID, partnership.StoreZone
	return drop, err
}
