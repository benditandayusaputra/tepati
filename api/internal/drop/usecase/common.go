package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/drop/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	scheduledomain "github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
)

const (
	dropLink     = "/app/titipan/"
	cameraSource = "CAMERA"
	evidenceFile = "EVIDENCE"
	statusActive = "ACTIVE"
	statusEnding = "ENDING"
	dayKeyLayout = "2006-01-02"
)

type Service struct {
	Store      Store
	Calendar   StoreCalendar
	Disputes   DisputeOpener
	InPerson   InPersonVerifier
	Deliveries ArrivalRecorder
	Journal    Journal
	Clock      Clock
	IDs        IDGenerator
}

type LineInput struct {
	ProductID uuid.UUID
	Qty       int
	ExpiresOn *time.Time
}

type scope struct {
	own         Organization
	partnership Partnership
}

func (s *Service) openPartnership(ctx context.Context, repo Repository, actor Actor, partnershipID uuid.UUID) (scope, error) {
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return scope{}, err
	}
	partnership, err := repo.LockPartnership(ctx, partnershipID, own.ID)
	if err != nil {
		return scope{}, err
	}
	return scope{own: own, partnership: partnership}, nil
}

func (c scope) side() string {
	if c.own.ID == c.partnership.StoreID {
		return domain.SideStore
	}
	return domain.SideConsignor
}

func (c scope) partner() uuid.UUID {
	if c.own.ID == c.partnership.StoreID {
		return c.partnership.ConsignorID
	}
	return c.partnership.StoreID
}

func ensureAcceptsDrops(partnership Partnership) error {
	switch partnership.Status {
	case statusActive:
		return nil
	case statusEnding:
		return domain.ErrPartnershipEnding
	}
	return domain.ErrPartnershipStopped
}

func (s *Service) itemsFrom(ctx context.Context, repo Repository, partnership Partnership, lines []LineInput) ([]ItemRecord, error) {
	terms, err := repo.AgreementTerms(ctx, partnership.AgreementID)
	if err != nil {
		return nil, err
	}
	dropDate := localDate(s.Clock.Now(), partnership.StoreZone)
	domainLines := make([]domain.Line, 0, len(lines))
	items := make([]ItemRecord, 0, len(lines))
	for _, line := range lines {
		term, found := termOf(terms, line.ProductID)
		if !found || term.IsDiscontinued {
			return nil, domain.ErrNotInAgreement
		}
		expiry := line.ExpiresOn
		if expiry == nil {
			expiry = domain.DefaultExpiry(dropDate, term.ShelfLifeDays)
		}
		domainLines = append(domainLines, domain.Line{ProductKey: line.ProductID.String(), Qty: line.Qty, ExpiresOn: expiry})
		items = append(items, ItemRecord{ID: s.IDs.NewID(), ProductID: line.ProductID, ProductName: term.ProductName, ExpiresOn: expiry, QtyDeclared: line.Qty, Term: term})
	}
	if fields := domain.ValidateLines(domainLines, dropDate); len(fields) > 0 {
		return nil, kernel.ValidationError{Fields: fields}
	}
	return items, nil
}

func termOf(terms []Term, productID uuid.UUID) (Term, bool) {
	for _, term := range terms {
		if term.ProductID == productID {
			return term, true
		}
	}
	return Term{}, false
}

func localDate(at time.Time, zone *time.Location) time.Time {
	local := at.In(zone)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

func ownEvidence(ctx context.Context, repo Repository, actor Actor, ids []uuid.UUID) ([]FileRef, error) {
	files, err := repo.Files(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(files) != len(ids) {
		return nil, kernel.Invalid("photo_file_ids", "FILE_PURPOSE")
	}
	for _, file := range files {
		if file.OwnerUserID != actor.UserID || file.Purpose != evidenceFile {
			return nil, kernel.Invalid("photo_file_ids", "FILE_PURPOSE")
		}
	}
	return files, nil
}

func requireCamera(files []FileRef) error {
	for _, file := range files {
		if file.Source != cameraSource {
			return domain.ErrCameraRequired
		}
	}
	return nil
}

func (s *Service) addEvidence(ctx context.Context, repo Repository, drop DropRecord, evidence Evidence, files []FileRef) error {
	for _, file := range files {
		evidence.DropID, evidence.FileID = drop.ID, file.ID
		if err := repo.AddEvidence(ctx, evidence); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) stockIn(ctx context.Context, repo Repository, drop DropRecord, items []ItemRecord) error {
	for _, item := range items {
		if item.QtyReceived == nil || *item.QtyReceived == 0 {
			continue
		}
		err := repo.StockIn(ctx, Movement{
			PartnershipID: drop.PartnershipID, ProductID: item.ProductID, DropItemID: item.ID, Qty: *item.QtyReceived,
			At: *item.StockedAt, DropID: drop.ID, DropNumber: drop.Number,
		})
		if err != nil {
			return fmt.Errorf("stock in %s: %w", item.ProductName, err)
		}
	}
	return s.journal().DropStocked(ctx, drop.ID)
}

func (s *Service) record(ctx context.Context, repo Repository, drop DropRecord, event Event) error {
	event.DropID, event.DropNumber, event.PartnershipID = drop.ID, drop.Number, drop.PartnershipID
	if event.At.IsZero() {
		event.At = s.Clock.Now()
	}
	if event.Payload == nil {
		event.Payload = map[string]any{}
	}
	return repo.AppendEvent(ctx, event)
}

func (s *Service) storeDays(ctx context.Context, storeID uuid.UUID, zone *time.Location, from time.Time) ([]domain.Day, error) {
	calendar, err := s.Calendar.StoreDays(ctx, storeID, from)
	if err != nil {
		return nil, fmt.Errorf("load store calendar: %w", err)
	}
	days := make([]domain.Day, 0, len(calendar))
	for _, day := range calendar {
		days = append(days, domain.Day{
			Date: day.Date, IsClosed: day.IsClosedAllDay,
			Open: windowsOf(day.Date, day.Hours.Open), Receiving: windowsOf(day.Date, day.Hours.EffectiveReceiving()),
		})
	}
	return days, nil
}

func windowsOf(date time.Time, ranges []scheduledomain.TimeRange) []domain.Window {
	windows := make([]domain.Window, 0, len(ranges))
	for _, opening := range ranges {
		windows = append(windows, domain.Window{Start: scheduledomain.At(date, opening.Start), End: scheduledomain.At(date, opening.End)})
	}
	return windows
}

func closedLookup(days []domain.Day, zone *time.Location) func(time.Time) bool {
	closed := map[string]bool{}
	for _, day := range days {
		closed[day.Date.In(zone).Format(dayKeyLayout)] = day.IsClosed
	}
	return func(day time.Time) bool { return closed[day.In(zone).Format(dayKeyLayout)] }
}

func (s *Service) dueSkippingClosed(ctx context.Context, drop DropRecord, start time.Time, span time.Duration) (time.Time, error) {
	days, err := s.storeDays(ctx, drop.StoreID, drop.StoreZone, start)
	if err != nil {
		return time.Time{}, err
	}
	return domain.DeadlineSkippingClosed(start, span, drop.StoreZone, closedLookup(days, drop.StoreZone)), nil
}

func (s *Service) notice(drop DropRecord, kind, title string) Notice {
	return Notice{Type: kind, Title: title, Link: dropLink + drop.ID.String(), At: s.Clock.Now()}
}

func (s *Service) recordArrival(ctx context.Context, drop DropRecord, at time.Time) error {
	if s.Deliveries == nil {
		return nil
	}
	return s.Deliveries.RecordArrival(ctx, Arrived{PartnershipID: drop.PartnershipID, DropID: drop.ID, At: at})
}
