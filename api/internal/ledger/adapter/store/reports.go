package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/store/ledgerdb"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func (r repository) Entries(ctx context.Context, orgID uuid.UUID, query usecase.EntryQuery) ([]usecase.EntryRecord, error) {
	limit, err := database.Int32(query.Limit)
	if err != nil {
		return nil, err
	}
	offset, err := database.Int32(query.Offset)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListEntries(ctx, ledgerdb.ListEntriesParams{
		OrganizationID: orgID, FromDate: query.Period.From, ToDate: query.Period.To, Query: query.Text, PageLimit: limit, PageOffset: offset,
	})
	if err != nil {
		return nil, wrap(err, "list entries")
	}
	ids := make([]uuid.UUID, 0, len(rows))
	entries := make([]usecase.EntryRecord, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
		entries = append(entries, entryOf(ledgerdb.GetEntryRow(row)).EntryRecord)
	}
	lines, err := r.linesOf(ctx, ids)
	for index := range entries {
		entries[index].Lines = lines[entries[index].ID]
	}
	return entries, err
}

func entryOf(row ledgerdb.GetEntryRow) usecase.EntryView {
	return usecase.EntryView{EntryRecord: usecase.EntryRecord{
		ID: row.ID, Number: row.Number, Date: row.EntryDate, Kind: row.Kind, SourceType: row.SourceType,
		SourceNumber: row.SourceNumber, Confirmation: row.Confirmation, Description: row.Description, ReversesID: row.ReversesID,
	}, IsReversed: row.IsReversed}
}

func (r repository) linesOf(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]domain.Line, error) {
	rows, err := r.queries.EntryLines(ctx, ids)
	lines := map[uuid.UUID][]domain.Line{}
	for _, row := range rows {
		tag := ""
		if row.PartnershipID != nil {
			tag = row.PartnershipID.String()
		}
		lines[row.EntryID] = append(lines[row.EntryID], domain.Line{Account: row.AccountCode, Debit: row.Debit, Credit: row.Credit, Tag: tag})
	}
	return lines, wrap(err, "list entry lines")
}

func (r repository) Entry(ctx context.Context, orgID, entryID uuid.UUID) (usecase.EntryView, error) {
	row, err := r.queries.GetEntry(ctx, ledgerdb.GetEntryParams{ID: entryID, OrganizationID: orgID})
	if err != nil {
		return usecase.EntryView{}, notFoundOr(err, "get entry")
	}
	entry := entryOf(row)
	lines, err := r.linesOf(ctx, []uuid.UUID{entryID})
	entry.Lines = lines[entryID]
	return entry, err
}

func (r repository) AccountTotals(ctx context.Context, orgID uuid.UUID, period usecase.Period) ([]domain.AccountBalance, error) {
	rows, err := r.queries.AccountTotals(ctx, ledgerdb.AccountTotalsParams{OrganizationID: orgID, FromDate: period.From, ToDate: period.To})
	balances := make([]domain.AccountBalance, 0, len(rows))
	for _, row := range rows {
		balances = append(balances, domain.AccountBalance{Code: row.AccountCode, Debit: row.Debit, Credit: row.Credit})
	}
	return balances, wrap(err, "account totals")
}

func (r repository) RevenueSplit(ctx context.Context, orgID uuid.UUID, period usecase.Period) (int64, int64, error) {
	row, err := r.queries.RevenueByConfirmation(ctx, ledgerdb.RevenueByConfirmationParams{OrganizationID: orgID, FromDate: period.From, ToDate: period.To})
	return row.Confirmed, row.Total, wrap(err, "revenue split")
}

func (r repository) AccountLedger(ctx context.Context, orgID uuid.UUID, account string, period usecase.Period) ([]usecase.LedgerRow, error) {
	rows, err := r.queries.AccountLedger(ctx, ledgerdb.AccountLedgerParams{OrganizationID: orgID, AccountCode: account, FromDate: period.From, ToDate: period.To})
	ledger := make([]usecase.LedgerRow, 0, len(rows))
	for _, row := range rows {
		ledger = append(ledger, usecase.LedgerRow{EntryID: row.ID, Number: row.Number, Date: row.EntryDate, Description: row.Description, Debit: row.Debit, Credit: row.Credit})
	}
	return ledger, wrap(err, "account ledger")
}

func (r repository) PartnerTotals(ctx context.Context, orgID uuid.UUID, period usecase.Period) (map[uuid.UUID]map[string]int64, error) {
	rows, err := r.queries.PartnerTotals(ctx, ledgerdb.PartnerTotalsParams{OrganizationID: orgID, FromDate: period.From, ToDate: period.To})
	totals := map[uuid.UUID]map[string]int64{}
	for _, row := range rows {
		if row.PartnershipID == nil {
			continue
		}
		if totals[*row.PartnershipID] == nil {
			totals[*row.PartnershipID] = map[string]int64{}
		}
		totals[*row.PartnershipID][row.AccountCode] = row.Net
	}
	return totals, wrap(err, "partner totals")
}

func (r repository) PartnerNames(ctx context.Context, orgID uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := r.queries.PartnerNames(ctx, orgID)
	names := make(map[uuid.UUID]string, len(rows))
	for _, row := range rows {
		names[row.ID] = row.Name
	}
	return names, wrap(err, "partner names")
}

func (r repository) InsertAsset(ctx context.Context, asset usecase.AssetRecord) error {
	months, err := database.Int32(asset.Asset.UsefulMonths)
	if err != nil {
		return err
	}
	err = r.queries.InsertAsset(ctx, ledgerdb.InsertAssetParams{
		ID: asset.ID, OrganizationID: asset.OrgID, Name: asset.Name, AccountCode: asset.Asset.Account, AcquiredOn: asset.Asset.AcquiredOn,
		Cost: asset.Asset.Cost, Residual: asset.Asset.Residual, UsefulMonths: months, Method: asset.Asset.Method, CreatedAt: asset.CreatedAt,
	})
	if database.IsCheckViolation(err) {
		return kernel.Invalid("account", "ASSET_INVALID")
	}
	return wrap(err, "insert asset")
}

func (r repository) Assets(ctx context.Context, orgID uuid.UUID) ([]usecase.AssetRecord, error) {
	rows, err := r.queries.ListAssets(ctx, orgID)
	assets := make([]usecase.AssetRecord, 0, len(rows))
	for _, row := range rows {
		assets = append(assets, assetOf(orgID, ledgerdb.LockAssetRow(row)))
	}
	return assets, wrap(err, "list assets")
}

func assetOf(orgID uuid.UUID, row ledgerdb.LockAssetRow) usecase.AssetRecord {
	return usecase.AssetRecord{
		ID: row.ID, OrgID: orgID, Name: row.Name, DisposedOn: row.DisposedOn, Proceeds: row.DisposalProceeds,
		Asset: domain.Asset{Account: row.AccountCode, Cost: row.Cost, Residual: row.Residual, UsefulMonths: int(row.UsefulMonths), Method: row.Method, AcquiredOn: row.AcquiredOn},
	}
}

func (r repository) LockAsset(ctx context.Context, orgID, assetID uuid.UUID) (usecase.AssetRecord, error) {
	row, err := r.queries.LockAsset(ctx, ledgerdb.LockAssetParams{ID: assetID, OrganizationID: orgID})
	if err != nil {
		return usecase.AssetRecord{}, notFoundOr(err, "lock asset")
	}
	return assetOf(orgID, row), nil
}

func (r repository) DisposeAsset(ctx context.Context, assetID uuid.UUID, on time.Time, proceeds int64) error {
	return wrap(r.queries.DisposeAsset(ctx, ledgerdb.DisposeAssetParams{ID: assetID, DisposedOn: &on, DisposalProceeds: &proceeds}), "dispose asset")
}

func (r repository) Asset(ctx context.Context, orgID, assetID uuid.UUID) (usecase.AssetRecord, error) {
	row, err := r.queries.GetAsset(ctx, ledgerdb.GetAssetParams{ID: assetID, OrganizationID: orgID})
	if err != nil {
		return usecase.AssetRecord{}, notFoundOr(err, "get asset")
	}
	return assetOf(orgID, ledgerdb.LockAssetRow(row)), nil
}

func (r repository) BooksInZone(ctx context.Context, zone string) ([]uuid.UUID, error) {
	ids, err := r.queries.BooksForDepreciation(ctx, zone)
	return ids, wrap(err, "list books in zone")
}
