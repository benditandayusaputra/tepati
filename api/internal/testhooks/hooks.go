package testhooks

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	documentusecase "github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/config"
)

type Clock interface {
	Now() time.Time
}

type PasswordHasher interface {
	Hash(plain string) string
}

type IDGenerator interface {
	NewID() uuid.UUID
}

type DocumentOfferer interface {
	Offer(ctx context.Context, input documentusecase.OfferInput) (uuid.UUID, error)
}

type DeadlineRunner interface {
	RunDue(ctx context.Context) (int, error)
}

type Deps struct {
	Pool        *pgxpool.Pool
	Environment config.Environment
	Hasher      PasswordHasher
	IDs         IDGenerator
	Documents   DocumentOfferer
	Deadlines   DeadlineRunner
}
