package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/org/domain"
)

const (
	purposeLogo  = "ORG_LOGO"
	purposePhoto = "ORG_PHOTO"
	purposeQRIS  = "QRIS"
)

type Dependencies struct {
	Store      Store
	Clock      Clock
	IDs        IDGenerator
	Cipher     AccountCipher
	Mail       MailWaker
	AppBaseURL string
}

type Service struct {
	Dependencies
}

func NewService(deps Dependencies) *Service {
	return &Service{Dependencies: deps}
}

type CreateInput struct {
	Type domain.Type
	Base domain.BaseProfile
}

func (s *Service) Create(ctx context.Context, actor Actor, input CreateInput) (Organization, error) {
	if !input.Type.IsKnown() {
		return Organization{}, domain.ValidationError{Fields: []domain.FieldError{{Field: "type", Code: "OPTION_UNKNOWN"}}}
	}
	base, fields := domain.NormalizeBaseProfile(input.Base)
	if len(fields) > 0 {
		return Organization{}, domain.ValidationError{Fields: fields}
	}
	var created Organization
	err := s.Store.InTx(ctx, func(repo Repository) error {
		if err := ensureNoOrganization(ctx, repo, actor.UserID); err != nil {
			return err
		}
		organization, err := s.newOrganization(ctx, repo, actor, input.Type, base)
		if err != nil {
			return err
		}
		if err := repo.CreateOrganization(ctx, organization); err != nil {
			return fmt.Errorf("create organization: %w", err)
		}
		created, err = repo.OwnedOrganization(ctx, actor.UserID)
		return err
	})
	return created, err
}

func ensureNoOrganization(ctx context.Context, repo Repository, userID uuid.UUID) error {
	_, err := repo.OwnedOrganization(ctx, userID)
	if err == nil {
		return domain.ErrAlreadyOwnsBusiness
	}
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	return err
}

func (s *Service) newOrganization(ctx context.Context, repo Repository, actor Actor, orgType domain.Type, base domain.BaseProfile) (NewOrganization, error) {
	timezone, err := timezoneOf(ctx, repo, base.ProvinceCode)
	if err != nil {
		return NewOrganization{}, err
	}
	baseSlug := domain.Slugify(base.Name)
	taken, err := repo.SlugsLike(ctx, baseSlug)
	if err != nil {
		return NewOrganization{}, fmt.Errorf("list slugs: %w", err)
	}
	return NewOrganization{
		ID: s.IDs.NewID(), OwnerID: actor.UserID, Type: orgType, Slug: domain.AvailableSlug(baseSlug, taken),
		Base: base, Timezone: timezone, At: s.Clock.Now(),
	}, nil
}

func timezoneOf(ctx context.Context, repo Repository, provinceCode string) (string, error) {
	province, err := repo.Province(ctx, provinceCode)
	if errors.Is(err, domain.ErrNotFound) {
		return "", domain.ValidationError{Fields: []domain.FieldError{{Field: "province_code", Code: "OPTION_UNKNOWN"}}}
	}
	if err != nil {
		return "", fmt.Errorf("load province: %w", err)
	}
	return province.Timezone, nil
}

func (s *Service) UpdateBase(ctx context.Context, actor Actor, input domain.BaseProfile) error {
	base, fields := domain.NormalizeBaseProfile(input)
	if len(fields) > 0 {
		return domain.ValidationError{Fields: fields}
	}
	return s.Store.InTx(ctx, func(repo Repository) error {
		organization, err := repo.OwnedOrganization(ctx, actor.UserID)
		if err != nil {
			return err
		}
		timezone, err := timezoneOf(ctx, repo, base.ProvinceCode)
		if err != nil {
			return err
		}
		return repo.UpdateBase(ctx, BaseUpdate{OrgID: organization.ID, Base: base, Timezone: timezone, At: s.Clock.Now()})
	})
}

func (s *Service) SetLocation(ctx context.Context, actor Actor, exact domain.Coordinates) error {
	if !exact.IsInIndonesia() {
		return domain.ValidationError{Fields: []domain.FieldError{{Field: "location", Code: "LOCATION_OUTSIDE_INDONESIA"}}}
	}
	return s.Store.InTx(ctx, func(repo Repository) error {
		organization, err := repo.OwnedOrganization(ctx, actor.UserID)
		if err != nil {
			return err
		}
		public := domain.PublicLocation(organization.Type, exact)
		return repo.SetLocation(ctx, organization.ID, exact, public, s.Clock.Now())
	})
}

func (s *Service) SetLogo(ctx context.Context, actor Actor, fileID uuid.UUID) error {
	return s.Store.InTx(ctx, func(repo Repository) error {
		organization, err := repo.OwnedOrganization(ctx, actor.UserID)
		if err != nil {
			return err
		}
		if err := ensureOwnFile(ctx, repo, actor.UserID, fileID, purposeLogo); err != nil {
			return err
		}
		return repo.SetLogo(ctx, organization.ID, fileID, s.Clock.Now())
	})
}

func ensureOwnFile(ctx context.Context, repo Repository, userID, fileID uuid.UUID, purpose string) error {
	actual, err := repo.UserFilePurpose(ctx, fileID, userID)
	if errors.Is(err, domain.ErrNotFound) || (err == nil && actual != purpose) {
		return domain.ValidationError{Fields: []domain.FieldError{{Field: "file_id", Code: "FILE_PURPOSE"}}}
	}
	return err
}

func (s *Service) SetListed(ctx context.Context, actor Actor, isListed bool) error {
	return s.Store.InTx(ctx, func(repo Repository) error {
		organization, err := repo.OwnedOrganization(ctx, actor.UserID)
		if err != nil {
			return err
		}
		if isListed {
			if err := s.ensureListable(ctx, repo, actor, organization); err != nil {
				return err
			}
		}
		return repo.SetListed(ctx, organization.ID, isListed, s.Clock.Now())
	})
}

func (s *Service) ensureListable(ctx context.Context, repo Repository, actor Actor, organization Organization) error {
	facts, err := s.profileFacts(ctx, repo, actor, organization)
	if err != nil {
		return err
	}
	if blockers := domain.ListingBlockers(facts); len(blockers) > 0 {
		return domain.ProfileIncompleteError{Missing: blockers}
	}
	return nil
}
