package http

import (
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/product/domain"
	"github.com/benditandayusaputra/tepati/api/internal/product/usecase"
)

type productRequest struct {
	SKU                   string     `json:"sku"`
	Name                  string     `json:"name"`
	CategoryCode          string     `json:"category_code"`
	Unit                  string     `json:"unit"`
	Description           string     `json:"description"`
	Composition           string     `json:"composition"`
	NetContent            string     `json:"net_content"`
	PhotoFileID           *uuid.UUID `json:"photo_file_id"`
	SuggestedRetailPrice  *int64     `json:"suggested_retail_price"`
	SuggestedDepositPrice *int64     `json:"suggested_deposit_price"`
	ShelfLifeDays         *int       `json:"shelf_life_days"`
}

func (r productRequest) input() usecase.ProductInput {
	return usecase.ProductInput{
		PhotoFileID: r.PhotoFileID,
		Draft: domain.Draft{
			SKU: r.SKU, Name: r.Name, CategoryCode: r.CategoryCode, Unit: r.Unit, Description: r.Description,
			Composition: r.Composition, NetContent: r.NetContent, SuggestedRetail: r.SuggestedRetailPrice,
			SuggestedDeposit: r.SuggestedDepositPrice, ShelfLifeDays: r.ShelfLifeDays,
		},
	}
}

type productView struct {
	ID                    uuid.UUID  `json:"id"`
	SKU                   string     `json:"sku"`
	Name                  string     `json:"name"`
	CategoryCode          string     `json:"category_code"`
	CategoryName          string     `json:"category_name"`
	Unit                  string     `json:"unit"`
	Description           string     `json:"description"`
	Composition           string     `json:"composition"`
	NetContent            string     `json:"net_content"`
	PhotoFileID           *uuid.UUID `json:"photo_file_id"`
	SuggestedRetailPrice  *int64     `json:"suggested_retail_price"`
	SuggestedDepositPrice *int64     `json:"suggested_deposit_price"`
	ShelfLifeDays         *int       `json:"shelf_life_days"`
	IsPerishable          bool       `json:"is_perishable"`
	IsSeekingStores       bool       `json:"is_seeking_stores"`
	IsArchived            bool       `json:"is_archived"`
	PublicURL             string     `json:"public_url"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

func (h *Handler) viewOf(record usecase.Record) productView {
	draft := record.Draft
	return productView{
		ID: record.ID, SKU: draft.SKU, Name: draft.Name, CategoryCode: draft.CategoryCode, CategoryName: record.CategoryName,
		Unit: draft.Unit, Description: draft.Description, Composition: draft.Composition, NetContent: draft.NetContent,
		PhotoFileID: record.PhotoFileID, SuggestedRetailPrice: draft.SuggestedRetail, SuggestedDepositPrice: draft.SuggestedDeposit,
		ShelfLifeDays: draft.ShelfLifeDays, IsPerishable: record.IsPerishable, IsSeekingStores: record.IsSeeking,
		IsArchived: record.IsArchived, PublicURL: h.service.PublicURL(record), UpdatedAt: record.UpdatedAt,
	}
}

type storeView struct {
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Address  string `json:"address"`
	CityName string `json:"city_name"`
}

type publicView struct {
	Product       productView `json:"product"`
	ConsignorName string      `json:"consignor_name"`
	ConsignorSlug string      `json:"consignor_slug"`
	CityName      string      `json:"city_name"`
	NIB           string      `json:"nib"`
	Permit        string      `json:"distribution_permit"`
	Halal         string      `json:"halal_certificate"`
	Stores        []storeView `json:"stores"`
}

func (h *Handler) publicViewOf(view usecase.PublicView) publicView {
	stores := make([]storeView, 0, len(view.Stores))
	for _, store := range view.Stores {
		stores = append(stores, storeView{Name: store.Name, Slug: store.Slug, Address: store.Address, CityName: store.CityName})
	}
	product := h.viewOf(view.Product)
	product.SuggestedDepositPrice = nil
	return publicView{
		Product: product, ConsignorName: view.ConsignorName, ConsignorSlug: view.Product.ConsignorSlug,
		CityName: view.CityName, NIB: view.NIB, Permit: view.Permit, Halal: view.Halal, Stores: stores,
	}
}
