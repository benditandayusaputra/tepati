package domain

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	skuPrefixLength     = 3
	skuDigits           = 4
	fallbackSKUPrefix   = "PRD"
	minNameLength       = 2
	maxNameLength       = 80
	maxUnitLength       = 20
	maxLongTextLength   = 500
	maxNetContentLength = 40
	maxShelfLifeDays    = 3650
	perishableShelfLife = 3
	ConsignorType       = "CONSIGNOR"
)

var (
	ErrNotConsignor = kernel.ErrForbidden
	ErrArchived     = kernel.Rule("PRODUCT_ARCHIVED")
	skuPattern      = regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{2,19}$`)
)

type Draft struct {
	SKU              string
	Name             string
	CategoryCode     string
	Unit             string
	Description      string
	Composition      string
	NetContent       string
	SuggestedRetail  *int64
	SuggestedDeposit *int64
	ShelfLifeDays    *int
}

func NormalizeDraft(draft Draft) (Draft, []kernel.FieldError) {
	draft.SKU = strings.ToUpper(strings.TrimSpace(draft.SKU))
	draft.Name = strings.Join(strings.Fields(draft.Name), " ")
	draft.Unit = strings.TrimSpace(draft.Unit)
	draft.Description = strings.TrimSpace(draft.Description)
	draft.Composition = strings.TrimSpace(draft.Composition)
	draft.NetContent = strings.TrimSpace(draft.NetContent)
	errors := []kernel.FieldError{}
	add := func(field, code string) { errors = append(errors, kernel.FieldError{Field: field, Code: code}) }
	if length := utf8.RuneCountInString(draft.Name); length < minNameLength || length > maxNameLength {
		add("name", "NAME_INVALID")
	}
	if draft.SKU != "" && !skuPattern.MatchString(draft.SKU) {
		add("sku", "SKU_FORMAT")
	}
	if draft.CategoryCode == "" {
		add("category_code", "REQUIRED")
	}
	if draft.Unit == "" || utf8.RuneCountInString(draft.Unit) > maxUnitLength {
		add("unit", "REQUIRED")
	}
	errors = append(errors, textErrors(draft)...)
	errors = append(errors, priceErrors(draft)...)
	if draft.ShelfLifeDays != nil && (*draft.ShelfLifeDays < 1 || *draft.ShelfLifeDays > maxShelfLifeDays) {
		add("shelf_life_days", "NUMBER_RANGE")
	}
	return draft, errors
}

func textErrors(draft Draft) []kernel.FieldError {
	errors := []kernel.FieldError{}
	if utf8.RuneCountInString(draft.Description) > maxLongTextLength {
		errors = append(errors, kernel.FieldError{Field: "description", Code: "TEXT_TOO_LONG"})
	}
	if utf8.RuneCountInString(draft.Composition) > maxLongTextLength {
		errors = append(errors, kernel.FieldError{Field: "composition", Code: "TEXT_TOO_LONG"})
	}
	if utf8.RuneCountInString(draft.NetContent) > maxNetContentLength {
		errors = append(errors, kernel.FieldError{Field: "net_content", Code: "TEXT_TOO_LONG"})
	}
	return errors
}

func priceErrors(draft Draft) []kernel.FieldError {
	errors := []kernel.FieldError{}
	if draft.SuggestedRetail != nil && !kernel.IsPrice(*draft.SuggestedRetail) {
		errors = append(errors, kernel.FieldError{Field: "suggested_retail_price", Code: "PRICE_RANGE"})
	}
	if draft.SuggestedDeposit != nil && !kernel.IsPrice(*draft.SuggestedDeposit) {
		errors = append(errors, kernel.FieldError{Field: "suggested_deposit_price", Code: "PRICE_RANGE"})
	}
	if draft.SuggestedRetail != nil && draft.SuggestedDeposit != nil && *draft.SuggestedDeposit > *draft.SuggestedRetail {
		errors = append(errors, kernel.FieldError{Field: "suggested_deposit_price", Code: "DEPOSIT_ABOVE_RETAIL"})
	}
	return errors
}

func SKUPrefix(name string) string {
	letters := make([]rune, 0, skuPrefixLength)
	for _, r := range strings.ToUpper(name) {
		if r >= 'A' && r <= 'Z' {
			letters = append(letters, r)
		}
		if len(letters) == skuPrefixLength {
			return string(letters)
		}
	}
	return fallbackSKUPrefix
}

func FormatSKU(prefix string, sequence int) string {
	return fmt.Sprintf("%s-%0*d", prefix, skuDigits, sequence)
}

func IsPerishable(isFoodCategory bool, shelfLifeDays *int) bool {
	return isFoodCategory && shelfLifeDays != nil && *shelfLifeDays <= perishableShelfLife
}
