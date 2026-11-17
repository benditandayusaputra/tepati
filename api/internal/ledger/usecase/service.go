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
	closedPeriodNote = "Peristiwa %s dari periode yang sudah ditutup"
	dateLayout       = "2006-01-02"
	monthsBackLimit  = 1
)

var (
	ErrBookNotActive = kernel.Rule("LEDGER_NOT_ACTIVE")
	ErrBookActive    = kernel.Rule("LEDGER_ALREADY_ACTIVE")
	ErrStartTooEarly = kernel.Invalid("started_on", "START_TOO_EARLY")
	ErrUnknownEvent  = kernel.Rule("LEDGER_EVENT_UNKNOWN")
)

type Service struct {
	Store     Store
	Publisher StatementPublisher
	Clock     Clock
	IDs       IDGenerator
}

type Actor struct {
	UserID uuid.UUID
}

type EnableInput struct {
	StartedOn      time.Time
	TaxpayerForm   string
	Method         string
	Capitalization int64
}

func (s *Service) Enable(ctx context.Context, actor Actor, input EnableInput) error {
	input.StartedOn = time.Date(input.StartedOn.Year(), input.StartedOn.Month(), input.StartedOn.Day(), 0, 0, 0, 0, time.UTC)
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		org, err := repo.OwnedOrganization(ctx, actor.UserID)
		if err != nil {
			return err
		}
		if _, found, err := repo.Book(ctx, org.ID); err != nil || found {
			return firstError(err, ErrBookActive)
		}
		if err := s.validateStart(org, input.StartedOn); err != nil {
			return err
		}
		book := Book{
			OrgID: org.ID, Role: org.Role, Name: org.Name, Zone: org.Zone, StartedOn: input.StartedOn,
			TaxpayerForm: input.TaxpayerForm, Method: input.Method, Capitalization: input.Capitalization,
			TargetBPS: domain.DefaultTargetMarginBPS,
		}
		return repo.InsertBook(ctx, book, s.Clock.Now())
	})
}

func firstError(err, fallback error) error {
	if err != nil {
		return err
	}
	return fallback
}

func (s *Service) validateStart(org Organization, startedOn time.Time) error {
	today := localDate(s.Clock.Now(), org.Zone)
	earliest := firstOfMonth(today).AddDate(0, -monthsBackLimit, 0)
	if startedOn.Before(earliest) || startedOn.After(today) {
		return ErrStartTooEarly
	}
	return nil
}

func (s *Service) BookOf(ctx context.Context, actor Actor) (Book, error) {
	repo := s.Store.Reader()
	org, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return Book{}, err
	}
	book, found, err := repo.Book(ctx, org.ID)
	if err != nil {
		return Book{}, err
	}
	today := localDate(s.Clock.Now(), org.Zone)
	if !found {
		return Book{OrgID: org.ID, Role: org.Role, Name: org.Name, Zone: org.Zone, Today: today}, ErrBookNotActive
	}
	book.Today = today
	return book, nil
}

func (s *Service) ownBook(ctx context.Context, repo Repository, actor Actor) (Book, error) {
	org, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return Book{}, err
	}
	book, found, err := repo.Book(ctx, org.ID)
	if err != nil {
		return Book{}, err
	}
	if !found {
		return Book{}, ErrBookNotActive
	}
	return book, nil
}

type draft struct {
	orgID        uuid.UUID
	at           time.Time
	kind         string
	sourceType   string
	sourceID     uuid.UUID
	sourceNumber string
	confirmation string
	description  string
	createdBy    *uuid.UUID
	reverses     *uuid.UUID
	lines        []domain.Line
}

func (s *Service) post(ctx context.Context, repo Repository, book Book, entry draft) (uuid.UUID, error) {
	if len(entry.lines) == 0 {
		return uuid.Nil, nil
	}
	if err := domain.Validate(entry.lines); err != nil {
		return uuid.Nil, err
	}
	date, description, err := s.openDate(ctx, repo, book, entry)
	if err != nil {
		return uuid.Nil, err
	}
	number, err := repo.NextEntryNumber(ctx, book, date)
	if err != nil {
		return uuid.Nil, err
	}
	record := EntryRecord{
		ID: s.IDs.NewID(), OrgID: book.OrgID, Number: number, Date: date, Kind: entry.kind, SourceType: entry.sourceType,
		SourceNumber: entry.sourceNumber, Confirmation: entry.confirmation, Description: description,
		ReversesID: entry.reverses, CreatedBy: entry.createdBy, CreatedAt: s.Clock.Now(), Lines: entry.lines,
	}
	if entry.sourceID != uuid.Nil {
		record.SourceID = &entry.sourceID
	}
	return record.ID, repo.InsertEntry(ctx, record)
}

func (s *Service) openDate(ctx context.Context, repo Repository, book Book, entry draft) (time.Time, string, error) {
	date := localDate(entry.at, book.Zone)
	locked, err := repo.LockedMonths(ctx, book.OrgID)
	if err != nil {
		return time.Time{}, "", err
	}
	open := date
	for _, month := range locked {
		if !open.Before(month) && open.Before(month.AddDate(0, 1, 0)) {
			open = month.AddDate(0, 1, 0)
		}
	}
	if open.Equal(date) {
		return date, entry.description, nil
	}
	if entry.kind == domain.KindManual || entry.kind == domain.KindOpening {
		return time.Time{}, "", domain.ErrPeriodLocked.With("bulan", date.Format("01/2006"))
	}
	return open, fmt.Sprintf(closedPeriodNote, date.Format(dateLayout)) + ". " + entry.description, nil
}

func localDate(at time.Time, zone *time.Location) time.Time {
	local := at.In(zone)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

func firstOfMonth(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func tagOf(partnershipID uuid.UUID) string {
	return partnershipID.String()
}
