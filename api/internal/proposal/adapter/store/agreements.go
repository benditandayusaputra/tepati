package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/adapter/store/proposaldb"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/domain"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/usecase"
)

type termColumns struct {
	schedule      string
	cutoff        *int32
	paymentTerm   int32
	rhythm        string
	weekdays      []int32
	windowStart   *int32
	windowEnd     *int32
	cutoffDays    int32
	cutoffMinutes int32
	failedFee     int64
	note          string
}

func termColumnsOf(terms domain.Terms) (termColumns, error) {
	columns := termColumns{schedule: terms.SettlementSchedule, rhythm: terms.CountRhythm, failedFee: terms.FailedDeliveryFee, note: terms.Note}
	var err error
	if columns.cutoff, err = database.OptionalInt32(terms.SettlementCutoff); err != nil {
		return termColumns{}, err
	}
	if columns.paymentTerm, err = database.Int32(terms.PaymentTermDays); err != nil {
		return termColumns{}, err
	}
	if columns.cutoffDays, err = database.Int32(terms.NoticeCutoffDays); err != nil {
		return termColumns{}, err
	}
	if columns.cutoffMinutes, err = database.Int32(terms.NoticeCutoffMinutes); err != nil {
		return termColumns{}, err
	}
	if columns.weekdays, err = database.Int32s(terms.StandingWeekdays); err != nil {
		return termColumns{}, err
	}
	if terms.StandingWindow != nil {
		start, startErr := database.Int32(terms.StandingWindow.Start)
		end, endErr := database.Int32(terms.StandingWindow.End)
		if startErr != nil || endErr != nil {
			return termColumns{}, fmt.Errorf("standing window: %w", database.ErrOutOfRange)
		}
		columns.windowStart, columns.windowEnd = &start, &end
	}
	return columns, nil
}

func termsOf(columns termColumns) domain.Terms {
	terms := domain.Terms{
		SettlementSchedule: columns.schedule, SettlementCutoff: database.OptionalInt(columns.cutoff),
		PaymentTermDays: int(columns.paymentTerm), CountRhythm: columns.rhythm,
		StandingWeekdays: database.Ints(columns.weekdays), NoticeCutoffDays: int(columns.cutoffDays),
		NoticeCutoffMinutes: int(columns.cutoffMinutes), FailedDeliveryFee: columns.failedFee, Note: columns.note,
	}
	if columns.windowStart != nil && columns.windowEnd != nil {
		terms.StandingWindow = &domain.Window{Start: int(*columns.windowStart), End: int(*columns.windowEnd)}
	}
	return terms
}

func (r repository) ActiveTerms(ctx context.Context, partnershipID uuid.UUID) (domain.Terms, error) {
	row, err := r.queries.GetActiveAgreement(ctx, partnershipID)
	if database.IsNoRows(err) {
		return domain.Terms{}, domain.ErrNotActive
	}
	if err != nil {
		return domain.Terms{}, fmt.Errorf("get active agreement: %w", err)
	}
	return termsOf(termColumns{
		schedule: row.SettlementSchedule, cutoff: row.SettlementCutoffMinute, paymentTerm: row.PaymentTermDays, rhythm: row.CountRhythm, weekdays: row.StandingWeekdays,
		windowStart: row.StandingWindowStart, windowEnd: row.StandingWindowEnd, cutoffDays: row.NoticeCutoffDays,
		cutoffMinutes: row.NoticeCutoffTime, failedFee: row.FailedDeliveryFee, note: row.Note,
	}), nil
}

func (r repository) OpenPartnership(ctx context.Context, opening usecase.PartnershipOpening) error {
	err := r.queries.InsertPartnership(ctx, proposaldb.InsertPartnershipParams{
		ID: opening.ID, ConsignorOrgID: opening.ConsignorID, StoreOrgID: opening.StoreID, StartedAt: opening.At,
		AgreementDocumentID: &opening.DocumentID,
	})
	if database.IsUniqueViolation(err, openPartnershipsIndex) {
		return domain.ErrPartnershipExists
	}
	if err != nil {
		return fmt.Errorf("insert partnership: %w", err)
	}
	return nil
}

func (r repository) ActivateAgreement(ctx context.Context, version usecase.AgreementVersion) error {
	if version.PreviousID != nil {
		if err := r.queries.SupersedeAgreement(ctx, *version.PreviousID); err != nil {
			return fmt.Errorf("supersede agreement: %w", err)
		}
	}
	terms, err := termColumnsOf(version.Terms)
	if err != nil {
		return err
	}
	number, err := database.Int32(version.Version)
	if err != nil {
		return err
	}
	err = r.queries.InsertAgreement(ctx, proposaldb.InsertAgreementParams{
		ID: version.ID, PartnershipID: version.PartnershipID, Version: number, NoticeCutoffDays: terms.cutoffDays,
		NoticeCutoffTime: terms.cutoffMinutes, FailedDeliveryFee: terms.failedFee, SourceDocumentID: &version.SourceDocumentID,
		SettlementSchedule: terms.schedule, SettlementCutoffMinute: terms.cutoff, PaymentTermDays: terms.paymentTerm,
		CountRhythm: terms.rhythm, StandingWeekdays: terms.weekdays, StandingWindowStart: terms.windowStart, StandingWindowEnd: terms.windowEnd,
		Note: terms.note, CreatedAt: version.At,
	})
	if err != nil {
		return fmt.Errorf("insert agreement: %w", err)
	}
	if err := r.copyPreviousItems(ctx, version); err != nil {
		return err
	}
	return r.insertAgreementItems(ctx, version)
}

func (r repository) copyPreviousItems(ctx context.Context, version usecase.AgreementVersion) error {
	if version.PreviousID == nil {
		return nil
	}
	previous, err := r.queries.ListAgreementItems(ctx, *version.PreviousID)
	if err != nil {
		return fmt.Errorf("list agreement items: %w", err)
	}
	replaced := map[uuid.UUID]bool{}
	for _, item := range version.Items {
		replaced[item.ProductID] = true
	}
	for _, item := range previous {
		if replaced[item.ProductID] {
			continue
		}
		err := r.queries.InsertAgreementItemCopy(ctx, proposaldb.InsertAgreementItemCopyParams{
			ID: r.ids.NewID(), AgreementID: version.ID, ProductID: item.ProductID, PricingModel: item.PricingModel,
			RetailPrice: item.RetailPrice, DepositPrice: item.DepositPrice, CommissionBps: item.CommissionBps, IsDiscontinued: item.IsDiscontinued,
		})
		if err != nil {
			return fmt.Errorf("copy agreement item: %w", err)
		}
	}
	return nil
}

func (r repository) insertAgreementItems(ctx context.Context, version usecase.AgreementVersion) error {
	for _, item := range version.Items {
		bps, err := database.OptionalInt32(item.Item.CommissionBPS)
		if err != nil {
			return err
		}
		err = r.queries.InsertAgreementItem(ctx, proposaldb.InsertAgreementItemParams{
			ID: r.ids.NewID(), AgreementID: version.ID, ProductID: item.ProductID, PricingModel: item.Item.PricingModel,
			RetailPrice: item.Item.RetailPrice, DepositPrice: item.Item.DepositPrice, CommissionBps: bps,
		})
		if err != nil {
			return fmt.Errorf("insert agreement item: %w", err)
		}
	}
	return nil
}
