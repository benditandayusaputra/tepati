package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/adapter/store/jastipdb"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

func (r repository) PublicJastiper(ctx context.Context, slug string) (usecase.JastiperProfile, error) {
	row, err := r.queries.PublicJastiper(ctx, slug)
	if err != nil {
		return usecase.JastiperProfile{}, notFoundOr(err, "get public jastiper")
	}
	return usecase.JastiperProfile{
		ID: row.ID, Name: row.Name, Slug: row.Slug, CityName: row.CityName, Bio: row.Bio, Tier: int(row.Tier), FrozenAt: row.FrozenAt,
	}, nil
}

func (r repository) OpenSessions(ctx context.Context, jastiperID uuid.UUID, now time.Time) ([]usecase.Session, error) {
	rows, err := r.queries.OpenSessions(ctx, jastipdb.OpenSessionsParams{Now: now, JastiperOrgID: jastiperID})
	if err != nil {
		return nil, wrap(err, "list open sessions")
	}
	sessions := make([]usecase.Session, 0, len(rows))
	for _, row := range rows {
		session, err := sessionOf(row.JastipSession, row.JastiperName)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}
	return sessions, nil
}
