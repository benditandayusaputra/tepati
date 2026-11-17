package usecase

import (
	"context"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/drop/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	arrivalByStoreScan   = "STORE_SCAN"
	arrivalByPhoto       = "CONSIGNOR_PHOTO"
	arrivalByCourier     = "COURIER_PHOTO"
	stageArrival         = "ARRIVAL"
	stageCourierHandover = "COURIER_HANDOVER"
	stageReceipt         = "RECEIPT"
	stageDispatch        = "DISPATCH"
)

type WaybillInput struct {
	PartnershipID  uuid.UUID
	Lines          []LineInput
	DeliveryMethod string
	Courier        Courier
	PhotoFileIDs   []uuid.UUID
	IdempotencyKey string
}

type WaybillResult struct {
	DropID              uuid.UUID
	IsOutsideReceiving  bool
	ReceivingStartLabel string
}

func (s *Service) CreateWaybill(ctx context.Context, actor Actor, input WaybillInput) (WaybillResult, error) {
	if fields := domain.ValidateDispatchPhotos(len(input.PhotoFileIDs)); len(fields) > 0 {
		return WaybillResult{}, kernel.ValidationError{Fields: fields}
	}
	if !slices.Contains([]string{domain.DeliverySelf, domain.DeliveryCourier}, input.DeliveryMethod) {
		return WaybillResult{}, kernel.Invalid("delivery_method", "OPTION_UNKNOWN")
	}
	var result WaybillResult
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		scope, err := s.openPartnership(ctx, repo, actor, input.PartnershipID)
		if err != nil {
			return err
		}
		if scope.side() != domain.SideConsignor {
			return kernel.ErrForbidden
		}
		if existing, err := repo.DropByIdempotency(ctx, scope.own.ID, input.IdempotencyKey); err != nil || existing != nil {
			if existing != nil {
				result.DropID = *existing
			}
			return err
		}
		result, err = s.newWaybill(ctx, repo, scope, actor, input)
		return err
	})
	return result, err
}

func (s *Service) newWaybill(ctx context.Context, repo Repository, scope scope, actor Actor, input WaybillInput) (WaybillResult, error) {
	if err := ensureAcceptsDrops(scope.partnership); err != nil {
		return WaybillResult{}, err
	}
	check, err := s.checkWaybillTime(ctx, scope.partnership)
	if err != nil {
		return WaybillResult{}, err
	}
	photos, err := ownEvidence(ctx, repo, actor, input.PhotoFileIDs)
	if err != nil {
		return WaybillResult{}, err
	}
	if err := requireCamera(photos); err != nil {
		return WaybillResult{}, err
	}
	items, err := s.itemsFrom(ctx, repo, scope.partnership, input.Lines)
	if err != nil {
		return WaybillResult{}, err
	}
	now := s.Clock.Now()
	drop := s.newDrop(scope, actor, input.IdempotencyKey)
	drop.Status, drop.DeliveryMethod, drop.Courier, drop.DispatchedAt = domain.StatusInTransit, input.DeliveryMethod, input.Courier, &now
	if drop.Number, err = repo.NextDropNumber(ctx, scope.partnership, now); err != nil {
		return WaybillResult{}, err
	}
	if err := s.persist(ctx, repo, drop, items); err != nil {
		return WaybillResult{}, err
	}
	if err := s.dispatchEffects(ctx, repo, drop, photos); err != nil {
		return WaybillResult{}, err
	}
	if err := repo.Notify(ctx, scope.partner(), s.notice(drop, "WAYBILL_CREATED", scope.own.Name+" mengirim Surat Jalan "+drop.Number)); err != nil {
		return WaybillResult{}, err
	}
	label := kernel.ClockLabel(minutesOfDay(check.EarliestAt.Add(waybillLead), scope.partnership.StoreZone))
	return WaybillResult{DropID: drop.ID, IsOutsideReceiving: check.IsOutsideWin, ReceivingStartLabel: label}, nil
}

const waybillLead = 3 * time.Hour

func minutesOfDay(at time.Time, zone *time.Location) int {
	local := at.In(zone)
	return local.Hour()*60 + local.Minute()
}

func (s *Service) checkWaybillTime(ctx context.Context, partnership Partnership) (domain.WaybillCheck, error) {
	now := s.Clock.Now()
	days, err := s.storeDays(ctx, partnership.StoreID, partnership.StoreZone, now)
	if err != nil || len(days) == 0 {
		return domain.WaybillCheck{}, err
	}
	check := domain.CheckWaybill(now, days[0])
	if check.IsClosed {
		return check, storeClosedError(days, partnership.StoreZone)
	}
	if !check.Allowed {
		label := kernel.ClockLabel(minutesOfDay(check.EarliestAt.Add(waybillLead), partnership.StoreZone))
		return check, domain.ErrWaybillTooEarly.With("jam", label)
	}
	return check, nil
}

func storeClosedError(days []domain.Day, zone *time.Location) error {
	reopen := "belum dijadwalkan"
	for _, day := range days[1:] {
		if !day.IsClosed {
			reopen = dateLabel(day.Date, zone)
			break
		}
	}
	return domain.ErrStoreClosed.With("tanggal", dateLabel(days[0].Date, zone)).With("tanggal buka", reopen)
}

var monthNames = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

func dateLabel(day time.Time, zone *time.Location) string {
	local := day.In(zone)
	return kernel.WeekdayName(local.Weekday()) + ", " + strconv.Itoa(local.Day()) + " " + monthNames[local.Month()-1]
}

func (s *Service) dispatchEffects(ctx context.Context, repo Repository, drop DropRecord, photos []FileRef) error {
	now := s.Clock.Now()
	if err := s.addEvidence(ctx, repo, drop, Evidence{Stage: stageDispatch, At: now, ByUser: drop.RecordedBy}, photos); err != nil {
		return err
	}
	if err := s.journal().DropDeparted(ctx, drop.ID); err != nil {
		return err
	}
	payload := map[string]any{"photos": len(photos), "method": drop.DeliveryMethod, "courier": drop.Courier.Name}
	if err := s.record(ctx, repo, drop, Event{Kind: "DISPATCH_PHOTO", ByUser: &drop.RecordedBy, ByOrg: drop.RecorderOrgID, Payload: payload}); err != nil {
		return err
	}
	due, err := s.dueSkippingClosed(ctx, drop, now, domain.TransitCancel)
	if err != nil {
		return err
	}
	return repo.ScheduleDeadline(ctx, DeadlineTransit, drop.ID, due)
}

type ArrivalInput struct {
	PhotoFileID uuid.UUID
	IsByCourier bool
	Location    *Point
}

func (s *Service) MarkArrived(ctx context.Context, actor Actor, dropID uuid.UUID, input ArrivalInput) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.openDrop(ctx, repo, actor, dropID)
		if err != nil {
			return err
		}
		if open.side() != domain.SideConsignor || open.drop.Status != domain.StatusInTransit {
			return domain.ErrAlreadyDecided
		}
		photos, err := ownEvidence(ctx, repo, actor, []uuid.UUID{input.PhotoFileID})
		if err != nil {
			return err
		}
		if err := s.ensureStoreOpen(ctx, open.partnership); err != nil {
			return err
		}
		arrival := Arrival{DropID: dropID, Method: arrivalByPhoto, DistanceBucket: distanceOf(input.Location, open.partnership.StoreLocation)}
		stage := stageArrival
		if input.IsByCourier {
			arrival.Method, stage = arrivalByCourier, stageCourierHandover
		}
		if err := s.addEvidence(ctx, repo, open.drop, Evidence{Stage: stage, At: s.Clock.Now(), DistanceBucket: arrival.DistanceBucket, ByUser: actor.UserID}, photos); err != nil {
			return err
		}
		return s.arrive(ctx, repo, open, arrival)
	})
}

func distanceOf(location, store *Point) string {
	if location == nil || store == nil {
		return domain.BucketUnknown
	}
	return kernel.DistanceBucket(&kernel.Point{Latitude: location.Latitude, Longitude: location.Longitude}, &kernel.Point{Latitude: store.Latitude, Longitude: store.Longitude})
}

func (s *Service) ensureStoreOpen(ctx context.Context, partnership Partnership) error {
	now := s.Clock.Now()
	days, err := s.storeDays(ctx, partnership.StoreID, partnership.StoreZone, now)
	if err != nil || len(days) == 0 {
		return err
	}
	if !days[0].IsOpenAt(now) {
		return storeClosedError(days, partnership.StoreZone)
	}
	return nil
}

func (s *Service) arrive(ctx context.Context, repo Repository, open opened, arrival Arrival) error {
	now := s.Clock.Now()
	arrival.At = now
	if err := repo.MarkArrived(ctx, arrival); err != nil {
		return err
	}
	if err := repo.CancelDeadlines(ctx, open.drop.ID, now); err != nil {
		return err
	}
	payload := map[string]any{"method": arrival.Method, "distance": arrival.DistanceBucket}
	if err := s.record(ctx, repo, open.drop, Event{Kind: "ARRIVED", ByOrg: open.own.ID, Payload: payload}); err != nil {
		return err
	}
	due, err := s.dueSkippingClosed(ctx, open.drop, now, domain.ConfirmWindow)
	if err != nil {
		return err
	}
	if err := repo.ScheduleDeadline(ctx, DeadlineDeemed, open.drop.ID, due); err != nil {
		return err
	}
	if err := s.recordArrival(ctx, open.drop, now); err != nil {
		return err
	}
	return repo.Notify(ctx, open.partner(), Notice{
		Type: "WAYBILL_ARRIVED", Urgency: "URGENT", Title: "Surat Jalan " + open.drop.Number + " tiba", Link: dropLink + open.drop.ID.String() + "/terima", At: now,
	})
}

func (s *Service) OpenReceipt(ctx context.Context, actor Actor, dropID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.openDrop(ctx, repo, actor, dropID)
		if err != nil {
			return err
		}
		if open.side() != domain.SideStore {
			return kernel.ErrForbidden
		}
		if open.drop.Status != domain.StatusInTransit {
			return nil
		}
		return s.arrive(ctx, repo, open, Arrival{DropID: dropID, Method: arrivalByStoreScan, DistanceBucket: domain.BucketUnknown})
	})
}

func (s *Service) CancelWaybill(ctx context.Context, actor Actor, dropID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.openDrop(ctx, repo, actor, dropID)
		if err != nil {
			return err
		}
		if open.side() != domain.SideConsignor || open.drop.Status != domain.StatusInTransit {
			return domain.ErrCancelWindowClosed
		}
		return s.cancel(ctx, repo, open.drop, cancellation{byUser: &actor.UserID, reason: "Tidak jadi dikirim"})
	})
}
