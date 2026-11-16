package domain

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type Type string

const (
	TypeConsignor Type = "CONSIGNOR"
	TypeStore     Type = "STORE"
	TypeJastiper  Type = "JASTIPER"
)

func (t Type) IsKnown() bool {
	return t == TypeConsignor || t == TypeStore || t == TypeJastiper
}

const (
	minNameLength        = 2
	maxNameLength        = 80
	maxDescriptionLength = 500
	maxAddressLength     = 200
	maxDistrictLength    = 80
	maxSlugBaseLength    = 50
	fallbackSlug         = "usaha"
	publicGridDegrees    = 0.0045
	minLatitude          = -11.5
	maxLatitude          = 6.5
	minLongitude         = 94.5
	maxLongitude         = 141.5
)

var (
	ErrNotFound            = errors.New("organization not found")
	ErrAlreadyOwnsBusiness = errors.New("account already owns a business")
	ErrTypeMismatch        = errors.New("action not allowed for this business type")
	ErrStepUpRequired      = errors.New("step-up required")
	ErrEmailNotVerified    = errors.New("email not verified")
)

type FieldError struct {
	Field string
	Code  string
}

type ValidationError struct {
	Fields []FieldError
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation failed: %v", e.Fields)
}

type ProfileIncompleteError struct {
	Missing []string
}

func (e ProfileIncompleteError) Error() string {
	return "profile incomplete: " + strings.Join(e.Missing, ", ")
}

type BaseProfile struct {
	Name         string
	Description  string
	WhatsApp     string
	Address      string
	ProvinceCode string
	CityCode     string
	District     string
}

func NormalizeBaseProfile(profile BaseProfile) (BaseProfile, []FieldError) {
	normalized := BaseProfile{
		Name:         strings.Join(strings.Fields(profile.Name), " "),
		Description:  strings.TrimSpace(profile.Description),
		WhatsApp:     kernel.NormalizeWhatsApp(profile.WhatsApp),
		Address:      strings.TrimSpace(profile.Address),
		ProvinceCode: strings.TrimSpace(profile.ProvinceCode),
		CityCode:     strings.TrimSpace(profile.CityCode),
		District:     strings.TrimSpace(profile.District),
	}
	return normalized, validateBase(normalized)
}

func validateBase(profile BaseProfile) []FieldError {
	checks := []struct {
		isInvalid bool
		field     string
		code      string
	}{
		{!lengthBetween(profile.Name, minNameLength, maxNameLength), "name", "ORG_NAME_LENGTH"},
		{!lengthBetween(profile.Description, 0, maxDescriptionLength), "description", "TEXT_TOO_LONG"},
		{profile.WhatsApp == "", "whatsapp", "WHATSAPP_INVALID"},
		{!lengthBetween(profile.Address, 1, maxAddressLength), "address", "REQUIRED"},
		{!lengthBetween(profile.District, 1, maxDistrictLength), "district", "REQUIRED"},
		{profile.ProvinceCode == "", "province_code", "REQUIRED"},
		{!strings.HasPrefix(profile.CityCode, profile.ProvinceCode+"."), "city_code", "CITY_OUTSIDE_PROVINCE"},
	}
	errors := []FieldError{}
	for _, check := range checks {
		if check.isInvalid {
			errors = append(errors, FieldError{check.field, check.code})
		}
	}
	return errors
}

func lengthBetween(text string, minimum, maximum int) bool {
	length := utf8.RuneCountInString(text)
	return length >= minimum && length <= maximum
}

func Slugify(name string) string {
	var builder strings.Builder
	lastWasDash := true
	for _, r := range strings.ToLower(name) {
		switch {
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			builder.WriteRune(r)
			lastWasDash = false
		case !lastWasDash:
			builder.WriteRune('-')
			lastWasDash = true
		}
	}
	slug := strings.Trim(builder.String(), "-")
	if len(slug) > maxSlugBaseLength {
		slug = strings.Trim(slug[:maxSlugBaseLength], "-")
	}
	if slug == "" {
		return fallbackSlug
	}
	return slug
}

func AvailableSlug(base string, taken []string) string {
	used := map[string]bool{}
	for _, slug := range taken {
		used[slug] = true
	}
	if !used[base] {
		return base
	}
	for suffix := 2; ; suffix++ {
		candidate := fmt.Sprintf("%s-%d", base, suffix)
		if !used[candidate] {
			return candidate
		}
	}
}

type Coordinates struct {
	Latitude  float64
	Longitude float64
}

func (c Coordinates) IsInIndonesia() bool {
	return c.Latitude >= minLatitude && c.Latitude <= maxLatitude &&
		c.Longitude >= minLongitude && c.Longitude <= maxLongitude
}

func PublicLocation(orgType Type, exact Coordinates) Coordinates {
	if orgType == TypeStore {
		return exact
	}
	return Coordinates{Latitude: snapToGrid(exact.Latitude), Longitude: snapToGrid(exact.Longitude)}
}

func snapToGrid(value float64) float64 {
	return math.Round(value/publicGridDegrees) * publicGridDegrees
}
