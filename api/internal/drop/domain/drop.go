package domain

import (
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	StatusRecorded  = "RECORDED"
	StatusInTransit = "IN_TRANSIT"
	StatusArrived   = "ARRIVED"
	StatusConfirmed = "CONFIRMED"
	StatusDisputed  = "DISPUTED"
	StatusCancelled = "CANCELLED"
	StatusResolved  = "RESOLVED"

	SideStore     = "STORE"
	SideConsignor = "CONSIGNOR"

	ConditionGood = "GOOD"

	ConfirmManual   = "MANUAL"
	ConfirmAuto     = "AUTO"
	ConfirmInPerson = "IN_PERSON"

	DeliverySelf    = "SELF"
	DeliveryCourier = "COURIER"

	ReasonQtyMismatch      = "QTY_MISMATCH"
	ReasonDamagedOnArrival = "DAMAGED_ON_ARRIVAL"
	ReasonNotDelivered     = "NOT_DELIVERED"

	maxLines         = 50
	maxDispatchFiles = 3
	maxQty           = 10000
	minNoteLength    = 20
	maxNoteLength    = 1000
	maxBackdate      = 3 * 24 * time.Hour
	StoreCancelSpan  = 15 * time.Minute
	ConfirmWindow    = 48 * time.Hour
	TransitTaskAfter = 24 * time.Hour
	TransitCancel    = 72 * time.Hour
)

var (
	ErrPartnershipEnding  = kernel.Rule("PARTNERSHIP_ENDING")
	ErrPartnershipStopped = kernel.Rule("PARTNERSHIP_NOT_ACTIVE")
	ErrNotInAgreement     = kernel.Rule("PRODUCT_NOT_IN_AGREEMENT")
	ErrCameraRequired     = kernel.Rule("CAMERA_REQUIRED")
	ErrStoreClosed        = kernel.Rule("STORE_CLOSED")
	ErrWaybillTooEarly    = kernel.Rule("WAYBILL_TOO_EARLY")
	ErrCancelWindowClosed = kernel.Rule("CANCEL_WINDOW_CLOSED")
	ErrAlreadyDecided     = kernel.Rule("ALREADY_DECIDED")
	ErrPendingDropFirst   = kernel.Rule("PENDING_DROP_FIRST")
)

var (
	conditions       = []string{ConditionGood, "PACKAGING_DAMAGED", "WET", "CRUSHED", "OTHER"}
	rejectionReasons = []string{ReasonQtyMismatch, "WRONG_PRODUCT", "EXPIRY_WRONG", ReasonNotDelivered, ReasonDamagedOnArrival, "OTHER"}
)

type Line struct {
	ProductKey string
	Qty        int
	ExpiresOn  *time.Time
}

func ValidateLines(lines []Line, dropDate time.Time) []kernel.FieldError {
	if len(lines) == 0 || len(lines) > maxLines {
		return []kernel.FieldError{{Field: "lines", Code: "ITEMS_REQUIRED"}}
	}
	errors := []kernel.FieldError{}
	seen := map[string]bool{}
	for index, line := range lines {
		field := fmt.Sprintf("lines.%d", index)
		if seen[line.ProductKey] {
			errors = append(errors, kernel.FieldError{Field: field + ".product_id", Code: "OPTION_UNKNOWN"})
		}
		seen[line.ProductKey] = true
		if line.Qty < 1 || !kernel.IsQty(line.Qty) {
			errors = append(errors, kernel.FieldError{Field: field + ".qty", Code: "QTY_RANGE"})
		}
		if line.ExpiresOn != nil && line.ExpiresOn.Before(dropDate) {
			errors = append(errors, kernel.FieldError{Field: field + ".expiry_date", Code: "EXPIRY_BEFORE_DROP"})
		}
	}
	return errors
}

func DefaultExpiry(dropDate time.Time, shelfLifeDays *int) *time.Time {
	if shelfLifeDays == nil {
		return nil
	}
	expiry := dropDate.AddDate(0, 0, *shelfLifeDays)
	return &expiry
}

func ValidateOccurredAt(occurredAt, now time.Time, lastCountAt *time.Time) []kernel.FieldError {
	if occurredAt.After(now) || occurredAt.Before(now.Add(-maxBackdate)) {
		return []kernel.FieldError{{Field: "occurred_at", Code: "OCCURRED_AT_RANGE"}}
	}
	if lastCountAt != nil && occurredAt.Before(*lastCountAt) {
		return []kernel.FieldError{{Field: "occurred_at", Code: "OCCURRED_AT_RANGE"}}
	}
	return []kernel.FieldError{}
}

func ValidateDispatchPhotos(count int) []kernel.FieldError {
	if count < 1 || count > maxDispatchFiles {
		return []kernel.FieldError{{Field: "photo_file_ids", Code: "PHOTO_REQUIRED"}}
	}
	return []kernel.FieldError{}
}

type Rejection struct {
	Reason string
	Note   string
}

func ValidateRejection(rejection Rejection) []kernel.FieldError {
	errors := []kernel.FieldError{}
	if !slices.Contains(rejectionReasons, rejection.Reason) {
		errors = append(errors, kernel.FieldError{Field: "reason", Code: "OPTION_UNKNOWN"})
	}
	if length := utf8.RuneCountInString(rejection.Note); length < minNoteLength || length > maxNoteLength {
		errors = append(errors, kernel.FieldError{Field: "note", Code: "NOTE_LENGTH"})
	}
	return errors
}

type Receipt struct {
	ProductKey  string
	Declared    int
	Received    int
	Condition   string
	HasPhoto    bool
	IsInPerson  bool
	ReasonIfAny string
}

func ValidateReceipt(lines []Receipt) []kernel.FieldError {
	errors := []kernel.FieldError{}
	for index, line := range lines {
		field := fmt.Sprintf("lines.%d", index)
		if line.Received < 0 || line.Received > line.Declared {
			errors = append(errors, kernel.FieldError{Field: field + ".qty_received", Code: "QTY_RANGE"})
		}
		if !slices.Contains(conditions, line.Condition) {
			errors = append(errors, kernel.FieldError{Field: field + ".condition", Code: "OPTION_UNKNOWN"})
		}
		if line.Condition != ConditionGood && !line.HasPhoto && !line.IsInPerson {
			errors = append(errors, kernel.FieldError{Field: field + ".condition", Code: "CONDITION_PHOTO_REQUIRED"})
		}
	}
	return errors
}

type Shortfall struct {
	Total      int
	HasDamage  bool
	IsEveryOne bool
}

func ShortfallOf(lines []Receipt) Shortfall {
	shortfall := Shortfall{}
	received := 0
	for _, line := range lines {
		shortfall.Total += line.Declared - line.Received
		received += line.Received
		if line.Received < line.Declared && line.Condition != ConditionGood {
			shortfall.HasDamage = true
		}
	}
	shortfall.IsEveryOne = received == 0
	return shortfall
}

func (s Shortfall) Reason() string {
	switch {
	case s.IsEveryOne:
		return ReasonNotDelivered
	case s.HasDamage:
		return ReasonDamagedOnArrival
	}
	return ReasonQtyMismatch
}

func CanStoreCancel(recordedAt, now time.Time, hasStockMoved bool) bool {
	return !hasStockMoved && now.Sub(recordedAt) <= StoreCancelSpan
}

type QtyLine struct {
	ProductKey string
	Recorded   int
}

func ClassifyQtyProposal(lines []QtyLine, proposal map[string]int64) (bool, error) {
	if len(proposal) == 0 {
		return false, nil
	}
	byKey := make(map[string]int, len(lines))
	for _, line := range lines {
		byKey[line.ProductKey] = line.Recorded
	}
	isBounded, hasChange := true, false
	for key, value := range proposal {
		recorded, found := byKey[key]
		if !found || value < 0 || value > maxQty {
			return false, kernel.Invalid("proposal", "PROPOSAL_INVALID")
		}
		difference := int(value) - recorded
		hasChange = hasChange || difference != 0
		isBounded = isBounded && kernel.IsWithinTolerance(difference, recorded)
	}
	if !hasChange {
		return false, kernel.Invalid("proposal", "PROPOSAL_UNCHANGED")
	}
	return isBounded, nil
}
