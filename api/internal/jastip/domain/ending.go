package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	CancelByBuyer    = "BUYER"
	CancelByJastiper = "JASTIPER"
	CancelLate       = "LATE"

	LateGraceDays        = 3
	dayAfterArrival      = 1
	DefaultAfter         = 7 * 24 * time.Hour
	SettleFirstReminder  = 2 * 24 * time.Hour
	SettleSecondReminder = 5 * 24 * time.Hour
	ReviewWindow         = 30 * 24 * time.Hour
	ReviewEditWindow     = 7 * 24 * time.Hour
	MinRatedReviews      = 3
	ratingScale          = 10
	minReason            = 3
	maxReason            = 500
	minReply             = 1
	maxReply             = 500
)

var ErrCannotCancelBought = kernel.Rule("CANNOT_CANCEL_BOUGHT")

type CancelFacts struct {
	IsBuyer   bool
	Status    string
	HasBought bool
	IsShipped bool
	ShopStart time.Time
	LateFrom  time.Time
	Now       time.Time
}

type DefaultFacts struct {
	Status       string
	Obligation   int64
	BillApproved *time.Time
	Now          time.Time
}

func CancelKindOf(facts CancelFacts) string {
	isEarly := facts.Status == OrderAgreed || facts.Status == OrderActive
	if !facts.IsBuyer {
		return kindWhen(isEarly && !facts.HasBought, CancelByJastiper)
	}
	if isLate(facts) {
		return CancelLate
	}
	return kindWhen(isEarly && !facts.HasBought && facts.Now.Before(facts.ShopStart), CancelByBuyer)
}

func isLate(facts CancelFacts) bool {
	isRunning := facts.Status == OrderActive || facts.Status == OrderBilled || facts.Status == OrderFulfilling
	return isRunning && !facts.IsShipped && !facts.Now.Before(facts.LateFrom)
}

func kindWhen(ok bool, kind string) string {
	if ok {
		return kind
	}
	return ""
}

func LateFrom(arriveTo time.Time, zone *time.Location) time.Time {
	year, month, day := arriveTo.Date()
	return time.Date(year, month, day+dayAfterArrival+LateGraceDays, 0, 0, 0, 0, zone)
}

func DefaultOpensAt(billApproved time.Time) time.Time {
	return billApproved.Add(DefaultAfter)
}

func CanDefault(facts DefaultFacts) bool {
	if facts.Status != OrderFulfilling || facts.Obligation <= 0 || facts.BillApproved == nil {
		return false
	}
	return !facts.Now.Before(DefaultOpensAt(*facts.BillApproved))
}

func CanReview(status string, receivedAt *time.Time, now time.Time) bool {
	return status == OrderCompleted && receivedAt != nil && now.Before(receivedAt.Add(ReviewWindow))
}

func CanEditReview(createdAt, now time.Time) bool {
	return now.Before(createdAt.Add(ReviewEditWindow))
}

func RatingTenths(stars, reviews int) (int, bool) {
	if reviews < MinRatedReviews {
		return 0, false
	}
	return int(kernel.RoundHalfUp(int64(stars*ratingScale), int64(reviews))), true
}

func ValidReason(reason string) error {
	length := utf8.RuneCountInString(strings.TrimSpace(reason))
	if length < minReason || length > maxReason {
		return kernel.Invalid("reason", "REASON_LENGTH")
	}
	return nil
}

func ValidReply(reply string) error {
	length := utf8.RuneCountInString(strings.TrimSpace(reply))
	if length < minReply || length > maxReply {
		return kernel.Invalid("reply", "REPLY_LENGTH")
	}
	return nil
}
