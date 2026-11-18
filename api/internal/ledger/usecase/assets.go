package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

const (
	sourceAssetPurchase = "ASSET_PURCHASE"
	sourceAssetDisposal = "ASSET_DISPOSAL"
	minAssetName        = 2
)

type AssetRepository interface {
	InsertAsset(ctx context.Context, asset AssetRecord) error
	Assets(ctx context.Context, orgID uuid.UUID) ([]AssetRecord, error)
	Asset(ctx context.Context, orgID, assetID uuid.UUID) (AssetRecord, error)
	LockAsset(ctx context.Context, orgID, assetID uuid.UUID) (AssetRecord, error)
	DisposeAsset(ctx context.Context, assetID uuid.UUID, on time.Time, proceeds int64) error
	PostedDepreciation(ctx context.Context, orgID uuid.UUID) ([]PostedMonth, error)
	InsertDepreciationLine(ctx context.Context, line DepreciationLine) error
	BooksInZone(ctx context.Context, zone string) ([]uuid.UUID, error)
	ScheduleDeadline(ctx context.Context, kind string, subjectID uuid.UUID, due time.Time) error
}

type AssetRecord struct {
	ID         uuid.UUID
	OrgID      uuid.UUID
	Name       string
	Asset      domain.Asset
	DisposedOn *time.Time
	Proceeds   *int64
	CreatedAt  time.Time
}

type AssetInput struct {
	Name     string
	Asset    domain.Asset
	PaidFrom string
}

func (s *Service) AddAsset(ctx context.Context, actor Actor, input AssetInput) (uuid.UUID, error) {
	creditAccount, isKnown := paidFromAccounts[input.PaidFrom]
	if !isKnown || len([]rune(input.Name)) < minAssetName {
		return uuid.Nil, kernel.Invalid("name", "ASSET_INVALID")
	}
	assetID := s.IDs.NewID()
	return assetID, s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, err := s.ownBook(ctx, repo, actor)
		if err != nil {
			return err
		}
		if err := domain.ValidateAsset(input.Asset, book.Capitalization); err != nil {
			return err
		}
		if localDay(input.Asset.AcquiredOn).Before(book.StartedOn) {
			return domain.ErrAssetBeforeStart
		}
		record := AssetRecord{ID: assetID, OrgID: book.OrgID, Name: input.Name, Asset: input.Asset, CreatedAt: s.Clock.Now()}
		if err := repo.InsertAsset(ctx, record); err != nil {
			return err
		}
		journal := domain.NewBuilder().Move(input.Asset.Account, creditAccount, input.Asset.Cost, "")
		entry := ownEntry{at: input.Asset.AcquiredOn, sourceType: sourceAssetPurchase, description: "Beli aset " + input.Name, journal: journal}
		if _, err := s.postOwn(ctx, repo, book, actor, entry); err != nil {
			return err
		}
		return s.postDueDepreciation(ctx, repo, book, s.lastMonth(book))
	})
}

func localDay(at time.Time) time.Time {
	return time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, time.UTC)
}

func (s *Service) lastMonth(book Book) time.Time {
	return firstOfMonth(localDate(s.Clock.Now(), book.Zone)).AddDate(0, -1, 0)
}

type AssetView struct {
	AssetRecord
	Accumulated int64
	BookValue   int64
	Monthly     int64
}

func (s *Service) Assets(ctx context.Context, actor Actor) ([]AssetView, error) {
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return []AssetView{}, err
	}
	records, err := repo.Assets(ctx, book.OrgID)
	views := make([]AssetView, 0, len(records))
	for _, record := range records {
		views = append(views, assetViewOf(record, s.lastMonth(book)))
	}
	return views, err
}

func assetViewOf(record AssetRecord, lastPosted time.Time) AssetView {
	accumulated := domain.AccumulatedAt(record.Asset, record.DisposedOn, lastPosted)
	view := AssetView{AssetRecord: record, Accumulated: accumulated, BookValue: record.Asset.Cost - accumulated}
	if record.DisposedOn == nil {
		view.Monthly = record.Asset.Charge(lastPosted.AddDate(0, 1, 0))
	}
	return view
}

func (s *Service) Schedule(asset domain.Asset) []int64 {
	charges := make([]int64, 0, asset.UsefulMonths)
	month := firstOfMonth(asset.AcquiredOn)
	for range asset.UsefulMonths {
		charges = append(charges, asset.Charge(month))
		month = month.AddDate(0, 1, 0)
	}
	return charges
}

type DisposalInput struct {
	AssetID    uuid.UUID
	Proceeds   int64
	PaidTo     string
	DisposedOn time.Time
}

func (s *Service) DisposeAsset(ctx context.Context, actor Actor, input DisposalInput) error {
	debitAccount, isKnown := paidFromAccounts[input.PaidTo]
	if !isKnown || input.Proceeds < 0 || !domain.IsCashAccount(debitAccount) {
		return kernel.Invalid("proceeds", "DISPOSAL_INVALID")
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, err := s.ownBook(ctx, repo, actor)
		if err != nil {
			return err
		}
		record, err := repo.LockAsset(ctx, book.OrgID, input.AssetID)
		if err != nil || record.DisposedOn != nil {
			return firstError(err, kernel.Rule("ASSET_ALREADY_DISPOSED"))
		}
		if err := s.checkDisposalDate(ctx, repo, book, record, input.DisposedOn); err != nil {
			return err
		}
		disposedMonth := firstOfMonth(input.DisposedOn)
		accumulated := record.Asset.AccumulatedThrough(disposedMonth.AddDate(0, -1, 0))
		journal := domain.DisposalJournal(record.Asset, domain.Disposal{Proceeds: input.Proceeds, Accumulated: accumulated}, debitAccount)
		if err := repo.DisposeAsset(ctx, record.ID, input.DisposedOn, input.Proceeds); err != nil {
			return err
		}
		_, err = s.postOwn(ctx, repo, book, actor, ownEntry{at: input.DisposedOn, sourceType: sourceAssetDisposal, description: "Lepas aset " + record.Name, journal: journal})
		return err
	})
}

func (s *Service) checkDisposalDate(ctx context.Context, repo Repository, book Book, record AssetRecord, disposedOn time.Time) error {
	day := localDay(disposedOn)
	if day.After(localDate(s.Clock.Now(), book.Zone)) || day.Before(localDay(record.Asset.AcquiredOn)) {
		return domain.ErrDisposalDate
	}
	posted, err := repo.PostedDepreciation(ctx, book.OrgID)
	if err != nil {
		return err
	}
	for _, row := range posted {
		if row.AssetID == record.ID && !firstOfMonth(day).After(row.Month) {
			return domain.ErrDisposalDate
		}
	}
	return nil
}
