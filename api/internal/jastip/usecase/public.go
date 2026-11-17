package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
)

type PublicRepository interface {
	PublicJastiper(ctx context.Context, slug string) (JastiperProfile, error)
	OpenSessions(ctx context.Context, jastiperID uuid.UUID, now time.Time) ([]Session, error)
}

type JastiperProfile struct {
	ID       uuid.UUID
	Name     string
	Slug     string
	CityName string
	Bio      string
	Tier     int
	FrozenAt *time.Time
}

type PublicJastiper struct {
	Profile  JastiperProfile
	Limit    int64
	Held     int64
	IsFrozen bool
	Sessions []Session
}

func (s *Service) OpenSessions(ctx context.Context) ([]Session, error) {
	return s.Store.Reader().OpenSessions(ctx, uuid.Nil, s.Clock.Now())
}

func (s *Service) Jastiper(ctx context.Context, slug string) (PublicJastiper, error) {
	repo := s.Store.Reader()
	profile, err := repo.PublicJastiper(ctx, slug)
	if err != nil {
		return PublicJastiper{}, err
	}
	held, err := repo.HeldFunds(ctx, profile.ID)
	if err != nil {
		return PublicJastiper{}, err
	}
	sessions, err := repo.OpenSessions(ctx, profile.ID, s.Clock.Now())
	return PublicJastiper{
		Profile: profile, Limit: domain.TrustLimit(profile.Tier), Held: held, IsFrozen: profile.FrozenAt != nil, Sessions: sessions,
	}, err
}
