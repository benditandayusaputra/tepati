package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

const (
	sourceAssetPurchase  = "ASSET_PURCHASE"
	sourceAssetDisposal  = "ASSET_DISPOSAL"
	sourceDepreciation   = "DEPRECIATION"
	DeadlineDepreciation = "LEDGER_DEPRECIATION"
	depreciationHour     = 0
	depreciationMinute   = 30
)

type AssetRepository interface {
	InsertAsset(ctx context.Context, asset AssetRecord) error
	Assets(ctx context.Context, orgID uuid.UUID) ([]AssetRecord, error)
	LockAsset(ctx context.Context, orgID, assetID uuid.UUID) (AssetRecord, error)
	DisposeAsset(ctx context.Context, assetID uuid.UUID, on time.Time, proceeds int64) error
	DepreciationPosted(ctx context.Context, orgID uuid.UUID, month time.Time) (bool, error)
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
	if !isKnown || len([]rune(input.Name)) < 2 {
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
		record := AssetRecord{ID: assetID, OrgID: book.OrgID, Name: input.Name, Asset: input.Asset, CreatedAt: s.Clock.Now()}
		if err := repo.InsertAsset(ctx, record); err != nil {
			return err
		}
		journal := domain.NewBuilder().Move(input.Asset.Account, creditAccount, input.Asset.Cost, "")
		return s.postOwn(ctx, repo, book, actor, ownEntry{at: input.Asset.AcquiredOn, sourceType: sourceAssetPurchase, description: "Beli aset " + input.Name, journal: journal})
	})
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
		return nil, err
	}
	records, err := repo.Assets(ctx, book.OrgID)
	if err != nil {
		return nil, err
	}
	lastPosted := firstOfMonth(localDate(s.Clock.Now(), book.Zone)).AddDate(0, -1, 0)
	views := make([]AssetView, 0, len(records))
	for _, record := range records {
		accumulated := record.Asset.AccumulatedThrough(lastPosted)
		views = append(views, AssetView{AssetRecord: record, Accumulated: accumulated, BookValue: record.Asset.Cost - accumulated, Monthly: record.Asset.Charge(lastPosted.AddDate(0, 1, 0))})
	}
	return views, nil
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
	if !isKnown || input.Proceeds < 0 {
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
		disposedMonth := firstOfMonth(input.DisposedOn)
		accumulated := record.Asset.AccumulatedThrough(disposedMonth.AddDate(0, -1, 0))
		journal := domain.DisposalJournal(record.Asset, domain.Disposal{Proceeds: input.Proceeds, Accumulated: accumulated}, debitAccount)
		if err := repo.DisposeAsset(ctx, record.ID, input.DisposedOn, input.Proceeds); err != nil {
			return err
		}
		return s.postOwn(ctx, repo, book, actor, ownEntry{at: input.DisposedOn, sourceType: sourceAssetDisposal, description: "Lepas aset " + record.Name, journal: journal})
	})
}

func (s *Service) PostDepreciation(ctx context.Context, orgID uuid.UUID, month time.Time) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, found, err := repo.Book(ctx, orgID)
		if err != nil || !found {
			return err
		}
		posted, err := repo.DepreciationPosted(ctx, orgID, monthEnd(month))
		if err != nil || posted {
			return err
		}
		records, err := repo.Assets(ctx, orgID)
		if err != nil {
			return err
		}
		journal := depreciationJournal(records, month)
		_, err = s.post(ctx, repo, book, draft{
			orgID: orgID, at: monthEnd(month), kind: domain.KindDepreciation, sourceType: sourceDepreciation,
			sourceID: depreciationSourceID(orgID, month), confirmation: domain.SelfRecorded, description: "Penyusutan " + month.Format("01/2006"),
			lines: journal.Lines(),
		})
		return err
	})
}

func depreciationJournal(records []AssetRecord, month time.Time) *domain.Builder {
	journal := domain.NewBuilder()
	for _, record := range records {
		if record.DisposedOn != nil && !firstOfMonth(*record.DisposedOn).After(month) {
			continue
		}
		journal.Move(domain.DepreciationExpense, domain.AccumDepreciation, record.Asset.Charge(month), "")
	}
	return journal
}

func monthEnd(month time.Time) time.Time {
	return firstOfMonth(month).AddDate(0, 1, -1)
}

func depreciationSourceID(orgID uuid.UUID, month time.Time) uuid.UUID {
	return uuid.NewSHA1(orgID, []byte(month.Format("2006-01")))
}

var Zones = []string{"Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura"}

func ZoneSubject(zone string) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("tepati:depreciation:"+zone))
}

func (s *Service) RunDepreciation(ctx context.Context, zoneName string) error {
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		return fmt.Errorf("load zone %s: %w", zoneName, err)
	}
	now := s.Clock.Now()
	month := firstOfMonth(localDate(now, zone)).AddDate(0, -1, 0)
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		orgs, err := repo.BooksInZone(ctx, zoneName)
		if err != nil {
			return err
		}
		for _, orgID := range orgs {
			if err := s.PostDepreciation(ctx, orgID, month); err != nil {
				return err
			}
		}
		return repo.ScheduleDeadline(ctx, DeadlineDepreciation, ZoneSubject(zoneName), NextDepreciationRun(now, zone))
	})
}

func (s *Service) EnsureDepreciationRuns(ctx context.Context) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		for _, name := range Zones {
			zone, err := time.LoadLocation(name)
			if err != nil {
				return fmt.Errorf("load zone %s: %w", name, err)
			}
			if err := repo.ScheduleDeadline(ctx, DeadlineDepreciation, ZoneSubject(name), NextDepreciationRun(s.Clock.Now(), zone)); err != nil {
				return err
			}
		}
		return nil
	})
}

func NextDepreciationRun(now time.Time, zone *time.Location) time.Time {
	local := now.In(zone)
	next := time.Date(local.Year(), local.Month(), 1, depreciationHour, depreciationMinute, 0, 0, zone)
	if !next.After(now) {
		next = next.AddDate(0, 1, 0)
	}
	return next
}
