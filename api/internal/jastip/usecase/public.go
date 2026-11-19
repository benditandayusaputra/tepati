package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type PublicRepository interface {
	PublicJastiper(ctx context.Context, slug string) (JastiperProfile, error)
	OpenSessions(ctx context.Context, filter SessionFilter, now time.Time) ([]OpenSession, error)
}

type JastiperProfile struct {
	ID           uuid.UUID
	Name         string
	Slug         string
	CityName     string
	Bio          string
	Tier         int
	FrozenAt     *time.Time
	WhatsApp     string
	LogoFileID   *uuid.UUID
	PhotoFileIDs []uuid.UUID
	JoinedAt     time.Time
	Location     kernel.Point
}

type PublicJastiper struct {
	Profile  JastiperProfile
	Limit    int64
	Held     int64
	IsFrozen bool
	Rating   *Rating
	Reviews  []PublicReview
	Sessions []SessionCard
}

type SessionFilter struct {
	JastiperID  uuid.UUID
	Handover    string
	DepositOnly bool
	MinTier     int
	ArriveBy    *time.Time
	Sort        string
	Text        string
	Origin      *kernel.Point
}

type Place struct {
	CityName       string
	Latitude       float64
	Longitude      float64
	PhotoFileIDs   []uuid.UUID
	DistanceMeters *float64
}

type OpenSession struct {
	Session     Session
	Tier        int
	OrdersTaken int
	Place       Place
}

type Rating struct {
	AverageTenths int
	Count         int
}

type SessionCard struct {
	Session    Session
	Tier       int
	OrdersLeft int
	TrustLeft  int64
	Rating     *Rating
	Place      Place
}

func (s *Service) OpenSessions(ctx context.Context, filter SessionFilter) ([]SessionCard, error) {
	repo := s.Store.Reader()
	sessions, err := repo.OpenSessions(ctx, filter, s.Clock.Now())
	if err != nil {
		return nil, err
	}
	return s.cardsOf(ctx, repo, sessions)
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
	view := PublicJastiper{Profile: profile, Limit: domain.TrustLimit(profile.Tier), Held: held, IsFrozen: profile.FrozenAt != nil}
	if view.Rating, err = s.ratingOf(ctx, repo, profile.ID); err != nil {
		return PublicJastiper{}, err
	}
	if view.Reviews, err = repo.JastiperReviews(ctx, profile.ID); err != nil {
		return PublicJastiper{}, err
	}
	sessions, err := repo.OpenSessions(ctx, SessionFilter{JastiperID: profile.ID}, s.Clock.Now())
	if err != nil {
		return PublicJastiper{}, err
	}
	view.Sessions, err = s.cardsOf(ctx, repo, sessions)
	return view, err
}

type jastiperFacts struct {
	trustLeft int64
	rating    *Rating
}

func (s *Service) cardsOf(ctx context.Context, repo Repository, sessions []OpenSession) ([]SessionCard, error) {
	known := map[uuid.UUID]jastiperFacts{}
	cards := make([]SessionCard, 0, len(sessions))
	for _, open := range sessions {
		jastiperID := open.Session.JastiperID
		facts, found := known[jastiperID]
		if !found {
			var err error
			if facts, err = s.jastiperFactsOf(ctx, repo, jastiperID, open.Tier); err != nil {
				return nil, err
			}
			known[jastiperID] = facts
		}
		cards = append(cards, SessionCard{
			Session: open.Session, Tier: open.Tier, OrdersLeft: max(open.Session.OrderQuota-open.OrdersTaken, 0),
			TrustLeft: facts.trustLeft, Rating: facts.rating, Place: open.Place,
		})
	}
	return cards, nil
}

func (s *Service) jastiperFactsOf(ctx context.Context, repo Repository, jastiperID uuid.UUID, tier int) (jastiperFacts, error) {
	held, err := repo.HeldFunds(ctx, jastiperID)
	if err != nil {
		return jastiperFacts{}, err
	}
	rating, err := s.ratingOf(ctx, repo, jastiperID)
	return jastiperFacts{trustLeft: max(domain.TrustLimit(tier)-held, 0), rating: rating}, err
}

func (s *Service) ratingOf(ctx context.Context, repo Repository, jastiperID uuid.UUID) (*Rating, error) {
	stars, reviews, err := repo.JastiperRating(ctx, jastiperID)
	if err != nil {
		return nil, err
	}
	tenths, isShown := domain.RatingTenths(stars, reviews)
	if !isShown {
		return nil, nil
	}
	return &Rating{AverageTenths: tenths, Count: reviews}, nil
}
