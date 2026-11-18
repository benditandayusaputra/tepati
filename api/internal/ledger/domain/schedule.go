package domain

import "time"

const (
	ScheduleStatusPosted   = "POSTED"
	ScheduleStatusUnposted = "UNPOSTED"
	ScheduleStatusPlanned  = "PLANNED"
)

type ScheduleInput struct {
	Asset        Asset
	DisposedOn   *time.Time
	PostedMonths []time.Time
	CurrentMonth time.Time
}

type ScheduleRow struct {
	Month                          time.Time
	Charge, Accumulated, BookValue int64
	Status                         string
}

func ScheduleOf(input ScheduleInput) []ScheduleRow {
	rows := []ScheduleRow{}
	if !input.Asset.isDepreciable() {
		return rows
	}
	posted := make(map[time.Time]bool, len(input.PostedMonths))
	for _, month := range input.PostedMonths {
		posted[monthStart(month)] = true
	}
	var accumulated int64
	first := monthStart(input.Asset.AcquiredOn)
	for index := range input.Asset.UsefulMonths {
		month := first.AddDate(0, index, 0)
		if !isHeldIn(input.DisposedOn, month) {
			break
		}
		charge := input.Asset.Charge(month)
		accumulated += charge
		rows = append(rows, ScheduleRow{
			Month: month, Charge: charge, Accumulated: accumulated, BookValue: input.Asset.Cost - accumulated,
			Status: scheduleStatus(month, posted[month], input.CurrentMonth),
		})
	}
	return rows
}

func scheduleStatus(month time.Time, isPosted bool, current time.Time) string {
	switch {
	case isPosted:
		return ScheduleStatusPosted
	case !month.After(current):
		return ScheduleStatusUnposted
	}
	return ScheduleStatusPlanned
}

func IsChargedIn(asset Asset, disposedOn *time.Time, month time.Time) bool {
	return isHeldIn(disposedOn, month) && asset.Charge(month) > 0
}

func isHeldIn(disposedOn *time.Time, month time.Time) bool {
	return disposedOn == nil || monthStart(*disposedOn).After(month)
}

func AccumulatedAt(asset Asset, disposedOn *time.Time, month time.Time) int64 {
	if disposedOn != nil {
		beforeDisposal := monthStart(*disposedOn).AddDate(0, -1, 0)
		if beforeDisposal.Before(month) {
			month = beforeDisposal
		}
	}
	return asset.AccumulatedThrough(month)
}
