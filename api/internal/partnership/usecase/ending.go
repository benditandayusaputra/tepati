package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/partnership/domain"
)

func (s *Service) RequestEnding(ctx context.Context, actor Actor, partnershipID uuid.UUID, request domain.EndingRequest) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		own, err := repo.OwnedOrganization(ctx, actor.UserID)
		if err != nil {
			return err
		}
		locked, err := repo.Lock(ctx, partnershipID, own.ID)
		if err != nil {
			return err
		}
		if locked.Status != domain.StatusActive {
			return domain.ErrNotActive
		}
		now := s.Clock.Now()
		if fields := domain.ValidateEnding(request, domain.LocalDate(now, locked.StoreZone)); len(fields) > 0 {
			return kernel.ValidationError{Fields: fields}
		}
		change := EndingChange{PartnershipID: partnershipID, RequestedBy: own.ID, At: now, Request: request}
		if err := repo.RequestEnding(ctx, change); err != nil {
			return err
		}
		partner := locked.ConsignorID
		if own.ID == locked.ConsignorID {
			partner = locked.StoreID
		}
		return repo.Notify(ctx, partner, Notice{
			Type: "PARTNERSHIP_ENDING_REQUESTED", Title: own.Name + " mengajukan pengakhiran kemitraan",
			Link: partnerLink + partnershipID.String(), At: now,
		})
	})
}

func (s *Service) WithdrawEnding(ctx context.Context, actor Actor, partnershipID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		own, err := repo.OwnedOrganization(ctx, actor.UserID)
		if err != nil {
			return err
		}
		locked, err := repo.Lock(ctx, partnershipID, own.ID)
		if err != nil {
			return err
		}
		if locked.Status != domain.StatusEnding {
			return domain.ErrNotActive
		}
		if locked.RequestedBy == nil || *locked.RequestedBy != own.ID {
			return kernel.ErrForbidden
		}
		return repo.WithdrawEnding(ctx, partnershipID)
	})
}
