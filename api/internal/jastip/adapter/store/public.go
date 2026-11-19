package store

import (
	"context"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/adapter/store/jastipdb"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

func (r repository) PublicJastiper(ctx context.Context, slug string) (usecase.JastiperProfile, error) {
	row, err := r.queries.PublicJastiper(ctx, slug)
	if err != nil {
		return usecase.JastiperProfile{}, notFoundOr(err, "get public jastiper")
	}
	return usecase.JastiperProfile{
		ID: row.ID, Name: row.Name, Slug: row.Slug, CityName: row.CityName, Bio: row.Bio, Tier: int(row.Tier), FrozenAt: row.FrozenAt,
		WhatsApp: row.Whatsapp, LogoFileID: row.LogoFileID, PhotoFileIDs: row.PhotoFileIds, JoinedAt: row.CreatedAt,
		Location: kernel.Point{Latitude: row.Latitude, Longitude: row.Longitude},
	}, nil
}

const (
	minTier       = 1
	sortByDefault = "deadline"
)

func (r repository) OpenSessions(ctx context.Context, filter usecase.SessionFilter, now time.Time) ([]usecase.OpenSession, error) {
	rows, err := r.queries.OpenSessions(ctx, openSessionsParams(filter, now))
	if err != nil {
		return nil, wrap(err, "list open sessions")
	}
	sessions := make([]usecase.OpenSession, 0, len(rows))
	for _, row := range rows {
		session, err := sessionOf(row.JastipSession, row.JastiperName)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, usecase.OpenSession{
			Session: session, Tier: int(row.Tier), OrdersTaken: int(row.OrdersTaken),
			Place: usecase.Place{
				CityName: row.CityName, Latitude: row.Latitude, Longitude: row.Longitude, PhotoFileIDs: row.PhotoFileIds,
				DistanceMeters: distanceOf(row.DistanceM),
			},
		})
	}
	return sessions, nil
}

func openSessionsParams(filter usecase.SessionFilter, now time.Time) jastipdb.OpenSessionsParams {
	params := jastipdb.OpenSessionsParams{
		Now: now, JastiperOrgID: filter.JastiperID, DepositOnly: filter.DepositOnly,
		MinTier: int32OrZero(int64(max(filter.MinTier, minTier))), ArriveBy: filter.ArriveBy, Sort: filter.Sort,
		Query: filter.Text,
	}
	if filter.Origin != nil {
		params.HasOrigin, params.OriginLatitude, params.OriginLongitude = true, filter.Origin.Latitude, filter.Origin.Longitude
	}
	if filter.Handover != "" {
		params.Handover = &filter.Handover
	}
	if params.Sort == "" {
		params.Sort = sortByDefault
	}
	return params
}

func distanceOf(meters float64) *float64 {
	if meters < 0 {
		return nil
	}
	return &meters
}
