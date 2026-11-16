package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/product/domain"
)

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	NewID() uuid.UUID
}

type QREncoder interface {
	PNG(text string) ([]byte, error)
}

type Store interface {
	InTx(ctx context.Context, fn func(Repository) error) error
	Reader() Repository
}

type Repository interface {
	OwnedOrganization(ctx context.Context, userID uuid.UUID) (Organization, error)
	Category(ctx context.Context, code string) (Category, error)
	CountSKUs(ctx context.Context, consignorID uuid.UUID, prefix string) (int, error)
	IsOwnPhoto(ctx context.Context, fileID, userID uuid.UUID) (bool, error)
	InsertProduct(ctx context.Context, record Record) error
	UpdateProduct(ctx context.Context, record Record) error
	SetArchived(ctx context.Context, change Change) error
	SetSeeking(ctx context.Context, change Change) error
	Product(ctx context.Context, consignorID, id uuid.UUID) (Record, error)
	Products(ctx context.Context, consignorID uuid.UUID, filter Filter) ([]Record, error)
	PublicProduct(ctx context.Context, slug, sku string) (PublicRecord, error)
	StoresSelling(ctx context.Context, productID uuid.UUID) ([]StoreRef, error)
}

type Actor struct {
	UserID uuid.UUID
}

type Organization struct {
	ID   uuid.UUID
	Type string
	Slug string
	Name string
}

type Category struct {
	Code   string
	Name   string
	IsFood bool
}

type Record struct {
	ID            uuid.UUID
	ConsignorID   uuid.UUID
	ConsignorSlug string
	CategoryName  string
	PhotoFileID   *uuid.UUID
	Draft         domain.Draft
	IsPerishable  bool
	IsSeeking     bool
	IsArchived    bool
	UpdatedAt     time.Time
}

type Change struct {
	ConsignorID uuid.UUID
	ProductID   uuid.UUID
	IsOn        bool
	At          time.Time
}

type Filter struct {
	Query           string
	IncludeArchived bool
}

type PublicRecord struct {
	Product       Record
	ConsignorName string
	CityName      string
	NIB           string
	Permit        string
	Halal         string
}

type StoreRef struct {
	ID       uuid.UUID
	Name     string
	Slug     string
	Address  string
	CityName string
}
