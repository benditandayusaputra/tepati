package domain

import (
	_ "embed"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	minNameLength        = 2
	maxNameLength        = 80
	minPasswordLength    = 10
	maxPasswordLength    = 128
	maxEmailLength       = 254
	minWhatsAppDigits    = 10
	maxWhatsAppDigits    = 15
	minPasskeyNameLength = 1
	maxPasskeyNameLength = 40
	indonesiaCallingCode = "62"
)

type FieldError struct {
	Field string
	Code  string
}

const (
	CodeRequired          = "REQUIRED"
	CodeNameInvalid       = "NAME_INVALID"
	CodeEmailInvalid      = "EMAIL_INVALID"
	CodePasswordLength    = "PASSWORD_LENGTH"
	CodePasswordIsEmail   = "PASSWORD_IS_EMAIL"
	CodePasswordCommon    = "PASSWORD_COMMON"
	CodeWhatsAppInvalid   = "WHATSAPP_INVALID"
	CodeAgeNotConfirmed   = "AGE_NOT_CONFIRMED"
	CodeTermsNotAccepted  = "TERMS_NOT_ACCEPTED"
	CodePasskeyNameLength = "PASSKEY_NAME_LENGTH"
)

var namePattern = regexp.MustCompile(`^[\p{L} .'\-]+$`)

//go:embed common_passwords.txt
var commonPasswordList string

var commonPasswords = func() map[string]struct{} {
	set := map[string]struct{}{}
	for _, entry := range strings.Fields(commonPasswordList) {
		set[strings.ToLower(entry)] = struct{}{}
	}
	return set
}()

type Registration struct {
	FullName     string
	Email        string
	Password     string
	WhatsApp     string
	IsAdult      bool
	AcceptsTerms bool
}

func ValidateRegistration(input Registration) []FieldError {
	errors := []FieldError{}
	errors = appendIf(errors, !isValidName(input.FullName), "full_name", CodeNameInvalid)
	errors = appendIf(errors, !IsValidEmail(input.Email), "email", CodeEmailInvalid)
	errors = append(errors, ValidatePassword(input.Password, input.Email)...)
	errors = appendIf(errors, NormalizeWhatsApp(input.WhatsApp) == "", "whatsapp", CodeWhatsAppInvalid)
	errors = appendIf(errors, !input.IsAdult, "is_adult", CodeAgeNotConfirmed)
	errors = appendIf(errors, !input.AcceptsTerms, "accepts_terms", CodeTermsNotAccepted)
	return errors
}

func ValidatePassword(password, email string) []FieldError {
	length := utf8.RuneCountInString(password)
	switch {
	case length < minPasswordLength || length > maxPasswordLength:
		return []FieldError{{"password", CodePasswordLength}}
	case strings.EqualFold(password, NormalizeEmail(email)):
		return []FieldError{{"password", CodePasswordIsEmail}}
	case isCommonPassword(password):
		return []FieldError{{"password", CodePasswordCommon}}
	}
	return []FieldError{}
}

func ValidatePasskeyName(name string) []FieldError {
	length := utf8.RuneCountInString(strings.TrimSpace(name))
	if length < minPasskeyNameLength || length > maxPasskeyNameLength {
		return []FieldError{{"name", CodePasskeyNameLength}}
	}
	return []FieldError{}
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func IsValidEmail(email string) bool {
	normalized := NormalizeEmail(email)
	address, err := mail.ParseAddress(normalized)
	return err == nil && address.Address == normalized && len(normalized) <= maxEmailLength &&
		strings.Contains(normalized[strings.LastIndex(normalized, "@"):], ".")
}

func NormalizeWhatsApp(raw string) string {
	digits := strings.Map(keepDigit, raw)
	switch {
	case strings.HasPrefix(digits, "0"):
		digits = indonesiaCallingCode + digits[1:]
	case strings.HasPrefix(digits, "8"):
		digits = indonesiaCallingCode + digits
	}
	if !strings.HasPrefix(digits, indonesiaCallingCode) || len(digits) < minWhatsAppDigits || len(digits) > maxWhatsAppDigits {
		return ""
	}
	return digits
}

func NormalizeName(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

func isValidName(name string) bool {
	normalized := NormalizeName(name)
	length := utf8.RuneCountInString(normalized)
	return length >= minNameLength && length <= maxNameLength && namePattern.MatchString(normalized)
}

func isCommonPassword(password string) bool {
	_, found := commonPasswords[strings.ToLower(password)]
	return found
}

func keepDigit(r rune) rune {
	if r >= '0' && r <= '9' {
		return r
	}
	return -1
}

func appendIf(errors []FieldError, condition bool, field, code string) []FieldError {
	if condition {
		return append(errors, FieldError{field, code})
	}
	return errors
}
