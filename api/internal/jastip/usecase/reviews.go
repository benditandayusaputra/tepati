package usecase

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	minRating  = 1
	maxRating  = 5
	maxComment = 500
)

func (s *Service) ReviewOrder(ctx context.Context, actor Actor, orderID uuid.UUID, review Review) error {
	length := utf8.RuneCountInString(review.Comment)
	if review.Rating < minRating || review.Rating > maxRating || length > maxComment {
		return kernel.Invalid("rating", "REVIEW_INVALID")
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		order, err := repo.LockOrder(ctx, orderID)
		if err != nil {
			return err
		}
		if order.BuyerID != actor.UserID {
			return kernel.ErrNotFound
		}
		return s.saveReview(ctx, repo, order, review)
	})
}

func (s *Service) saveReview(ctx context.Context, repo Repository, order Order, review Review) error {
	existing, err := repo.Review(ctx, order.ID)
	if err != nil {
		return err
	}
	now := s.Clock.Now()
	if existing == nil {
		if !domain.CanReview(order.Status, order.ReceivedAt, now) {
			return domain.ErrNotAllowed
		}
		review.CreatedAt = now
		return repo.InsertReview(ctx, order.ID, review)
	}
	if !domain.CanEditReview(existing.CreatedAt, now) {
		return domain.ErrNotAllowed
	}
	return repo.UpdateReview(ctx, order.ID, review)
}

func (s *Service) ReplyReview(ctx context.Context, actor Actor, orderID uuid.UUID, reply string) error {
	if err := domain.ValidReply(reply); err != nil {
		return err
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		order, err := repo.LockOrder(ctx, orderID)
		if err != nil {
			return err
		}
		if _, err := s.ownSessionRead(ctx, repo, actor, order.Session); err != nil {
			return err
		}
		existing, err := repo.Review(ctx, orderID)
		if err != nil {
			return err
		}
		if existing == nil || existing.RepliedAt != nil {
			return domain.ErrNotAllowed
		}
		if err := repo.ReplyReview(ctx, orderID, strings.TrimSpace(reply), s.Clock.Now()); err != nil {
			return err
		}
		return s.notifyBuyer(ctx, repo, order, "JASTIP_REVIEW_REPLIED", "Jastiper membalas ulasan Anda untuk "+order.Number)
	})
}
