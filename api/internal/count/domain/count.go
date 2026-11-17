package domain

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	StatusRecorded  = "RECORDED"
	StatusConfirmed = "CONFIRMED"
	StatusDisputed  = "DISPUTED"
	StatusResolved  = "RESOLVED"

	SideStore     = "STORE"
	SideConsignor = "CONSIGNOR"

	ReasonUnsold           = "UNSOLD"
	ReasonDisposed         = "DISPOSED"
	ReasonExpiredStoreSide = "EXPIRED_STORE_FAULT"
	ReasonOther            = "OTHER"

	ModelCommission = "COMMISSION"

	ConfirmWindow = 48 * time.Hour
	maxBackdate   = 3 * 24 * time.Hour
	minNoteLength = 20
	maxNoteLength = 1000
)

var (
	ErrExceedsStock     = kernel.Rule("COUNT_EXCEEDS_STOCK")
	ErrStockChanged     = kernel.Rule("STOCK_CHANGED")
	ErrDisposal         = kernel.Rule("DISPOSAL_NOT_ALLOWED")
	ErrPendingDropFirst = kernel.Rule("PENDING_DROP_FIRST")
	ErrAlreadyDecided   = kernel.Rule("ALREADY_DECIDED")
	ErrNotActive        = kernel.Rule("PARTNERSHIP_NOT_ACTIVE")

	returnReasons    = []string{ReasonUnsold, "EXPIRED", "NEAR_EXPIRY", "DAMAGED_PRODUCT", "RECALL", ReasonDisposed, ReasonExpiredStoreSide, ReasonOther}
	noteKinds        = []string{"STORE_CLOSING", "PICKUP", "BEFORE_NEW_DROP", "FINAL_RETURN", "OTHER"}
	rejectionReasons = []string{"RETURNED_QTY_WRONG", "RETURN_REASON_WRONG", "REMAINING_QTY_WRONG", "OTHER"}
)

type Terms struct {
	PricingModel  string
	RetailPrice   int64
	DepositPrice  int64
	CommissionBPS int
}

type Batch struct {
	Key        string
	ExpiresOn  *time.Time
	ReceivedAt time.Time
	Remaining  int
	Terms      Terms
}

type Line struct {
	ProductKey   string
	Expected     int
	Remaining    int
	Returned     int
	ReturnReason string
	ReturnNote   string
}

func ValidateLine(index int, line Line, recorded int) error {
	field := fmt.Sprintf("lines.%d", index)
	if line.Expected != recorded {
		return ErrStockChanged
	}
	if line.Remaining > recorded {
		return ErrExceedsStock.With("n", strconv.Itoa(recorded))
	}
	if line.Remaining < 0 {
		return kernel.Invalid(field+".remaining_qty", "QTY_RANGE")
	}
	if line.Returned < 0 || line.Returned > line.Remaining {
		return kernel.Invalid(field+".returned_qty", "RETURNED_ABOVE_REMAINING")
	}
	if line.Returned == 0 {
		return nil
	}
	if !slices.Contains(returnReasons, line.ReturnReason) {
		return kernel.Invalid(field+".return_reason", "RETURN_REASON_REQUIRED")
	}
	if line.ReturnReason == ReasonOther && len([]rune(line.ReturnNote)) < 3 {
		return kernel.Invalid(field+".return_note", "REQUIRED")
	}
	if line.ReturnReason == ReasonDisposed {
		return ErrDisposal
	}
	return nil
}

func IsKnownNoteKind(kind string) bool {
	return slices.Contains(noteKinds, kind)
}

func ValidateOccurredAt(occurredAt, now time.Time, lastDocumentAt *time.Time) []kernel.FieldError {
	if occurredAt.After(now) || occurredAt.Before(now.Add(-maxBackdate)) || (lastDocumentAt != nil && occurredAt.Before(*lastDocumentAt)) {
		return []kernel.FieldError{{Field: "occurred_at", Code: "OCCURRED_AT_RANGE"}}
	}
	return []kernel.FieldError{}
}

func ValidateRejection(reason, note string) []kernel.FieldError {
	errors := []kernel.FieldError{}
	if !slices.Contains(rejectionReasons, reason) {
		errors = append(errors, kernel.FieldError{Field: "reason", Code: "OPTION_UNKNOWN"})
	}
	if length := len([]rune(note)); length < minNoteLength || length > maxNoteLength {
		errors = append(errors, kernel.FieldError{Field: "note", Code: "NOTE_LENGTH"})
	}
	return errors
}

type Money struct {
	Gross     int64
	Store     int64
	Consignor int64
}

func (m Money) Add(other Money) Money {
	return Money{Gross: m.Gross + other.Gross, Store: m.Store + other.Store, Consignor: m.Consignor + other.Consignor}
}

func MoneyOf(terms Terms, qty int) Money {
	gross := int64(qty) * terms.RetailPrice
	if terms.PricingModel == ModelCommission {
		store := kernel.CommissionOf(gross, terms.CommissionBPS)
		return Money{Gross: gross, Store: store, Consignor: gross - store}
	}
	consignor := int64(qty) * terms.DepositPrice
	return Money{Gross: gross, Store: gross - consignor, Consignor: consignor}
}

type SaleAllocation struct {
	BatchKey   string
	Qty        int
	Money      Money
	StoreFault bool
}

type ReturnAllocation struct {
	BatchKey string
	Qty      int
}

type LineResult struct {
	Sold    int
	Sales   []SaleAllocation
	Returns []ReturnAllocation
	Total   Money
}

func Allocate(line Line, batches []Batch) (LineResult, error) {
	recorded := 0
	for _, batch := range batches {
		recorded += batch.Remaining
	}
	sold := recorded - line.Remaining
	remainingBatches := toKernel(batches)
	saleAllocations, err := kernel.AllocateFEFO(remainingBatches, sold)
	if err != nil {
		return LineResult{}, err
	}
	remainingBatches = subtract(remainingBatches, saleAllocations)
	returnAllocations, err := kernel.AllocateFEFO(remainingBatches, line.Returned)
	if err != nil {
		return LineResult{}, err
	}
	result := LineResult{Sold: sold, Sales: []SaleAllocation{}, Returns: []ReturnAllocation{}}
	termsOf := termsByKey(batches)
	for _, allocation := range saleAllocations {
		result.addSale(SaleAllocation{BatchKey: allocation.Key, Qty: allocation.Qty, Money: MoneyOf(termsOf[allocation.Key], allocation.Qty)})
	}
	for _, allocation := range returnAllocations {
		if line.ReturnReason == ReasonExpiredStoreSide {
			result.addSale(SaleAllocation{BatchKey: allocation.Key, Qty: allocation.Qty, Money: MoneyOf(termsOf[allocation.Key], allocation.Qty), StoreFault: true})
		}
		result.Returns = append(result.Returns, ReturnAllocation{BatchKey: allocation.Key, Qty: allocation.Qty})
	}
	return result, nil
}

func (r *LineResult) addSale(sale SaleAllocation) {
	r.Sales = append(r.Sales, sale)
	r.Total = r.Total.Add(sale.Money)
}

func toKernel(batches []Batch) []kernel.Batch[string] {
	converted := make([]kernel.Batch[string], 0, len(batches))
	for _, batch := range batches {
		converted = append(converted, kernel.Batch[string]{Key: batch.Key, ExpiresOn: batch.ExpiresOn, ReceivedAt: batch.ReceivedAt, Remaining: batch.Remaining})
	}
	return converted
}

func subtract(batches []kernel.Batch[string], taken []kernel.Allocation[string]) []kernel.Batch[string] {
	left := slices.Clone(batches)
	for _, allocation := range taken {
		for index := range left {
			if left[index].Key == allocation.Key {
				left[index].Remaining -= allocation.Qty
			}
		}
	}
	return left
}

func termsByKey(batches []Batch) map[string]Terms {
	terms := make(map[string]Terms, len(batches))
	for _, batch := range batches {
		terms[batch.Key] = batch.Terms
	}
	return terms
}
