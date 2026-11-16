package domain

import (
	"slices"
	"strings"
)

const (
	maxRequirementsLength = 500
	maxBioLength          = 500
	maxLegalTextLength    = 100
	maxCommissionBPS      = 5000
	minDeliveryRadiusKm   = 1
	maxDeliveryRadiusKm   = 100
	maxFrequentCities     = 10
	MaxPhotos             = 5
)

var StoreKinds = []string{"WARUNG", "MINIMARKET", "OLEH_OLEH", "KANTIN", "KAFE", "TOKO_KUE", "KOPERASI", "KIOS_PASAR", "LAINNYA"}

var PricingModels = []string{"FIXED_DEPOSIT", "COMMISSION"}

type StoreProfile struct {
	StoreKind             string
	AcceptedModels        []string
	CommissionMinBPS      *int
	CommissionMaxBPS      *int
	ConsignorRequirements string
	AcceptedCategoryCodes []string
}

func ValidateStoreProfile(profile StoreProfile, knownCategories []string) []FieldError {
	errors := []FieldError{}
	errors = appendIf(errors, !slices.Contains(StoreKinds, profile.StoreKind), "store_kind", "OPTION_UNKNOWN")
	errors = appendIf(errors, len(profile.AcceptedModels) == 0 || !isSubset(profile.AcceptedModels, PricingModels), "accepted_models", "OPTION_UNKNOWN")
	errors = appendIf(errors, !isValidCommissionRange(profile.CommissionMinBPS, profile.CommissionMaxBPS), "commission", "COMMISSION_RANGE")
	errors = appendIf(errors, !lengthBetween(profile.ConsignorRequirements, 0, maxRequirementsLength), "consignor_requirements", "TEXT_TOO_LONG")
	errors = appendIf(errors, len(profile.AcceptedCategoryCodes) == 0 || !isSubset(profile.AcceptedCategoryCodes, knownCategories), "categories", "OPTION_UNKNOWN")
	return errors
}

func isValidCommissionRange(minimum, maximum *int) bool {
	if minimum == nil || maximum == nil {
		return minimum == nil && maximum == nil
	}
	return *minimum >= 0 && *minimum <= *maximum && *maximum <= maxCommissionBPS
}

type ConsignorProfile struct {
	DeliveryRadiusKm   *int
	DeliveryWeekdays   []int
	TargetStoreKinds   []string
	NIB                string
	DistributionPermit string
	HalalCertificate   string
	CanSendSamples     bool
}

func ValidateConsignorProfile(profile ConsignorProfile) []FieldError {
	errors := []FieldError{}
	radius := profile.DeliveryRadiusKm
	errors = appendIf(errors, radius != nil && (*radius < minDeliveryRadiusKm || *radius > maxDeliveryRadiusKm), "delivery_radius_km", "NUMBER_RANGE")
	errors = appendIf(errors, !areWeekdays(profile.DeliveryWeekdays), "delivery_weekdays", "OPTION_UNKNOWN")
	errors = appendIf(errors, !isSubset(profile.TargetStoreKinds, StoreKinds), "target_store_kinds", "OPTION_UNKNOWN")
	for field, value := range map[string]string{"nib": profile.NIB, "distribution_permit": profile.DistributionPermit, "halal_certificate": profile.HalalCertificate} {
		errors = appendIf(errors, !lengthBetween(value, 0, maxLegalTextLength), field, "TEXT_TOO_LONG")
	}
	return errors
}

type JastiperProfile struct {
	HomeCityCode      string
	FrequentCityCodes []string
	Categories        []string
	Bio               string
}

func ValidateJastiperProfile(profile JastiperProfile, knownCategories []string) []FieldError {
	errors := []FieldError{}
	errors = appendIf(errors, strings.TrimSpace(profile.HomeCityCode) == "", "home_city_code", "REQUIRED")
	errors = appendIf(errors, len(profile.FrequentCityCodes) > maxFrequentCities, "frequent_city_codes", "TOO_MANY")
	errors = appendIf(errors, !isSubset(profile.Categories, knownCategories), "categories", "OPTION_UNKNOWN")
	errors = appendIf(errors, !lengthBetween(profile.Bio, 0, maxBioLength), "bio", "TEXT_TOO_LONG")
	return errors
}

func areWeekdays(days []int) bool {
	for _, day := range days {
		if day < 0 || day > 6 {
			return false
		}
	}
	return true
}

func isSubset(values, allowed []string) bool {
	for _, value := range values {
		if !slices.Contains(allowed, value) {
			return false
		}
	}
	return true
}

func appendIf(errors []FieldError, condition bool, field, code string) []FieldError {
	if condition {
		return append(errors, FieldError{field, code})
	}
	return errors
}
