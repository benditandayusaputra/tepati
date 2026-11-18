package domain

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	ScheduleOnCount = "ON_COUNT"
	ScheduleDaily   = "DAILY"
	ScheduleWeekly  = "WEEKLY"
	ScheduleMonthly = "MONTHLY"

	RhythmDaily     = "DAILY"
	RhythmEachVisit = "EACH_VISIT"
	RhythmWeekly    = "WEEKLY"

	ModelFixedDeposit = "FIXED_DEPOSIT"
	ModelCommission   = "COMMISSION"

	maxPaymentTermDays   = 30
	maxFailedDeliveryFee = 50000
	DefaultFailedFee     = 10000
	DefaultCutoffMinute  = 17 * 60
	earliestCutoffMinute = 12 * 60
	latestCutoffMinute   = 20 * 60
	twoDayCutoffMinute   = 17 * 60
	maxNoteLength        = 500
	maxItems             = 50
	minutesPerDay        = 24 * 60
	minutesPerHourStep   = 60
	latestDailyCutoff    = 23 * 60
	weekdayCount         = 7
)

type Window struct {
	Start int
	End   int
}

type Terms struct {
	SettlementSchedule  string
	SettlementCutoff    *int
	PaymentTermDays     int
	CountRhythm         string
	StandingWeekdays    []int
	StandingWindow      *Window
	NoticeCutoffDays    int
	NoticeCutoffMinutes int
	FailedDeliveryFee   int64
	Note                string
}

type Item struct {
	ProductKey    string
	ProductName   string
	SKU           string
	Unit          string
	ShelfLifeDays *int
	PricingModel  string
	RetailPrice   int64
	DepositPrice  *int64
	CommissionBPS *int
}

func ValidateTerms(terms Terms) []kernel.FieldError {
	errors := []kernel.FieldError{}
	add := func(field, code string) { errors = append(errors, kernel.FieldError{Field: field, Code: code}) }
	if !slices.Contains([]string{ScheduleOnCount, ScheduleDaily, ScheduleWeekly, ScheduleMonthly}, terms.SettlementSchedule) {
		add("settlement_schedule", "OPTION_UNKNOWN")
	}
	if !isValidSettlementCutoff(terms) {
		add("settlement_cutoff", "OPTION_UNKNOWN")
	}
	if terms.PaymentTermDays < 0 || terms.PaymentTermDays > maxPaymentTermDays {
		add("payment_term_days", "NUMBER_RANGE")
	}
	if !slices.Contains([]string{RhythmDaily, RhythmEachVisit, RhythmWeekly}, terms.CountRhythm) {
		add("count_rhythm", "OPTION_UNKNOWN")
	}
	if !isAllowedCutoff(terms.NoticeCutoffDays, terms.NoticeCutoffMinutes) {
		add("notice_cutoff", "OPTION_UNKNOWN")
	}
	if terms.FailedDeliveryFee < 0 || terms.FailedDeliveryFee > maxFailedDeliveryFee {
		add("failed_delivery_fee", "NUMBER_RANGE")
	}
	if utf8.RuneCountInString(terms.Note) > maxNoteLength {
		add("note", "TEXT_TOO_LONG")
	}
	if !isValidStanding(terms) {
		add("standing_schedule", "HOURS_RANGE_INVALID")
	}
	return errors
}

func isValidSettlementCutoff(terms Terms) bool {
	if terms.SettlementSchedule != ScheduleDaily {
		return terms.SettlementCutoff == nil
	}
	if terms.SettlementCutoff == nil {
		return false
	}
	cutoff := *terms.SettlementCutoff
	return cutoff >= 0 && cutoff <= latestDailyCutoff && cutoff%minutesPerHourStep == 0
}

func isAllowedCutoff(days, minutes int) bool {
	if days == 2 {
		return minutes == twoDayCutoffMinute
	}
	return days == 1 && minutes >= earliestCutoffMinute && minutes <= latestCutoffMinute && minutes%minutesPerHourStep == 0
}

func isValidStanding(terms Terms) bool {
	if terms.StandingWindow == nil {
		return len(terms.StandingWeekdays) == 0
	}
	window := *terms.StandingWindow
	if len(terms.StandingWeekdays) == 0 || window.Start < 0 || window.End > minutesPerDay || window.End <= window.Start {
		return false
	}
	for _, weekday := range terms.StandingWeekdays {
		if weekday < 0 || weekday >= weekdayCount {
			return false
		}
	}
	return true
}

func ValidateItems(items []Item) []kernel.FieldError {
	errors := []kernel.FieldError{}
	if len(items) == 0 || len(items) > maxItems {
		return append(errors, kernel.FieldError{Field: "items", Code: "ITEMS_REQUIRED"})
	}
	seen := map[string]bool{}
	for index, item := range items {
		field := fmt.Sprintf("items.%d", index)
		if seen[item.ProductKey] {
			errors = append(errors, kernel.FieldError{Field: field + ".product_id", Code: "OPTION_UNKNOWN"})
		}
		seen[item.ProductKey] = true
		errors = append(errors, itemErrors(field, item)...)
	}
	return errors
}

func itemErrors(field string, item Item) []kernel.FieldError {
	errors := []kernel.FieldError{}
	if !kernel.IsPrice(item.RetailPrice) {
		errors = append(errors, kernel.FieldError{Field: field + ".retail_price", Code: "PRICE_RANGE"})
	}
	switch item.PricingModel {
	case ModelFixedDeposit:
		if item.DepositPrice == nil || !kernel.IsPrice(*item.DepositPrice) || item.CommissionBPS != nil {
			errors = append(errors, kernel.FieldError{Field: field + ".deposit_price", Code: "PRICE_RANGE"})
		} else if *item.DepositPrice > item.RetailPrice {
			errors = append(errors, kernel.FieldError{Field: field + ".deposit_price", Code: "DEPOSIT_ABOVE_RETAIL"})
		}
	case ModelCommission:
		if item.CommissionBPS == nil || !kernel.IsCommission(*item.CommissionBPS) || item.DepositPrice != nil {
			errors = append(errors, kernel.FieldError{Field: field + ".commission_bps", Code: "COMMISSION_RANGE"})
		}
	default:
		errors = append(errors, kernel.FieldError{Field: field + ".pricing_model", Code: "OPTION_UNKNOWN"})
	}
	return errors
}

type Shares struct {
	Gross     int64
	Store     int64
	Consignor int64
}

func SharesOf(item Item, qty int) Shares {
	gross := int64(qty) * item.RetailPrice
	if item.PricingModel == ModelCommission && item.CommissionBPS != nil {
		store := kernel.CommissionOf(gross, *item.CommissionBPS)
		return Shares{Gross: gross, Store: store, Consignor: gross - store}
	}
	consignor := int64(qty) * valueOr(item.DepositPrice)
	return Shares{Gross: gross, Store: gross - consignor, Consignor: consignor}
}

func valueOr(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}

func MessageHasContact(message string) bool {
	lower := strings.ToLower(message)
	if strings.Contains(lower, "http") || strings.Contains(lower, "www.") || strings.Contains(lower, "wa.me") {
		return true
	}
	digits := 0
	for _, r := range message {
		if r >= '0' && r <= '9' {
			digits++
			continue
		}
		if r != ' ' && r != '-' && r != '+' {
			digits = 0
		}
		if digits >= minPhoneDigits {
			return true
		}
	}
	return digits >= minPhoneDigits
}

const minPhoneDigits = 9
