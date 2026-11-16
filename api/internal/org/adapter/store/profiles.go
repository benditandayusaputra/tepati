package store

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/org/adapter/store/orgdb"
	"github.com/benditandayusaputra/tepati/api/internal/org/domain"
	"github.com/benditandayusaputra/tepati/api/internal/org/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func (r repository) SaveStoreProfile(ctx context.Context, orgID uuid.UUID, profile domain.StoreProfile, at time.Time) error {
	err := r.queries.UpsertStoreProfile(ctx, orgdb.UpsertStoreProfileParams{
		OrganizationID: orgID, StoreKind: &profile.StoreKind, AcceptedModels: profile.AcceptedModels,
		CommissionMinBps: smallInt(profile.CommissionMinBPS), CommissionMaxBps: smallInt(profile.CommissionMaxBPS),
		ConsignorRequirements: profile.ConsignorRequirements, UpdatedAt: at,
	})
	if err != nil {
		return fmt.Errorf("upsert store profile: %w", err)
	}
	if err := r.queries.DeleteStoreCategories(ctx, orgID); err != nil {
		return fmt.Errorf("clear store categories: %w", err)
	}
	for _, code := range profile.AcceptedCategoryCodes {
		if err := r.queries.InsertStoreCategory(ctx, orgdb.InsertStoreCategoryParams{OrganizationID: orgID, CategoryCode: code}); err != nil {
			return fmt.Errorf("insert store category: %w", err)
		}
	}
	return nil
}

func (r repository) StoreProfile(ctx context.Context, orgID uuid.UUID) (*domain.StoreProfile, error) {
	row, err := r.queries.GetStoreProfile(ctx, orgID)
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get store profile: %w", err)
	}
	categories, err := r.queries.ListStoreCategories(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("list store categories: %w", err)
	}
	return &domain.StoreProfile{
		StoreKind: valueOf(row.StoreKind), AcceptedModels: row.AcceptedModels,
		CommissionMinBPS: wideInt(row.CommissionMinBps), CommissionMaxBPS: wideInt(row.CommissionMaxBps),
		ConsignorRequirements: row.ConsignorRequirements, AcceptedCategoryCodes: categories,
	}, nil
}

func (r repository) SaveConsignorProfile(ctx context.Context, orgID uuid.UUID, profile domain.ConsignorProfile, at time.Time) error {
	return r.queries.UpsertConsignorProfile(ctx, orgdb.UpsertConsignorProfileParams{
		OrganizationID: orgID, DeliveryRadiusKm: smallInt(profile.DeliveryRadiusKm),
		DeliveryWeekdays: smallInts(profile.DeliveryWeekdays), TargetStoreKinds: profile.TargetStoreKinds,
		Nib: profile.NIB, DistributionPermit: profile.DistributionPermit, HalalCertificate: profile.HalalCertificate,
		CanSendSamples: profile.CanSendSamples, UpdatedAt: at,
	})
}

func (r repository) ConsignorProfile(ctx context.Context, orgID uuid.UUID) (*domain.ConsignorProfile, error) {
	row, err := r.queries.GetConsignorProfile(ctx, orgID)
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get consignor profile: %w", err)
	}
	return &domain.ConsignorProfile{
		DeliveryRadiusKm: wideInt(row.DeliveryRadiusKm), DeliveryWeekdays: wideInts(row.DeliveryWeekdays),
		TargetStoreKinds: row.TargetStoreKinds, NIB: row.Nib, DistributionPermit: row.DistributionPermit,
		HalalCertificate: row.HalalCertificate, CanSendSamples: row.CanSendSamples,
	}, nil
}

func (r repository) SaveJastiperProfile(ctx context.Context, orgID uuid.UUID, profile domain.JastiperProfile, at time.Time) error {
	return r.queries.UpsertJastiperProfile(ctx, orgdb.UpsertJastiperProfileParams{
		OrganizationID: orgID, HomeCityCode: &profile.HomeCityCode, FrequentCityCodes: profile.FrequentCityCodes,
		Categories: profile.Categories, Bio: profile.Bio, UpdatedAt: at,
	})
}

func (r repository) JastiperProfile(ctx context.Context, orgID uuid.UUID) (*domain.JastiperProfile, error) {
	row, err := r.queries.GetJastiperProfile(ctx, orgID)
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get jastiper profile: %w", err)
	}
	return &domain.JastiperProfile{
		HomeCityCode: valueOf(row.HomeCityCode), FrequentCityCodes: row.FrequentCityCodes,
		Categories: row.Categories, Bio: row.Bio,
	}, nil
}

func (r repository) Photos(ctx context.Context, orgID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.queries.ListOrgPhotos(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("list photos: %w", err)
	}
	photos := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		photos = append(photos, row.FileID)
	}
	return photos, nil
}

func (r repository) AddPhoto(ctx context.Context, orgID, fileID uuid.UUID, position int, at time.Time) error {
	if position < 1 || position > domain.MaxPhotos {
		return domain.ValidationError{Fields: []domain.FieldError{{Field: "photos", Code: "TOO_MANY"}}}
	}
	return r.queries.InsertOrgPhoto(ctx, orgdb.InsertOrgPhotoParams{
		OrganizationID: orgID, FileID: fileID, Position: int32(position), CreatedAt: at,
	})
}

func (r repository) RemovePhoto(ctx context.Context, orgID, fileID uuid.UUID) error {
	removed, err := r.queries.DeleteOrgPhoto(ctx, orgdb.DeleteOrgPhotoParams{OrganizationID: orgID, FileID: fileID})
	return affectedOne(removed, err, "delete photo")
}

func (r repository) AddPaymentMethod(ctx context.Context, method usecase.PaymentMethodRecord) error {
	return r.queries.InsertPaymentMethod(ctx, orgdb.InsertPaymentMethodParams{
		ID: method.ID, OrganizationID: method.OrgID, Method: string(method.Kind), BankName: method.BankName,
		AccountNumberEnc: method.SealedAccount, AccountHolder: method.AccountHolder, QrisFileID: method.QRISFileID,
		Note: method.Note, ChangedAt: method.ChangedAt, CoolingUntil: method.CoolingUntil,
	})
}

func (r repository) PaymentMethods(ctx context.Context, orgID uuid.UUID) ([]usecase.PaymentMethodRecord, error) {
	rows, err := r.queries.ListActivePaymentMethods(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("list payment methods: %w", err)
	}
	methods := make([]usecase.PaymentMethodRecord, 0, len(rows))
	for _, row := range rows {
		methods = append(methods, usecase.PaymentMethodRecord{
			ID: row.ID, OrgID: row.OrganizationID, Kind: domain.PaymentMethodKind(row.Method), BankName: row.BankName,
			SealedAccount: row.AccountNumberEnc, AccountHolder: row.AccountHolder, QRISFileID: row.QrisFileID,
			Note: row.Note, ChangedAt: row.ChangedAt, CoolingUntil: row.CoolingUntil,
		})
	}
	return methods, nil
}

func (r repository) DeactivatePaymentMethod(ctx context.Context, orgID, methodID uuid.UUID) error {
	removed, err := r.queries.DeactivatePaymentMethod(ctx, orgdb.DeactivatePaymentMethodParams{ID: methodID, OrganizationID: orgID})
	return affectedOne(removed, err, "deactivate payment method")
}

func affectedOne(rows int64, err error, action string) error {
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func valueOf(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}

func smallInt(value *int) *int32 {
	if value == nil || *value > math.MaxInt32 || *value < math.MinInt32 {
		return nil
	}
	converted := int32(*value)
	return &converted
}

func wideInt(value *int32) *int {
	if value == nil {
		return nil
	}
	converted := int(*value)
	return &converted
}

func smallInts(values []int) []int32 {
	converted := make([]int32, 0, len(values))
	for _, value := range values {
		if value >= 0 && value <= math.MaxInt32 {
			converted = append(converted, int32(value))
		}
	}
	return converted
}

func wideInts(values []int32) []int {
	converted := make([]int, 0, len(values))
	for _, value := range values {
		converted = append(converted, int(value))
	}
	return converted
}
