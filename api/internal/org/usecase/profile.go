package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/org/domain"
)

func (s *Service) SaveStoreProfile(ctx context.Context, actor Actor, profile domain.StoreProfile) error {
	return s.withOwnedType(ctx, actor, domain.TypeStore, func(repo Repository, organization Organization) error {
		known, err := categoryCodes(ctx, repo)
		if err != nil {
			return err
		}
		if fields := domain.ValidateStoreProfile(profile, known); len(fields) > 0 {
			return domain.ValidationError{Fields: fields}
		}
		return repo.SaveStoreProfile(ctx, organization.ID, profile, s.Clock.Now())
	})
}

func (s *Service) SaveConsignorProfile(ctx context.Context, actor Actor, profile domain.ConsignorProfile) error {
	if fields := domain.ValidateConsignorProfile(profile); len(fields) > 0 {
		return domain.ValidationError{Fields: fields}
	}
	return s.withOwnedType(ctx, actor, domain.TypeConsignor, func(repo Repository, organization Organization) error {
		return repo.SaveConsignorProfile(ctx, organization.ID, profile, s.Clock.Now())
	})
}

func (s *Service) SaveJastiperProfile(ctx context.Context, actor Actor, profile domain.JastiperProfile) error {
	return s.withOwnedType(ctx, actor, domain.TypeJastiper, func(repo Repository, organization Organization) error {
		known, err := categoryCodes(ctx, repo)
		if err != nil {
			return err
		}
		if fields := domain.ValidateJastiperProfile(profile, known); len(fields) > 0 {
			return domain.ValidationError{Fields: fields}
		}
		return repo.SaveJastiperProfile(ctx, organization.ID, profile, s.Clock.Now())
	})
}

func (s *Service) withOwnedType(ctx context.Context, actor Actor, orgType domain.Type, fn func(Repository, Organization) error) error {
	return s.Store.InTx(ctx, func(repo Repository) error {
		organization, err := repo.OwnedOrganization(ctx, actor.UserID)
		if err != nil {
			return err
		}
		if organization.Type != orgType {
			return domain.ErrTypeMismatch
		}
		return fn(repo, organization)
	})
}

func categoryCodes(ctx context.Context, repo Repository) ([]string, error) {
	categories, err := repo.Categories(ctx)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	codes := make([]string, 0, len(categories))
	for _, category := range categories {
		codes = append(codes, category.Code)
	}
	return codes, nil
}

func (s *Service) AddPhoto(ctx context.Context, actor Actor, fileID uuid.UUID) error {
	return s.withOwnedType(ctx, actor, domain.TypeStore, func(repo Repository, organization Organization) error {
		if err := ensureOwnFile(ctx, repo, actor.UserID, fileID, purposePhoto); err != nil {
			return err
		}
		photos, err := repo.Photos(ctx, organization.ID)
		if err != nil {
			return err
		}
		if len(photos) >= domain.MaxPhotos {
			return domain.ValidationError{Fields: []domain.FieldError{{Field: "photos", Code: "TOO_MANY"}}}
		}
		return repo.AddPhoto(ctx, organization.ID, fileID, nextPhotoPosition(len(photos)), s.Clock.Now())
	})
}

func nextPhotoPosition(existing int) int {
	return existing + 1
}

func (s *Service) RemovePhoto(ctx context.Context, actor Actor, fileID uuid.UUID) error {
	return s.withOwnedType(ctx, actor, domain.TypeStore, func(repo Repository, organization Organization) error {
		return repo.RemovePhoto(ctx, organization.ID, fileID)
	})
}

type MyOrganization struct {
	Organization     Organization
	StoreProfile     *domain.StoreProfile
	ConsignorProfile *domain.ConsignorProfile
	JastiperProfile  *domain.JastiperProfile
	Photos           []uuid.UUID
	Completeness     domain.Completeness
	ListingBlockers  []string
}

func (s *Service) Mine(ctx context.Context, actor Actor) (MyOrganization, error) {
	repo := s.Store.Reader()
	organization, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return MyOrganization{}, err
	}
	view := MyOrganization{Organization: organization}
	if err := loadTypeProfile(ctx, repo, &view); err != nil {
		return MyOrganization{}, err
	}
	facts, err := s.profileFacts(ctx, repo, actor, organization)
	if err != nil {
		return MyOrganization{}, err
	}
	view.Completeness = domain.ProfileCompleteness(facts)
	view.ListingBlockers = domain.ListingBlockers(facts)
	return view, nil
}

func loadTypeProfile(ctx context.Context, repo Repository, view *MyOrganization) error {
	var err error
	orgID := view.Organization.ID
	switch view.Organization.Type {
	case domain.TypeStore:
		if view.StoreProfile, err = repo.StoreProfile(ctx, orgID); err == nil {
			view.Photos, err = repo.Photos(ctx, orgID)
		}
	case domain.TypeConsignor:
		view.ConsignorProfile, err = repo.ConsignorProfile(ctx, orgID)
	case domain.TypeJastiper:
		view.JastiperProfile, err = repo.JastiperProfile(ctx, orgID)
	}
	if err != nil {
		return fmt.Errorf("load type profile: %w", err)
	}
	if view.Photos == nil {
		view.Photos = []uuid.UUID{}
	}
	return nil
}

func (s *Service) profileFacts(ctx context.Context, repo Repository, actor Actor, organization Organization) (domain.ProfileFacts, error) {
	view := MyOrganization{Organization: organization}
	if err := loadTypeProfile(ctx, repo, &view); err != nil {
		return domain.ProfileFacts{}, err
	}
	methods, err := repo.PaymentMethods(ctx, organization.ID)
	if err != nil {
		return domain.ProfileFacts{}, fmt.Errorf("list payment methods: %w", err)
	}
	products, err := repo.ActiveProductCount(ctx, organization.ID)
	if err != nil {
		return domain.ProfileFacts{}, fmt.Errorf("count products: %w", err)
	}
	facts := domain.ProfileFacts{
		Type: organization.Type, IsOwnerVerified: actor.IsVerified, HasName: organization.Base.Name != "",
		HasCity: organization.Base.CityCode != "", HasLocation: organization.Location != nil,
		HasDescription: organization.Base.Description != "", HasLogo: organization.LogoFileID != nil,
		Photos: len(view.Photos), ActiveProducts: products, PaymentMethods: len(methods),
	}
	applyTypeFacts(&facts, view)
	return facts, nil
}

func applyTypeFacts(facts *domain.ProfileFacts, view MyOrganization) {
	if store := view.StoreProfile; store != nil {
		facts.HasStoreKind = store.StoreKind != ""
		facts.AcceptedCategories = len(store.AcceptedCategoryCodes)
	}
	if jastiper := view.JastiperProfile; jastiper != nil {
		facts.HasHomeCity = jastiper.HomeCityCode != ""
		facts.HasBio = jastiper.Bio != ""
	}
}
