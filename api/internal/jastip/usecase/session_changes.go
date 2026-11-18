package usecase

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type AdjustInput struct {
	SessionID uuid.UUID
	Limits    domain.Limits
}

type CancelSessionInput struct {
	SessionID uuid.UUID
	Reason    string
}

func (s *Service) UpdateDraft(ctx context.Context, actor Actor, sessionID uuid.UUID, input SessionInput) error {
	now := s.Clock.Now()
	if fields := domain.ValidateSession(input.SessionInput, now); len(fields) > 0 {
		return kernel.ValidationError{Fields: fields}
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		session, err := s.ownSession(ctx, repo, actor, sessionID)
		if err != nil {
			return err
		}
		if session.Status != domain.SessionDraft {
			return domain.ErrSessionAction
		}
		return repo.UpdateDraftSession(ctx, draftSession(session, input), now)
	})
}

func draftSession(base Session, input SessionInput) Session {
	base.Title, base.Description = strings.TrimSpace(input.Title), input.Description
	base.OrderDeadline, base.ShopStart, base.ShopEnd = input.OrderDeadline, input.ShopStart, input.ShopEnd
	base.ArriveFrom, base.ArriveTo, base.Handover = input.ArriveFrom, input.ArriveTo, input.Handover
	base.Schemes, base.Terms, base.ApprovalMinutes = input.Schemes, input.Terms, input.ApprovalMinutes
	base.OrderQuota, base.UnitQuota = input.OrderQuota, input.UnitQuota
	return base
}

func sessionInputOf(session Session) domain.SessionInput {
	return domain.SessionInput{
		Title: session.Title, OrderDeadline: session.OrderDeadline, ShopStart: session.ShopStart, ShopEnd: session.ShopEnd,
		ArriveFrom: session.ArriveFrom, ArriveTo: session.ArriveTo, Handover: session.Handover, Schemes: session.Schemes,
		Terms: session.Terms, OrderQuota: session.OrderQuota, UnitQuota: session.UnitQuota,
	}
}

func sessionFactsOf(session Session, now time.Time, hasPurchases bool) domain.SessionFacts {
	return domain.SessionFacts{Status: session.Status, ShopStart: session.ShopStart, Now: now, HasPurchases: hasPurchases}
}

func (s *Service) AdjustSession(ctx context.Context, actor Actor, input AdjustInput) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		session, err := s.ownSession(ctx, repo, actor, input.SessionID)
		if err != nil {
			return err
		}
		now := s.Clock.Now()
		if !domain.ActionsOf(sessionFactsOf(session, now, false)).CanAdjust {
			return domain.ErrSessionAction
		}
		current := domain.Limits{Description: session.Description, OrderDeadline: session.OrderDeadline, OrderQuota: session.OrderQuota, UnitQuota: session.UnitQuota}
		facts := domain.AdjustFacts{Status: session.Status, Current: current, Next: input.Limits, ShopStart: session.ShopStart, Now: now}
		if fields := domain.ValidateAdjust(facts); len(fields) > 0 {
			return kernel.ValidationError{Fields: fields}
		}
		change := SessionChange{Limits: input.Limits, Status: domain.StatusAfterAdjust(facts), At: now}
		if err := repo.AdjustSession(ctx, session.ID, change); err != nil {
			return err
		}
		if input.Limits.OrderDeadline.Equal(session.OrderDeadline) {
			return nil
		}
		return repo.ScheduleDeadline(ctx, DeadlineSessionClose, session.ID, input.Limits.OrderDeadline)
	})
}

func (s *Service) CloseSession(ctx context.Context, actor Actor, sessionID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		session, err := s.ownSession(ctx, repo, actor, sessionID)
		if err != nil {
			return err
		}
		now := s.Clock.Now()
		if !domain.ActionsOf(sessionFactsOf(session, now, false)).CanClose {
			return domain.ErrSessionAction
		}
		return repo.SetSessionStatus(ctx, sessionID, domain.SessionClosed, now)
	})
}

func (s *Service) CancelSession(ctx context.Context, signer Signer, input CancelSessionInput) error {
	if err := domain.ValidReason(input.Reason); err != nil {
		return err
	}
	if !signer.HasFreshStepUp {
		return ErrStepUpRequired
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		session, err := s.ownSession(ctx, repo, Actor{UserID: signer.UserID}, input.SessionID)
		if err != nil {
			return err
		}
		if err := s.ensureCancellable(ctx, repo, session); err != nil {
			return err
		}
		if err := s.cancelSessionOrders(ctx, repo, session.ID, strings.TrimSpace(input.Reason)); err != nil {
			return err
		}
		return repo.SetSessionStatus(ctx, session.ID, domain.SessionCancelled, s.Clock.Now())
	})
}

func (s *Service) ensureCancellable(ctx context.Context, repo Repository, session Session) error {
	hasPurchases, err := repo.SessionHasPurchases(ctx, session.ID)
	if err != nil {
		return err
	}
	if hasPurchases {
		return domain.ErrCannotCancelBought
	}
	if !domain.ActionsOf(sessionFactsOf(session, s.Clock.Now(), false)).CanCancel {
		return domain.ErrSessionAction
	}
	return nil
}

func (s *Service) cancelSessionOrders(ctx context.Context, repo Repository, sessionID uuid.UUID, reason string) error {
	orders, err := repo.OrdersOfSession(ctx, sessionID)
	if err != nil {
		return err
	}
	slices.SortFunc(orders, func(a, b OrderSummary) int { return bytes.Compare(a.ID[:], b.ID[:]) })
	for _, order := range orders {
		if !isEarlyOrder(order.Status) {
			continue
		}
		view, err := s.lockedView(ctx, repo, order.ID)
		if err != nil {
			return err
		}
		if hasBought(view.Order) {
			return domain.ErrCannotCancelBought
		}
		if err := s.cancel(ctx, repo, view, cancellation{code: domain.CancelByJastiper, note: reason}); err != nil {
			return err
		}
	}
	return nil
}

func isEarlyOrder(status string) bool {
	return status == domain.OrderAgreed || status == domain.OrderActive
}

func (s *Service) DuplicateSession(ctx context.Context, actor Actor, sessionID uuid.UUID) (uuid.UUID, error) {
	copyID := s.IDs.NewID()
	return copyID, s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		session, err := s.ownSession(ctx, repo, actor, sessionID)
		if err != nil {
			return err
		}
		items, err := repo.Items(ctx, sessionID)
		if err != nil {
			return err
		}
		now := s.Clock.Now()
		base := Session{ID: copyID, JastiperID: session.JastiperID, Code: sessionCode(copyID), Zone: session.Zone, Status: domain.SessionDraft, CreatedAt: now}
		input := SessionInput{SessionInput: domain.ShiftForDuplicate(sessionInputOf(session), now), Description: session.Description, ApprovalMinutes: session.ApprovalMinutes}
		if err := repo.InsertSession(ctx, draftSession(base, input)); err != nil {
			return err
		}
		return s.copyItems(ctx, repo, copyID, items)
	})
}

func (s *Service) copyItems(ctx context.Context, repo Repository, sessionID uuid.UUID, items []Item) error {
	now := s.Clock.Now()
	for index, item := range items {
		item.ID, item.SessionID, item.CreatedAt = s.IDs.NewID(), sessionID, now.Add(time.Duration(index)*time.Microsecond)
		if err := repo.InsertItem(ctx, item); err != nil {
			return err
		}
	}
	return nil
}
