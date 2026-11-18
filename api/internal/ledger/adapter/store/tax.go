package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/store/ledgerdb"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

func (r repository) TaxRecords(ctx context.Context, orgID uuid.UUID, from, to time.Time) ([]domain.TaxRecord, error) {
	rows, err := r.queries.TaxRecords(ctx, ledgerdb.TaxRecordsParams{OrganizationID: orgID, FromMonth: from, ToMonth: to})
	records := make([]domain.TaxRecord, 0, len(rows))
	for _, row := range rows {
		record := domain.TaxRecord{Month: row.Month, Tax: row.TaxAmount, IsEstimateReversed: row.IsEstimateReversed, IsPaid: row.IsPaid}
		if row.IsPaid && row.PaidAmount != nil && row.Ntpn != nil {
			record.PaidOn, record.PaidAmount, record.NTPN = row.PaidOn, *row.PaidAmount, *row.Ntpn
		}
		records = append(records, record)
	}
	return records, wrap(err, "tax records")
}

func (r repository) InsertTaxEstimate(ctx context.Context, orgID uuid.UUID, estimate usecase.TaxEstimateRecord) error {
	return wrap(r.queries.InsertTaxEstimate(ctx, ledgerdb.InsertTaxEstimateParams{
		OrganizationID: orgID, Month: estimate.Month, GrossRevenue: estimate.Revenue, CumulativeBefore: estimate.CumulativeBefore,
		TaxableBase: estimate.TaxableBase, TaxAmount: estimate.Tax, EstimateEntryID: estimate.EntryID, CreatedAt: estimate.At,
	}), "insert tax estimate")
}

func (r repository) MarkTaxPaid(ctx context.Context, orgID uuid.UUID, payment usecase.TaxPaymentRecord) (bool, error) {
	count, err := r.queries.MarkTaxPaid(ctx, ledgerdb.MarkTaxPaidParams{
		OrganizationID: orgID, Month: payment.Month, PaidOn: &payment.PaidOn, PaidAmount: &payment.Amount, Ntpn: &payment.NTPN,
		PaymentEntryID: &payment.EntryID, PaidAt: &payment.At,
	})
	return count > 0, wrap(err, "mark tax paid")
}
