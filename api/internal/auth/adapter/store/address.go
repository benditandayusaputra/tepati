package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/adapter/store/authdb"
	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func (r repository) DeliveryAddresses(ctx context.Context, userID uuid.UUID) ([]usecase.DeliveryAddressRecord, error) {
	rows, err := r.queries.ListDeliveryAddresses(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list delivery addresses: %w", err)
	}
	records := make([]usecase.DeliveryAddressRecord, 0, len(rows))
	for _, row := range rows {
		records = append(records, usecase.DeliveryAddressRecord{
			ID: row.ID, UserID: userID, CityName: row.CityName, CreatedAt: row.CreatedAt,
			Address: domain.DeliveryAddress{
				Label: row.Label, Recipient: row.Recipient, Phone: row.Phone,
				Address: row.Address, CityCode: row.CityCode, PostalCode: row.PostalCode,
			},
		})
	}
	return records, nil
}

func (r repository) InsertDeliveryAddress(ctx context.Context, record usecase.DeliveryAddressRecord) (bool, error) {
	address := record.Address
	rows, err := r.queries.InsertDeliveryAddress(ctx, authdb.InsertDeliveryAddressParams{
		ID: record.ID, UserID: record.UserID, Label: address.Label, Recipient: address.Recipient,
		Phone: address.Phone, Address: address.Address, CityCode: address.CityCode,
		PostalCode: address.PostalCode, CreatedAt: record.CreatedAt,
	})
	if database.IsCheckViolation(err) {
		return false, domain.ErrAddressLimitReached
	}
	if err != nil {
		return false, fmt.Errorf("insert delivery address: %w", err)
	}
	return rows > 0, nil
}

func (r repository) DeleteDeliveryAddress(ctx context.Context, userID, addressID uuid.UUID) (bool, error) {
	rows, err := r.queries.DeleteDeliveryAddress(ctx, authdb.DeleteDeliveryAddressParams{ID: addressID, UserID: userID})
	if err != nil {
		return false, fmt.Errorf("delete delivery address: %w", err)
	}
	return rows > 0, nil
}
