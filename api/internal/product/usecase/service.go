package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/product/domain"
)

const publicProductPath = "/p/"

type Service struct {
	Store      Store
	Clock      Clock
	IDs        IDGenerator
	QR         QREncoder
	AppBaseURL string
}

type ProductInput struct {
	Draft       domain.Draft
	PhotoFileID *uuid.UUID
}

func (s *Service) Create(ctx context.Context, actor Actor, input ProductInput) (Record, error) {
	var record Record
	err := s.Store.InTx(ctx, func(repo Repository) error {
		consignor, err := ownedConsignor(ctx, repo, actor)
		if err != nil {
			return err
		}
		record, err = s.prepare(ctx, repo, actor, input)
		if err != nil {
			return err
		}
		record.ID, record.ConsignorID, record.ConsignorSlug = s.IDs.NewID(), consignor.ID, consignor.Slug
		if record.Draft.SKU == "" {
			if record.Draft.SKU, err = nextSKU(ctx, repo, consignor.ID, record.Draft.Name); err != nil {
				return err
			}
		}
		return repo.InsertProduct(ctx, record)
	})
	return record, err
}

func (s *Service) Update(ctx context.Context, actor Actor, productID uuid.UUID, input ProductInput) (Record, error) {
	var record Record
	err := s.Store.InTx(ctx, func(repo Repository) error {
		consignor, err := ownedConsignor(ctx, repo, actor)
		if err != nil {
			return err
		}
		current, err := repo.Product(ctx, consignor.ID, productID)
		if err != nil {
			return err
		}
		record, err = s.prepare(ctx, repo, actor, input)
		if err != nil {
			return err
		}
		record.ID, record.ConsignorID, record.ConsignorSlug = current.ID, current.ConsignorID, current.ConsignorSlug
		record.IsSeeking, record.IsArchived = current.IsSeeking, current.IsArchived
		if record.Draft.SKU == "" {
			record.Draft.SKU = current.Draft.SKU
		}
		return repo.UpdateProduct(ctx, record)
	})
	return record, err
}

func (s *Service) prepare(ctx context.Context, repo Repository, actor Actor, input ProductInput) (Record, error) {
	draft, fields := domain.NormalizeDraft(input.Draft)
	if len(fields) > 0 {
		return Record{}, kernel.ValidationError{Fields: fields}
	}
	category, err := repo.Category(ctx, draft.CategoryCode)
	if err != nil {
		return Record{}, kernel.Invalid("category_code", "OPTION_UNKNOWN")
	}
	if input.PhotoFileID != nil {
		isOwn, err := repo.IsOwnPhoto(ctx, *input.PhotoFileID, actor.UserID)
		if err != nil {
			return Record{}, err
		}
		if !isOwn {
			return Record{}, kernel.Invalid("photo_file_id", "FILE_PURPOSE")
		}
	}
	return Record{
		Draft: draft, PhotoFileID: input.PhotoFileID, CategoryName: category.Name,
		IsPerishable: domain.IsPerishable(category.IsFood, draft.ShelfLifeDays), UpdatedAt: s.Clock.Now(),
	}, nil
}

func nextSKU(ctx context.Context, repo Repository, consignorID uuid.UUID, name string) (string, error) {
	prefix := domain.SKUPrefix(name)
	used, err := repo.CountSKUs(ctx, consignorID, prefix)
	if err != nil {
		return "", err
	}
	return domain.FormatSKU(prefix, used+1), nil
}

func ownedConsignor(ctx context.Context, repo Repository, actor Actor) (Organization, error) {
	organization, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return Organization{}, err
	}
	if organization.Type != domain.ConsignorType {
		return Organization{}, domain.ErrNotConsignor
	}
	return organization, nil
}

func (s *Service) Archive(ctx context.Context, actor Actor, productID uuid.UUID) error {
	return s.change(ctx, actor, changeRequest{productID: productID, apply: Repository.SetArchived, isOn: true})
}

func (s *Service) Restore(ctx context.Context, actor Actor, productID uuid.UUID) error {
	return s.change(ctx, actor, changeRequest{productID: productID, apply: Repository.SetArchived})
}

func (s *Service) StartSeeking(ctx context.Context, actor Actor, productID uuid.UUID) error {
	return s.change(ctx, actor, changeRequest{productID: productID, apply: Repository.SetSeeking, isOn: true})
}

func (s *Service) StopSeeking(ctx context.Context, actor Actor, productID uuid.UUID) error {
	return s.change(ctx, actor, changeRequest{productID: productID, apply: Repository.SetSeeking})
}

type changeRequest struct {
	productID uuid.UUID
	apply     func(repo Repository, ctx context.Context, change Change) error
	isOn      bool
}

func (s *Service) change(ctx context.Context, actor Actor, request changeRequest) error {
	return s.Store.InTx(ctx, func(repo Repository) error {
		consignor, err := ownedConsignor(ctx, repo, actor)
		if err != nil {
			return err
		}
		change := Change{ConsignorID: consignor.ID, ProductID: request.productID, IsOn: request.isOn, At: s.Clock.Now()}
		return request.apply(repo, ctx, change)
	})
}

func (s *Service) List(ctx context.Context, actor Actor, filter Filter) ([]Record, error) {
	repo := s.Store.Reader()
	consignor, err := ownedConsignor(ctx, repo, actor)
	if err != nil {
		return nil, err
	}
	return repo.Products(ctx, consignor.ID, filter)
}

func (s *Service) Get(ctx context.Context, actor Actor, productID uuid.UUID) (Record, error) {
	repo := s.Store.Reader()
	consignor, err := ownedConsignor(ctx, repo, actor)
	if err != nil {
		return Record{}, err
	}
	return repo.Product(ctx, consignor.ID, productID)
}

func (s *Service) PublicURL(record Record) string {
	return s.AppBaseURL + publicProductPath + record.ConsignorSlug + "/" + record.Draft.SKU
}

func (s *Service) QRCode(ctx context.Context, actor Actor, productID uuid.UUID) ([]byte, Record, error) {
	record, err := s.Get(ctx, actor, productID)
	if err != nil {
		return nil, Record{}, err
	}
	png, err := s.QR.PNG(s.PublicURL(record))
	if err != nil {
		return nil, Record{}, fmt.Errorf("encode product qr: %w", err)
	}
	return png, record, nil
}

type PublicView struct {
	PublicRecord
	Stores []StoreRef
}

func (s *Service) Public(ctx context.Context, slug, sku string) (PublicView, error) {
	repo := s.Store.Reader()
	record, err := repo.PublicProduct(ctx, slug, sku)
	if err != nil {
		return PublicView{}, err
	}
	stores, err := repo.StoresSelling(ctx, record.Product.ID)
	if err != nil {
		return PublicView{}, err
	}
	return PublicView{PublicRecord: record, Stores: stores}, nil
}
