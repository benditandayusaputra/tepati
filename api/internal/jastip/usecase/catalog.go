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
	minItemName = 2
	maxItemName = 80
	maxPerBuyer = 100
)

func validItem(item Item) error {
	length := utf8.RuneCountInString(strings.TrimSpace(item.Name))
	if length < minItemName || length > maxItemName || !kernel.IsPrice(item.Estimate) || item.Estimate == 0 {
		return kernel.Invalid("name", "ITEM_INVALID")
	}
	if item.PerBuyerLimit < 0 || item.PerBuyerLimit > maxPerBuyer {
		return kernel.Invalid("per_buyer_limit", "PER_BUYER_RANGE")
	}
	return nil
}

func withBuyerLimit(item Item) Item {
	if item.PerBuyerLimit == 0 {
		item.PerBuyerLimit = maxPerBuyer
	}
	return item
}

func (s *Service) UpdateItem(ctx context.Context, actor Actor, item Item) error {
	if err := validItem(item); err != nil {
		return err
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		stored, err := s.draftItem(ctx, repo, actor, item.ID)
		if err != nil {
			return err
		}
		item.SessionID, item.CreatedAt = stored.SessionID, stored.CreatedAt
		return repo.UpdateItem(ctx, withBuyerLimit(item))
	})
}

func (s *Service) DeleteItem(ctx context.Context, actor Actor, itemID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		if _, err := s.draftItem(ctx, repo, actor, itemID); err != nil {
			return err
		}
		return repo.DeleteItem(ctx, itemID)
	})
}

func (s *Service) draftItem(ctx context.Context, repo Repository, actor Actor, itemID uuid.UUID) (Item, error) {
	item, err := repo.LockItem(ctx, itemID)
	if err != nil {
		return Item{}, err
	}
	session, err := s.ownSession(ctx, repo, actor, item.SessionID)
	if err != nil {
		return Item{}, err
	}
	if session.Status != domain.SessionDraft {
		return Item{}, domain.ErrSessionAction
	}
	return item, nil
}
