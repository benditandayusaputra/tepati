package domain

import (
	"strings"
	"time"
	"unicode"
)

type PaymentMethodKind string

const (
	PaymentCash         PaymentMethodKind = "CASH"
	PaymentBankTransfer PaymentMethodKind = "BANK_TRANSFER"
	PaymentQRIS         PaymentMethodKind = "QRIS"
)

const (
	coolingPeriod        = 24 * time.Hour
	minAccountDigits     = 5
	maxAccountDigits     = 20
	minHolderLength      = 2
	maxHolderLength      = 80
	minBankNameLength    = 2
	maxBankNameLength    = 50
	maxPaymentNoteLength = 200
	visibleAccountDigits = 4
	maskedAccountPrefix  = "•••• "
)

type PaymentMethodInput struct {
	Kind          PaymentMethodKind
	BankName      string
	AccountNumber string
	AccountHolder string
	HasQRISImage  bool
	Note          string
}

func NormalizePaymentMethod(input PaymentMethodInput) (PaymentMethodInput, []FieldError) {
	input.BankName = strings.TrimSpace(input.BankName)
	input.AccountNumber = strings.Map(keepDigit, input.AccountNumber)
	input.AccountHolder = strings.Join(strings.Fields(input.AccountHolder), " ")
	input.Note = strings.TrimSpace(input.Note)
	errors := []FieldError{}
	errors = appendIf(errors, !lengthBetween(input.Note, 0, maxPaymentNoteLength), "note", "TEXT_TOO_LONG")
	switch input.Kind {
	case PaymentCash:
	case PaymentBankTransfer:
		errors = appendIf(errors, !lengthBetween(input.BankName, minBankNameLength, maxBankNameLength), "bank_name", "REQUIRED")
		errors = appendIf(errors, !lengthBetween(input.AccountNumber, minAccountDigits, maxAccountDigits), "account_number", "ACCOUNT_NUMBER_INVALID")
		errors = appendIf(errors, !lengthBetween(input.AccountHolder, minHolderLength, maxHolderLength), "account_holder", "REQUIRED")
	case PaymentQRIS:
		errors = appendIf(errors, !input.HasQRISImage, "qris_file_id", "REQUIRED")
		errors = appendIf(errors, !lengthBetween(input.AccountHolder, minHolderLength, maxHolderLength), "account_holder", "REQUIRED")
	default:
		errors = append(errors, FieldError{"method", "OPTION_UNKNOWN"})
	}
	return input, errors
}

func (k PaymentMethodKind) NeedsCoolingPeriod() bool {
	return k == PaymentBankTransfer || k == PaymentQRIS
}

func CoolingUntil(kind PaymentMethodKind, changedAt time.Time) *time.Time {
	if !kind.NeedsCoolingPeriod() {
		return nil
	}
	until := changedAt.Add(coolingPeriod)
	return &until
}

func IsCooling(until *time.Time, now time.Time) bool {
	return until != nil && now.Before(*until)
}

func MaskAccountNumber(number string) string {
	if len(number) <= visibleAccountDigits {
		return maskedAccountPrefix
	}
	return maskedAccountPrefix + number[len(number)-visibleAccountDigits:]
}

func HolderDiffersFromBusiness(holder, businessName, ownerName string) bool {
	normalizedHolder := normalizeName(holder)
	return normalizedHolder != normalizeName(businessName) && normalizedHolder != normalizeName(ownerName)
}

func normalizeName(name string) string {
	return strings.Join(strings.Fields(strings.ToLower(name)), " ")
}

func keepDigit(r rune) rune {
	if unicode.IsDigit(r) {
		return r
	}
	return -1
}
