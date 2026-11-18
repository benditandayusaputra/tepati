package domain

import (
	"time"
	"unicode/utf8"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	ShoppingLead   = 24 * time.Hour
	maxDescription = 1000
	duplicateLead  = 24 * time.Hour
	hoursPerDay    = 24
)

var ErrSessionAction = kernel.Rule("SESSION_ACTION_NOT_ALLOWED")

type Limits struct {
	Description   string
	OrderDeadline time.Time
	OrderQuota    int
	UnitQuota     int
}

type SessionActions struct {
	CanAdjust bool
	CanClose  bool
	CanCancel bool
}

type SessionFacts struct {
	Status       string
	ShopStart    time.Time
	Now          time.Time
	HasPurchases bool
}

type AdjustFacts struct {
	Status    string
	Current   Limits
	Next      Limits
	ShopStart time.Time
	Now       time.Time
}

func ActionsOf(facts SessionFacts) SessionActions {
	beforeShopping := facts.Now.Before(facts.ShopStart)
	isRunning := facts.Status == SessionOpen || facts.Status == SessionClosed
	isCancellable := isRunning || facts.Status == SessionDraft
	return SessionActions{
		CanAdjust: isRunning && beforeShopping,
		CanClose:  facts.Status == SessionOpen,
		CanCancel: isCancellable && beforeShopping && !facts.HasPurchases,
	}
}

func ValidateAdjust(facts AdjustFacts) []kernel.FieldError {
	fields := []kernel.FieldError{}
	if utf8.RuneCountInString(facts.Next.Description) > maxDescription {
		fields = append(fields, kernel.FieldError{Field: "description", Code: "DESCRIPTION_LENGTH"})
	}
	if !validDeadlineChange(facts) {
		fields = append(fields, kernel.FieldError{Field: "order_deadline", Code: "DEADLINE_INVALID"})
	}
	if !validQuotaChange(facts.Current, facts.Next) {
		fields = append(fields, kernel.FieldError{Field: "order_quota", Code: "QUOTA_LOWERED"})
	}
	return fields
}

func validDeadlineChange(facts AdjustFacts) bool {
	next := facts.Next.OrderDeadline
	if next.Equal(facts.Current.OrderDeadline) {
		return true
	}
	return next.After(facts.Current.OrderDeadline) && !next.Before(facts.Now.Add(minOrderLead)) && !next.After(facts.ShopStart)
}

func validQuotaChange(current, next Limits) bool {
	return next.OrderQuota >= current.OrderQuota && next.UnitQuota >= current.UnitQuota &&
		next.OrderQuota <= maxOrderQuota && next.UnitQuota <= maxUnitQuota
}

func StatusAfterAdjust(facts AdjustFacts) string {
	if facts.Status != SessionClosed || !facts.Now.Before(facts.Next.OrderDeadline) {
		return facts.Status
	}
	widened := facts.Next.OrderDeadline.After(facts.Current.OrderDeadline) ||
		facts.Next.OrderQuota > facts.Current.OrderQuota || facts.Next.UnitQuota > facts.Current.UnitQuota
	if widened {
		return SessionOpen
	}
	return facts.Status
}

func ShiftForDuplicate(input SessionInput, now time.Time) SessionInput {
	earliest := now.Add(duplicateLead)
	if !input.OrderDeadline.Before(earliest) {
		return input
	}
	gap := earliest.Sub(input.OrderDeadline)
	days := int((gap + hoursPerDay*time.Hour - 1) / (hoursPerDay * time.Hour))
	input.OrderDeadline = input.OrderDeadline.AddDate(0, 0, days)
	input.ShopStart = input.ShopStart.AddDate(0, 0, days)
	input.ShopEnd = input.ShopEnd.AddDate(0, 0, days)
	input.ArriveFrom = input.ArriveFrom.AddDate(0, 0, days)
	input.ArriveTo = input.ArriveTo.AddDate(0, 0, days)
	return input
}

func ShoppingWindowOpen(shopStart, shopEnd, now time.Time) bool {
	return !now.Before(shopStart.Add(-ShoppingLead)) && !now.After(shopEnd.Add(UndecidedAfter))
}
