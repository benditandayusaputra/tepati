package http

import (
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
	"github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
)

const dateLayout = "2006-01-02"

type rangeJSON struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

type dayJSON struct {
	Weekday   int         `json:"weekday"`
	Open      []rangeJSON `json:"open"`
	Receiving []rangeJSON `json:"receiving"`
}

type hoursRequest struct {
	Days []dayJSON `json:"days"`
}

func (r hoursRequest) days() []domain.DayHours {
	days := make([]domain.DayHours, 0, len(r.Days))
	for _, day := range r.Days {
		days = append(days, domain.DayHours{Weekday: time.Weekday(day.Weekday), Open: rangesOf(day.Open), Receiving: rangesOf(day.Receiving)})
	}
	return days
}

func rangesOf(items []rangeJSON) []domain.TimeRange {
	ranges := make([]domain.TimeRange, 0, len(items))
	for _, item := range items {
		ranges = append(ranges, domain.TimeRange(item))
	}
	return ranges
}

func dayJSONOf(day domain.DayHours) dayJSON {
	return dayJSON{Weekday: int(day.Weekday), Open: rangeJSONOf(day.Open), Receiving: rangeJSONOf(day.Receiving)}
}

func rangeJSONOf(ranges []domain.TimeRange) []rangeJSON {
	items := make([]rangeJSON, 0, len(ranges))
	for _, item := range ranges {
		items = append(items, rangeJSON(item))
	}
	return items
}

func weekJSON(weekly domain.WeeklyHours) []dayJSON {
	days := make([]dayJSON, 0, len(weekly))
	for _, day := range weekly {
		days = append(days, dayJSONOf(day))
	}
	return days
}

type weeklyHoursView struct {
	Current  []dayJSON          `json:"current"`
	Upcoming *upcomingHoursJSON `json:"upcoming"`
}

type upcomingHoursJSON struct {
	EffectiveFrom string    `json:"effective_from"`
	Days          []dayJSON `json:"days"`
}

func weeklyHoursViewOf(view usecase.WeeklyHoursView) weeklyHoursView {
	result := weeklyHoursView{Current: weekJSON(view.Current)}
	if upcoming := view.Upcoming; upcoming != nil {
		result.Upcoming = &upcomingHoursJSON{EffectiveFrom: upcoming.EffectiveFrom.Format(dateLayout), Days: weekJSON(upcoming.Weekly)}
	}
	return result
}

type closureRequest struct {
	Kind        domain.ClosureKind `json:"kind"`
	StartsLocal string             `json:"starts_at"`
	EndsLocal   string             `json:"ends_at"`
	Reason      string             `json:"reason"`
	PickupLocal string             `json:"pickup_until"`
}

type statusJSON struct {
	PartnershipID uuid.UUID `json:"partnership_id"`
	ConsignorName string    `json:"consignor_name"`
	Timeliness    string    `json:"timeliness"`
}

type closureView struct {
	ID           uuid.UUID    `json:"id"`
	Number       string       `json:"number"`
	Kind         string       `json:"kind"`
	StartsAt     time.Time    `json:"starts_at"`
	EndsAt       time.Time    `json:"ends_at"`
	Reason       string       `json:"reason"`
	PickupUntil  *time.Time   `json:"pickup_until"`
	SupersedesID *uuid.UUID   `json:"supersedes_id"`
	CancelledAt  *time.Time   `json:"cancelled_at"`
	AnnouncedAt  time.Time    `json:"announced_at"`
	Statuses     []statusJSON `json:"statuses"`
}

func closureViewOf(result usecase.ClosureResult) closureView {
	record := result.Closure
	statuses := make([]statusJSON, 0, len(result.Statuses))
	for _, status := range result.Statuses {
		statuses = append(statuses, statusJSON{PartnershipID: status.PartnershipID, ConsignorName: status.ConsignorName, Timeliness: string(status.Timeliness)})
	}
	return closureView{
		ID: record.ID, Number: record.Number, Kind: string(record.Kind), StartsAt: record.StartsAt, EndsAt: record.EndsAt,
		Reason: record.Reason, PickupUntil: record.PickupUntil, SupersedesID: record.SupersedesID,
		CancelledAt: record.CancelledAt, AnnouncedAt: record.AnnouncedAt, Statuses: statuses,
	}
}

type calendarDayJSON struct {
	Date           string      `json:"date"`
	Weekday        int         `json:"weekday"`
	Open           []rangeJSON `json:"open"`
	Receiving      []rangeJSON `json:"receiving"`
	Closures       []string    `json:"closures"`
	IsClosedAllDay bool        `json:"is_closed_all_day"`
}

type calendarClosureJSON struct {
	Number      string     `json:"number"`
	Kind        string     `json:"kind"`
	StartsAt    time.Time  `json:"starts_at"`
	EndsAt      time.Time  `json:"ends_at"`
	Reason      string     `json:"reason"`
	PickupUntil *time.Time `json:"pickup_until"`
}

type calendarView struct {
	StoreName string                         `json:"store_name"`
	Timezone  string                         `json:"timezone"`
	Days      []calendarDayJSON              `json:"days"`
	Closures  map[string]calendarClosureJSON `json:"closures"`
}

func calendarViewOf(calendar usecase.Calendar) calendarView {
	days := make([]calendarDayJSON, 0, len(calendar.Days))
	for _, day := range calendar.Days {
		days = append(days, calendarDayJSON{
			Date: day.Date.Format(dateLayout), Weekday: int(day.Date.Weekday()), Open: rangeJSONOf(day.Hours.Open),
			Receiving: rangeJSONOf(day.Hours.EffectiveReceiving()), Closures: day.ClosureRefs, IsClosedAllDay: day.IsClosedAllDay,
		})
	}
	closures := make(map[string]calendarClosureJSON, len(calendar.Closures))
	for number, closure := range calendar.Closures {
		closures[number] = calendarClosureJSON{
			Number: closure.Number, Kind: string(closure.Kind), StartsAt: closure.StartsAt, EndsAt: closure.EndsAt,
			Reason: closure.Reason, PickupUntil: closure.PickupUntil,
		}
	}
	return calendarView{StoreName: calendar.StoreName, Timezone: calendar.Timezone, Days: days, Closures: closures}
}

type publicStatusView struct {
	Name     string    `json:"name"`
	Timezone string    `json:"timezone"`
	Status   string    `json:"status"`
	ReopenOn *string   `json:"reopen_on"`
	Hours    []dayJSON `json:"hours"`
}

func publicStatusViewOf(store usecase.PublicStore) publicStatusView {
	view := publicStatusView{Name: store.Name, Timezone: store.Timezone, Status: string(store.Status.Kind), Hours: weekJSON(store.Week)}
	if reopen := store.Status.ReopenOn; reopen != nil {
		formatted := reopen.Format(dateLayout)
		view.ReopenOn = &formatted
	}
	return view
}
