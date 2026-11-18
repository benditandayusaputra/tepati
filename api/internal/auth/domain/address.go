package domain

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxAddressLabelLength = 30
	maxAddressTextLength  = 200
)

var postalCodePattern = regexp.MustCompile(`^([0-9]{5})?$`)

type DeliveryAddress struct {
	Label      string
	Recipient  string
	Phone      string
	Address    string
	CityCode   string
	PostalCode string
}

func NormalizeDeliveryAddress(raw DeliveryAddress) (DeliveryAddress, []FieldError) {
	address := DeliveryAddress{
		Label:      strings.TrimSpace(raw.Label),
		Recipient:  NormalizeName(raw.Recipient),
		Phone:      NormalizeWhatsApp(raw.Phone),
		Address:    strings.TrimSpace(raw.Address),
		CityCode:   strings.TrimSpace(raw.CityCode),
		PostalCode: strings.TrimSpace(raw.PostalCode),
	}
	return address, validateAddress(address)
}

func validateAddress(address DeliveryAddress) []FieldError {
	errors := []FieldError{}
	errors = append(errors, validateText("label", address.Label, maxAddressLabelLength)...)
	errors = appendIf(errors, !isValidName(address.Recipient), "recipient", CodeNameInvalid)
	errors = appendIf(errors, address.Phone == "", "phone", CodeWhatsAppInvalid)
	errors = append(errors, validateText("address", address.Address, maxAddressTextLength)...)
	errors = appendIf(errors, address.CityCode == "", "city_code", CodeRequired)
	return appendIf(errors, !postalCodePattern.MatchString(address.PostalCode), "postal_code", CodePostalCodeInvalid)
}

func validateText(field, text string, maxLength int) []FieldError {
	if text == "" {
		return []FieldError{{field, CodeRequired}}
	}
	if utf8.RuneCountInString(text) > maxLength {
		return []FieldError{{field, CodeTextTooLong}}
	}
	return []FieldError{}
}
