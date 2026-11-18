package usecase

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/directory/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	OriginBusiness = "usaha"
	OriginDevice   = "perangkat"
	OriginCity     = "kota"
	hoursPerDay    = 24
	consignorType  = "CONSIGNOR"
)

type Clock interface {
	Now() time.Time
}

type Repository interface {
	Viewer(ctx context.Context, userID uuid.UUID) (Viewer, error)
	CityCenter(ctx context.Context, code string) (Point, error)
	SearchStores(ctx context.Context, search Search) ([]StoreRow, error)
	SearchConsignors(ctx context.Context, search Search) ([]ConsignorRow, error)
}

type Point struct {
	Latitude  float64
	Longitude float64
}

type Viewer struct {
	OrgID             uuid.UUID
	Type              string
	Location          *Point
	ReachKm           int
	TargetKinds       []string
	ProductCategories []string
}

type Search struct {
	Text         string
	Category     string
	StoreKind    string
	Model        string
	IsHalalOnly  bool
	IsPermitOnly bool
	Origin       *Point
	RadiusKm     int
	ViewerOrg    uuid.UUID
	Offset       int
	Limit        int
}

type StoreRow struct {
	ID                uuid.UUID
	Name              string
	Slug              string
	WhatsApp          string
	Description       string
	CityName          string
	LogoFileID        *uuid.UUID
	PhotoFileIDs      []uuid.UUID
	Location          *Point
	StoreKind         string
	CommissionMinBPS  *int
	CommissionMaxBPS  *int
	AcceptedModels    []string
	Categories        []string
	DistanceMeters    *float64
	LastActiveAt      time.Time
	IsOwn             bool
	IsPartner         bool
	PaymentTimeliness *float64
}

type Query struct {
	Text         string
	Category     string
	StoreKind    string
	Model        string
	IsHalalOnly  bool
	IsPermitOnly bool
	Origin       string
	Device       *Point
	CityCode     string
	RadiusKm     int
	Cursor       string
	ViewerID     *uuid.UUID
	PageLimit    int
}

type StoreCard struct {
	StoreRow
	Match *domain.Match
}

type Result struct {
	Stores        []StoreCard
	RadiusKm      int
	IsRadiusWider bool
	NeedsOrigin   bool
	NextCursor    string
}

type Service struct {
	Repository Repository
	Clock      Clock
}

func (s *Service) SearchStores(ctx context.Context, query Query) (Result, error) {
	viewer, search, err := s.searchOf(ctx, query)
	if err != nil {
		return Result{}, err
	}
	rows, widened, isWider, err := widen(ctx, search, s.Repository.SearchStores)
	if err != nil {
		return Result{}, err
	}
	return s.resultOf(rows, viewer, searchOutcome{search: widened, isWider: isWider}), nil
}

func (s *Service) searchOf(ctx context.Context, query Query) (Viewer, Search, error) {
	if !domain.IsKnownRadius(query.RadiusKm) {
		return Viewer{}, Search{}, kernel.Invalid("radius", "OPTION_UNKNOWN")
	}
	viewer, err := s.viewerOf(ctx, query.ViewerID)
	if err != nil {
		return Viewer{}, Search{}, err
	}
	origin, err := s.originOf(ctx, query, viewer)
	if err != nil {
		return Viewer{}, Search{}, err
	}
	offset, _ := strconv.Atoi(query.Cursor)
	search := Search{
		Text: query.Text, Category: query.Category, StoreKind: query.StoreKind, Model: query.Model,
		IsHalalOnly: query.IsHalalOnly, IsPermitOnly: query.IsPermitOnly, Origin: origin, RadiusKm: query.RadiusKm,
		ViewerOrg: viewer.OrgID, Offset: max(offset, 0), Limit: domain.PageSize + 1,
	}
	if origin == nil {
		search.RadiusKm = 0
	}
	return viewer, search, nil
}

func (s *Service) viewerOf(ctx context.Context, viewerID *uuid.UUID) (Viewer, error) {
	if viewerID == nil {
		return Viewer{}, nil
	}
	viewer, err := s.Repository.Viewer(ctx, *viewerID)
	if err != nil && !errors.Is(err, kernel.ErrNotFound) {
		return Viewer{}, err
	}
	return viewer, nil
}

func (s *Service) originOf(ctx context.Context, query Query, viewer Viewer) (*Point, error) {
	switch query.Origin {
	case OriginDevice:
		return query.Device, nil
	case OriginCity:
		center, err := s.Repository.CityCenter(ctx, query.CityCode)
		if err != nil {
			return nil, kernel.Invalid("city_code", "OPTION_UNKNOWN")
		}
		return &center, nil
	}
	return viewer.Location, nil
}

func widen[T any](ctx context.Context, search Search, find func(context.Context, Search) ([]T, error)) ([]T, Search, bool, error) {
	rows, err := find(ctx, search)
	isWider := false
	for err == nil && search.Offset == 0 && search.RadiusKm > 0 && len(rows) < domain.MinResultsBeforeWider {
		search.RadiusKm, _ = domain.WiderRadius(search.RadiusKm)
		isWider = true
		rows, err = find(ctx, search)
	}
	return rows, search, isWider, err
}

func pageOf[T any](rows []T, offset int) ([]T, string) {
	if len(rows) <= domain.PageSize {
		return rows, ""
	}
	return rows[:domain.PageSize], strconv.Itoa(offset + domain.PageSize)
}

type searchOutcome struct {
	search  Search
	isWider bool
}

func (s *Service) resultOf(rows []StoreRow, viewer Viewer, outcome searchOutcome) Result {
	page, nextCursor := pageOf(rows, outcome.search.Offset)
	result := Result{
		Stores: []StoreCard{}, RadiusKm: outcome.search.RadiusKm, IsRadiusWider: outcome.isWider,
		NeedsOrigin: outcome.search.Origin == nil, NextCursor: nextCursor,
	}
	for _, row := range page {
		card := StoreCard{StoreRow: row}
		if viewer.Type == consignorType {
			match := domain.Score(s.matchInput(row, viewer))
			card.Match = &match
		}
		result.Stores = append(result.Stores, card)
	}
	return result
}

func (s *Service) matchInput(row StoreRow, viewer Viewer) domain.MatchInput {
	input := domain.MatchInput{
		ReachKm: viewer.ReachKm, HasTargetKinds: len(viewer.TargetKinds) > 0,
		IsTargetKind: slices.Contains(viewer.TargetKinds, row.StoreKind), PaymentTimeliness: row.PaymentTimeliness,
		AcceptsCategory: slices.ContainsFunc(viewer.ProductCategories, func(code string) bool {
			return slices.Contains(row.Categories, code)
		}),
		DaysSinceActive: int(s.Clock.Now().Sub(row.LastActiveAt).Hours() / hoursPerDay),
	}
	if row.DistanceMeters != nil {
		km := domain.KmOf(*row.DistanceMeters)
		input.DistanceKm = &km
	}
	return input
}
