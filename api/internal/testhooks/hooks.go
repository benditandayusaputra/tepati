package testhooks

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	documentusecase "github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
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

type DropRecorder interface {
	RecordByStore(ctx context.Context, actor dropusecase.Actor, input dropusecase.StoreRecordInput) (uuid.UUID, error)
	ConfirmByConsignor(ctx context.Context, actor dropusecase.Actor, dropID uuid.UUID) error
}

type CountRecorder interface {
	Record(ctx context.Context, actor countusecase.Actor, input countusecase.RecordInput) (uuid.UUID, error)
}

type Deps struct {
	Pool        *pgxpool.Pool
	Environment config.Environment
	Hasher      PasswordHasher
	IDs         IDGenerator
	Documents   DocumentOfferer
	Deadlines   DeadlineRunner
	Drops       DropRecorder
	Counts      CountRecorder
}
