package domain

import (
	"time"
	"unicode/utf8"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	StatusActive      = "ACTIVE"
	StatusEnding      = "ENDING"
	StoreType         = "STORE"
	MinNoticeDays     = 7
	minReasonLength   = 3
	maxReasonLength   = 500
	BlockerStock      = "STOCK"
	BlockerSettlement = "SETTLEMENT"
	BlockerCredit     = "CREDIT"
	BlockerDispute    = "DISPUTE"
)

var ErrNotActive = kernel.Rule("PARTNERSHIP_NOT_ACTIVE")

type Balances struct {
	StockUnits    int64
	UnpaidAmount  int64
	CreditBalance int64
	OpenDisputes  int64
}

type Blocker struct {
	Kind  string
	Label string
}

func BlockersOf(balances Balances) []Blocker {
	blockers := []Blocker{}
	if balances.StockUnits > 0 {
		blockers = append(blockers, Blocker{BlockerStock, "Hitung Sisa akhir dan kembalikan seluruh sisa barang"})
	}
	if balances.UnpaidAmount > 0 {
		blockers = append(blockers, Blocker{BlockerSettlement, "Lunasi Setoran yang belum dibayar"})
	}
	if balances.CreditBalance != 0 {
		blockers = append(blockers, Blocker{BlockerCredit, "Selesaikan saldo kredit toko"})
	}
	if balances.OpenDisputes > 0 {
		blockers = append(blockers, Blocker{BlockerDispute, "Selesaikan sanggahan yang masih terbuka"})
	}
	return blockers
}

type EndingRequest struct {
	EffectiveOn time.Time
	Reason      string
}

func ValidateEnding(request EndingRequest, today time.Time) []kernel.FieldError {
	errors := []kernel.FieldError{}
	if request.EffectiveOn.Before(today.AddDate(0, 0, MinNoticeDays)) {
		errors = append(errors, kernel.FieldError{Field: "effective_on", Code: "ENDING_TOO_SOON"})
	}
	if length := utf8.RuneCountInString(request.Reason); length < minReasonLength || length > maxReasonLength {
		errors = append(errors, kernel.FieldError{Field: "reason", Code: "REASON_LENGTH"})
	}
	return errors
}

func LocalDate(at time.Time, zone *time.Location) time.Time {
	local := at.In(zone)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}
