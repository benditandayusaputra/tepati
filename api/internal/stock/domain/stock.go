package domain

import "time"

const (
	StatusSafe       = "SAFE"
	StatusNearExpiry = "NEAR_EXPIRY"
	StatusExpired    = "EXPIRED"

	nearExpiryDays      = 7
	shortShelfLifeDays  = 7
	shortNearExpiryDays = 1
)

func BatchStatus(expiresOn *time.Time, shelfLifeDays *int, today time.Time) string {
	if expiresOn == nil {
		return StatusSafe
	}
	if today.After(*expiresOn) {
		return StatusExpired
	}
	threshold := nearExpiryDays
	if shelfLifeDays != nil && *shelfLifeDays <= shortShelfLifeDays {
		threshold = shortNearExpiryDays
	}
	if !today.AddDate(0, 0, threshold).Before(*expiresOn) {
		return StatusNearExpiry
	}
	return StatusSafe
}

func AgeDays(stockedAt, today time.Time) int {
	stocked := time.Date(stockedAt.Year(), stockedAt.Month(), stockedAt.Day(), 0, 0, 0, 0, time.UTC)
	return int(today.Sub(stocked).Hours() / 24)
}
