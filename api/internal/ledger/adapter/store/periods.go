package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/store/ledgerdb"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/audit"
)

func (r repository) Periods(ctx context.Context, orgID uuid.UUID) ([]usecase.PeriodRecord, error) {
	rows, err := r.queries.ListPeriods(ctx, orgID)
	periods := make([]usecase.PeriodRecord, 0, len(rows))
	for _, row := range rows {
		period := usecase.PeriodRecord{Month: row.Month, ClosedAt: row.ClosedAt, ReopenedAt: row.ReopenedAt}
		if row.ReopenReason != nil {
			period.ReopenReason = *row.ReopenReason
		}
		periods = append(periods, period)
	}
	return periods, wrap(err, "list periods")
}

func (r repository) ClosePeriod(ctx context.Context, orgID uuid.UUID, close usecase.PeriodClose) (bool, error) {
	count, err := r.queries.ClosePeriod(ctx, ledgerdb.ClosePeriodParams{OrganizationID: orgID, Month: close.Month, ClosedAt: close.At, ClosedBy: close.By})
	return count > 0, wrap(err, "close period")
}

func (r repository) ReopenPeriod(ctx context.Context, orgID uuid.UUID, reopen usecase.PeriodReopen) (bool, error) {
	count, err := r.queries.ReopenPeriod(ctx, ledgerdb.ReopenPeriodParams{
		OrganizationID: orgID, Month: reopen.Month, ReopenedAt: &reopen.At, ReopenedBy: &reopen.By, ReopenReason: &reopen.Reason,
	})
	return count > 0, wrap(err, "reopen period")
}

func (r repository) RecordAudit(ctx context.Context, entry usecase.AuditRecord) error {
	return audit.Record(ctx, r.db, audit.Entry{
		ID: entry.ID, ActorID: entry.ActorID, OrgID: &entry.OrgID, Action: entry.Action, EntityType: entry.EntityType,
		EntityID: entry.EntityID, Metadata: entry.Metadata, IP: entry.IP, At: entry.At,
	})
}

func (r repository) OperationalWarnings(ctx context.Context, orgID uuid.UUID) (usecase.OperationalCounts, error) {
	row, err := r.queries.OperationalWarnings(ctx, orgID)
	return usecase.OperationalCounts{GoodsInTransit: row.GoodsInTransit, OpenDisputes: row.OpenDisputes}, wrap(err, "operational warnings")
}
