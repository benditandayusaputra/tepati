package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/klg/adapter/store/klgdb"
	"github.com/benditandayusaputra/tepati/api/internal/klg/usecase"
)

type Repository struct {
	db klgdb.DBTX
}

func New(db klgdb.DBTX) Repository {
	return Repository{db: db}
}

func (r Repository) KeyVersion(ctx context.Context, userID uuid.UUID) (int, error) {
	version, err := klgdb.New(r.db).KeyVersion(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("get key version: %w", err)
	}
	return int(version), nil
}

func (r Repository) RotateKey(ctx context.Context, userID uuid.UUID, at time.Time) error {
	if err := klgdb.New(r.db).RotateKey(ctx, klgdb.RotateKeyParams{ID: userID, UpdatedAt: at}); err != nil {
		return fmt.Errorf("rotate key: %w", err)
	}
	return nil
}

func (r Repository) Members(ctx context.Context, orgID uuid.UUID) ([]usecase.Member, error) {
	rows, err := klgdb.New(r.db).OrganizationMembers(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	members := make([]usecase.Member, 0, len(rows))
	for _, row := range rows {
		members = append(members, usecase.Member{UserID: row.ID, Name: row.FullName, KeyVersion: int(row.KlgKeyVersion)})
	}
	return members, nil
}
