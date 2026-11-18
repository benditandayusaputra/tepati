package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
)

func (s *Service) DeliveryAddresses(ctx context.Context, userID uuid.UUID) ([]DeliveryAddressRecord, error) {
	records, err := s.Store.Reader().DeliveryAddresses(ctx, userID)
	if err != nil {
		return []DeliveryAddressRecord{}, fmt.Errorf("list delivery addresses: %w", err)
	}
	return records, nil
}

func (s *Service) AddDeliveryAddress(ctx context.Context, principal Principal, raw domain.DeliveryAddress) (uuid.UUID, error) {
	address, fields := domain.NormalizeDeliveryAddress(raw)
	if len(fields) > 0 {
		return uuid.Nil, domain.ValidationError{Fields: fields}
	}
	record := DeliveryAddressRecord{ID: s.IDs.NewID(), UserID: principal.UserID, Address: address, CreatedAt: s.Clock.Now()}
	err := s.Store.InTx(ctx, func(repo Repository) error {
		if err := repo.LockUser(ctx, principal.UserID); err != nil {
			return fmt.Errorf("lock user: %w", err)
		}
		isInserted, err := repo.InsertDeliveryAddress(ctx, record)
		if err != nil {
			return err
		}
		if !isInserted {
			return domain.ValidationError{Fields: []domain.FieldError{{Field: "city_code", Code: domain.CodeOptionUnknown}}}
		}
		return nil
	})
	if err != nil {
		return uuid.Nil, err
	}
	return record.ID, nil
}

func (s *Service) RemoveDeliveryAddress(ctx context.Context, principal Principal, addressID uuid.UUID) error {
	return s.Store.InTx(ctx, func(repo Repository) error {
		isDeleted, err := repo.DeleteDeliveryAddress(ctx, principal.UserID, addressID)
		if err != nil {
			return fmt.Errorf("delete delivery address: %w", err)
		}
		if !isDeleted {
			return domain.ErrNotFound
		}
		return nil
	})
}
