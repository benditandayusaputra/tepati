package http

import (
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/org/domain"
	"github.com/benditandayusaputra/tepati/api/internal/org/usecase"
)

type regionView struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Timezone string `json:"timezone,omitempty"`
}

type categoryView struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	IsFood bool   `json:"is_food"`
}

type baseRequest struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	WhatsApp     string `json:"whatsapp"`
	Address      string `json:"address"`
	ProvinceCode string `json:"province_code"`
	CityCode     string `json:"city_code"`
	District     string `json:"district"`
}

func (r baseRequest) base() domain.BaseProfile {
	return domain.BaseProfile(r)
}

type createRequest struct {
	Type         string `json:"type"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	WhatsApp     string `json:"whatsapp"`
	Address      string `json:"address"`
	ProvinceCode string `json:"province_code"`
	CityCode     string `json:"city_code"`
	District     string `json:"district"`
}

func (r createRequest) base() domain.BaseProfile {
	return domain.BaseProfile{
		Name: r.Name, Description: r.Description, WhatsApp: r.WhatsApp, Address: r.Address,
		ProvinceCode: r.ProvinceCode, CityCode: r.CityCode, District: r.District,
	}
}

type locationRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type fileRequest struct {
	FileID uuid.UUID `json:"file_id"`
}

type listingRequest struct {
	IsListed bool `json:"is_listed"`
}

type storeProfileRequest struct {
	StoreKind             string   `json:"store_kind"`
	AcceptedModels        []string `json:"accepted_models"`
	CommissionMinBPS      *int     `json:"commission_min_bps"`
	CommissionMaxBPS      *int     `json:"commission_max_bps"`
	ConsignorRequirements string   `json:"consignor_requirements"`
	AcceptedCategoryCodes []string `json:"accepted_category_codes"`
}

type consignorProfileRequest struct {
	DeliveryRadiusKm   *int     `json:"delivery_radius_km"`
	DeliveryWeekdays   []int    `json:"delivery_weekdays"`
	TargetStoreKinds   []string `json:"target_store_kinds"`
	NIB                string   `json:"nib"`
	DistributionPermit string   `json:"distribution_permit"`
	HalalCertificate   string   `json:"halal_certificate"`
	CanSendSamples     bool     `json:"can_send_samples"`
}

type jastiperProfileRequest struct {
	HomeCityCode      string   `json:"home_city_code"`
	FrequentCityCodes []string `json:"frequent_city_codes"`
	Categories        []string `json:"categories"`
	Bio               string   `json:"bio"`
}

type paymentMethodRequest struct {
	Kind          domain.PaymentMethodKind `json:"method"`
	BankName      string                   `json:"bank_name"`
	AccountNumber string                   `json:"account_number"`
	AccountHolder string                   `json:"account_holder"`
	QRISFileID    *uuid.UUID               `json:"qris_file_id"`
	Note          string                   `json:"note"`
}

type idView struct {
	ID uuid.UUID `json:"id"`
}

type organizationView struct {
	ID           uuid.UUID     `json:"id"`
	Type         string        `json:"type"`
	Slug         string        `json:"slug"`
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	WhatsApp     string        `json:"whatsapp"`
	Address      string        `json:"address"`
	ProvinceCode string        `json:"province_code"`
	ProvinceName string        `json:"province_name"`
	CityCode     string        `json:"city_code"`
	CityName     string        `json:"city_name"`
	District     string        `json:"district"`
	Timezone     string        `json:"timezone"`
	Location     *locationView `json:"location"`
	LogoFileID   *uuid.UUID    `json:"logo_file_id"`
	IsListed     bool          `json:"is_listed"`
}

type locationView struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func organizationViewOf(organization usecase.Organization) organizationView {
	view := organizationView{
		ID: organization.ID, Type: string(organization.Type), Slug: organization.Slug, Name: organization.Base.Name,
		Description: organization.Base.Description, WhatsApp: organization.Base.WhatsApp, Address: organization.Base.Address,
		ProvinceCode: organization.Base.ProvinceCode, ProvinceName: organization.ProvinceName,
		CityCode: organization.Base.CityCode, CityName: organization.CityName, District: organization.Base.District,
		Timezone: organization.Timezone, LogoFileID: organization.LogoFileID, IsListed: organization.IsListed,
	}
	if location := organization.Location; location != nil {
		view.Location = &locationView{Latitude: location.Latitude, Longitude: location.Longitude}
	}
	return view
}

type myOrganizationView struct {
	Organization     organizationView         `json:"organization"`
	StoreProfile     *storeProfileRequest     `json:"store_profile"`
	ConsignorProfile *consignorProfileRequest `json:"consignor_profile"`
	JastiperProfile  *jastiperProfileRequest  `json:"jastiper_profile"`
	Photos           []uuid.UUID              `json:"photos"`
	Completeness     completenessView         `json:"completeness"`
	ListingBlockers  []string                 `json:"listing_blockers"`
}

type completenessView struct {
	Done    int      `json:"done"`
	Total   int      `json:"total"`
	Missing []string `json:"missing"`
}

func myOrganizationViewOf(mine usecase.MyOrganization) myOrganizationView {
	view := myOrganizationView{
		Organization: organizationViewOf(mine.Organization), Photos: mine.Photos,
		Completeness: completenessView(mine.Completeness), ListingBlockers: mine.ListingBlockers,
	}
	if profile := mine.StoreProfile; profile != nil {
		converted := storeProfileRequest(*profile)
		view.StoreProfile = &converted
	}
	if profile := mine.ConsignorProfile; profile != nil {
		converted := consignorProfileRequest(*profile)
		view.ConsignorProfile = &converted
	}
	if profile := mine.JastiperProfile; profile != nil {
		converted := jastiperProfileRequest(*profile)
		view.JastiperProfile = &converted
	}
	return view
}

type paymentMethodView struct {
	ID                    uuid.UUID  `json:"id"`
	Method                string     `json:"method"`
	BankName              string     `json:"bank_name"`
	AccountNumber         string     `json:"account_number"`
	MaskedAccount         string     `json:"masked_account"`
	AccountHolder         string     `json:"account_holder"`
	QRISFileID            *uuid.UUID `json:"qris_file_id"`
	Note                  string     `json:"note"`
	ChangedAt             time.Time  `json:"changed_at"`
	CoolingUntil          *time.Time `json:"cooling_until"`
	IsCooling             bool       `json:"is_cooling"`
	HolderDiffersFromName bool       `json:"holder_differs_from_name"`
}

func paymentMethodViewOf(method usecase.PaymentMethodView) paymentMethodView {
	return paymentMethodView{
		ID: method.ID, Method: string(method.Kind), BankName: method.BankName, AccountNumber: method.AccountNumber,
		MaskedAccount: method.MaskedAccount, AccountHolder: method.AccountHolder, QRISFileID: method.QRISFileID,
		Note: method.Note, ChangedAt: method.ChangedAt, CoolingUntil: method.CoolingUntil, IsCooling: method.IsCooling,
		HolderDiffersFromName: method.HolderDiffersWarns,
	}
}
