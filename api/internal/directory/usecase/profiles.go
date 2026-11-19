package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type ProfileReader interface {
	PublicStore(ctx context.Context, slug string) (StoreProfile, error)
	PublicConsignor(ctx context.Context, slug string) (ConsignorProfile, error)
	PublicProducts(ctx context.Context, consignorID uuid.UUID) ([]PublicProduct, error)
}

type Showcase struct {
	WhatsApp     string
	LogoFileID   *uuid.UUID
	PhotoFileIDs []uuid.UUID
	Location     *Point
	JoinedAt     time.Time
	PartnerCount int
}

type StoreProfile struct {
	Showcase
	ID               uuid.UUID
	Name             string
	Slug             string
	Description      string
	Address          string
	District         string
	CityName         string
	StoreKind        string
	CommissionMinBPS *int
	CommissionMaxBPS *int
	AcceptedModels   []string
	Requirements     string
	Categories       []string
}

type ConsignorProfile struct {
	Showcase
	ID                    uuid.UUID
	Name                  string
	Slug                  string
	Description           string
	District              string
	CityName              string
	HasNIB                bool
	HasDistributionPermit bool
	HasHalalCertificate   bool
	CanSendSamples        bool
	DeliveryRadiusKm      int
	Categories            []string
	Products              []PublicProduct
}

type PublicProduct struct {
	Name         string
	SKU          string
	Unit         string
	Description  string
	RetailPrice  *int64
	PhotoFileID  *uuid.UUID
	CategoryName string
}

type Profiles struct {
	Reader ProfileReader
}

func (p *Profiles) Store(ctx context.Context, slug string) (StoreProfile, error) {
	return p.Reader.PublicStore(ctx, slug)
}

func (p *Profiles) Consignor(ctx context.Context, slug string) (ConsignorProfile, error) {
	profile, err := p.Reader.PublicConsignor(ctx, slug)
	if err != nil {
		return ConsignorProfile{}, err
	}
	profile.Products, err = p.Reader.PublicProducts(ctx, profile.ID)
	return profile, err
}
