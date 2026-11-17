package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/drop/domain"
)

func (s *Service) CancelByStore(ctx context.Context, actor Actor, dropID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.openDrop(ctx, repo, actor, dropID)
		if err != nil {
			return err
		}
		if open.drop.Status != domain.StatusRecorded || open.drop.RecorderOrgID != open.own.ID {
			return domain.ErrCancelWindowClosed
		}
		hasMoved, err := repo.HasStockMovedOut(ctx, dropID)
		if err != nil {
			return err
		}
		if !domain.CanStoreCancel(open.drop.ReceivedAt, s.Clock.Now(), hasMoved) {
			return domain.ErrCancelWindowClosed
		}
		return s.cancel(ctx, repo, open.drop, cancellation{byUser: &actor.UserID, reason: "Dibatalkan pencatat", reverseStock: true})
	})
}

type cancellation struct {
	byUser       *uuid.UUID
	reason       string
	reverseStock bool
}

func (s *Service) cancel(ctx context.Context, repo Repository, drop DropRecord, request cancellation) error {
	now := s.Clock.Now()
	if request.reverseStock {
		if err := s.reverseStock(ctx, repo, drop); err != nil {
			return err
		}
	}
	err := repo.UpdateStatus(ctx, StatusChange{DropID: drop.ID, Status: domain.StatusCancelled, CancelReason: request.reason, At: now})
	if err != nil {
		return err
	}
	if err := s.journal().DropCancelled(ctx, drop.ID); err != nil {
		return err
	}
	if err := repo.CancelDeadlines(ctx, drop.ID, now); err != nil {
		return err
	}
	return s.record(ctx, repo, drop, Event{Kind: "CANCELLED", ByUser: request.byUser, Payload: map[string]any{"reason": request.reason}})
}

func (s *Service) reverseStock(ctx context.Context, repo Repository, drop DropRecord) error {
	items, err := repo.Items(ctx, drop.ID)
	if err != nil {
		return err
	}
	now := s.Clock.Now()
	for _, item := range items {
		if item.QtyReceived == nil || *item.QtyReceived == 0 {
			continue
		}
		reversal := Movement{PartnershipID: drop.PartnershipID, ProductID: item.ProductID, DropItemID: item.ID, Qty: -*item.QtyReceived, At: now, DropID: drop.ID, DropNumber: drop.Number}
		if err := repo.StockIn(ctx, reversal); err != nil {
			return err
		}
	}
	return nil
}
