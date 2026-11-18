package usecase

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

const (
	sourceDepreciation   = "DEPRECIATION"
	DeadlineDepreciation = "LEDGER_DEPRECIATION"
	depreciationHour     = 0
	depreciationMinute   = 30
	monthLabelLayout     = "01/2006"
)

var Zones = []string{"Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura"}

type PostedMonth struct {
	AssetID uuid.UUID
	Month   time.Time
}

type DepreciationLine struct {
	AssetID, OrgID, EntryID uuid.UUID
	Month, At               time.Time
	Amount                  int64
}

type postedSet map[uuid.UUID]map[time.Time]bool

type dueCharge struct {
	AssetID uuid.UUID
	Amount  int64
}

func (s *Service) PostDepreciation(ctx context.Context, orgID uuid.UUID, month time.Time) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, found, err := repo.Book(ctx, orgID)
		if err != nil || !found {
			return err
		}
		return s.postDueDepreciation(ctx, repo, book, firstOfMonth(month))
	})
}

func (s *Service) postDueDepreciation(ctx context.Context, repo Repository, book Book, through time.Time) error {
	records, err := repo.Assets(ctx, book.OrgID)
	if err != nil {
		return err
	}
	rows, err := repo.PostedDepreciation(ctx, book.OrgID)
	if err != nil {
		return err
	}
	posted := postedSetOf(rows)
	for month := firstOfMonth(book.StartedOn); !month.After(through); month = month.AddDate(0, 1, 0) {
		due := dueCharges(records, posted, month)
		if len(due) == 0 {
			continue
		}
		if err := s.postMonth(ctx, repo, book, month, due); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) dueIn(ctx context.Context, repo Repository, book Book, month time.Time) ([]dueCharge, error) {
	records, err := repo.Assets(ctx, book.OrgID)
	if err != nil {
		return nil, err
	}
	rows, err := repo.PostedDepreciation(ctx, book.OrgID)
	return dueCharges(records, postedSetOf(rows), firstOfMonth(month)), err
}

func (s *Service) postMonth(ctx context.Context, repo Repository, book Book, month time.Time, due []dueCharge) error {
	var total int64
	for _, charge := range due {
		total += charge.Amount
	}
	entryID, err := s.post(ctx, repo, book, draft{
		orgID: book.OrgID, at: monthEnd(month), kind: domain.KindDepreciation, sourceType: sourceDepreciation,
		sourceID: uuid.NewSHA1(due[0].AssetID, []byte(month.Format(monthKeyLayout))), confirmation: domain.SelfRecorded,
		description: "Penyusutan " + month.Format(monthLabelLayout),
		lines:       domain.NewBuilder().Move(domain.DepreciationExpense, domain.AccumDepreciation, total, "").Lines(),
	})
	if err != nil {
		return err
	}
	for _, charge := range due {
		line := DepreciationLine{AssetID: charge.AssetID, OrgID: book.OrgID, EntryID: entryID, Month: month, At: s.Clock.Now(), Amount: charge.Amount}
		if err := repo.InsertDepreciationLine(ctx, line); err != nil {
			return err
		}
	}
	return nil
}

func dueCharges(records []AssetRecord, posted postedSet, month time.Time) []dueCharge {
	due := []dueCharge{}
	for _, record := range records {
		if domain.IsChargedIn(record.Asset, record.DisposedOn, month) && !posted[record.ID][month] {
			due = append(due, dueCharge{AssetID: record.ID, Amount: record.Asset.Charge(month)})
		}
	}
	sort.Slice(due, func(i, j int) bool { return due[i].AssetID.String() < due[j].AssetID.String() })
	return due
}

func postedSetOf(rows []PostedMonth) postedSet {
	posted := postedSet{}
	for _, row := range rows {
		if posted[row.AssetID] == nil {
			posted[row.AssetID] = map[time.Time]bool{}
		}
		posted[row.AssetID][firstOfMonth(row.Month)] = true
	}
	return posted
}

func monthEnd(month time.Time) time.Time {
	return firstOfMonth(month).AddDate(0, 1, -1)
}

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
			if err := s.PostTaxEstimate(ctx, orgID, month); err != nil {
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
