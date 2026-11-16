package testhooks

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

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

type Deps struct {
	Pool        *pgxpool.Pool
	Environment config.Environment
	Hasher      PasswordHasher
	IDs         IDGenerator
}
