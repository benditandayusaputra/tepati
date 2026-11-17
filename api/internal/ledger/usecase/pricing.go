package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

type PriceItem struct {
	ProductID     uuid.UUID
	Model         string
	Price         int64
	CommissionBPS int
}

type PriceNotice struct {
	ProductID uuid.UUID
	UnitCost  int64
	TargetBPS int
	Warning   domain.PriceWarning
}

func (s *Service) CheckPrices(ctx context.Context, actor Actor, items []PriceItem) ([]PriceNotice, error) {
	repo := s.Store.Reader()
	notices := []PriceNotice{}
	org, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	book, found, err := repo.Book(ctx, org.ID)
	if err != nil || !found {
		return notices, err
	}
	for _, item := range items {
		unitCost, err := s.standardUnitCost(ctx, repo, book.OrgID, item.ProductID)
		if err != nil {
			return nil, err
		}
		warning := domain.CheckPrice(domain.PriceCheck{Model: item.Model, Price: item.Price, CommissionBPS: item.CommissionBPS, UnitCost: unitCost, TargetBPS: book.TargetBPS})
		if warning.Kind != domain.WarningNone {
			notices = append(notices, PriceNotice{ProductID: item.ProductID, UnitCost: unitCost, TargetBPS: book.TargetBPS, Warning: warning})
		}
	}
	return notices, nil
}
