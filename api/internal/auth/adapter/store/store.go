package store

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/auth/adapter/store/authdb"
	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

const usersEmailKey = "users_email_key"

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) InTx(ctx context.Context, fn func(usecase.Repository) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(repository{queries: authdb.New(tx)})
	})
}

func (s *Store) Reader() usecase.Repository {
	return repository{queries: authdb.New(s.pool)}
}

type repository struct {
	queries *authdb.Queries
}

func notFoundOr(err error, action string) error {
	if database.IsNoRows(err) {
		return domain.ErrNotFound
	}
	return fmt.Errorf("%s: %w", action, err)
}

func (r repository) CreateUser(ctx context.Context, user usecase.NewUser) error {
	err := r.queries.CreateUser(ctx, authdb.CreateUserParams{
		ID: user.ID, Email: user.Email, PasswordHash: user.PasswordHash, FullName: user.FullName,
		Whatsapp: user.WhatsApp, AgeConfirmedAt: user.At, PrivacyAcceptedAt: user.At, CreatedAt: user.At,
	})
	if database.IsUniqueViolation(err, usersEmailKey) {
		return domain.ErrEmailTaken
	}
	return err
}

func (r repository) UserByEmail(ctx context.Context, email string) (usecase.User, error) {
	row, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return usecase.User{}, notFoundOr(err, "get user by email")
	}
	return toUser(row), nil
}

func (r repository) UserByID(ctx context.Context, id uuid.UUID) (usecase.User, error) {
	row, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		return usecase.User{}, notFoundOr(err, "get user by id")
	}
	return toUser(row), nil
}

func toUser(row authdb.User) usecase.User {
	return usecase.User{
		ID: row.ID, Email: row.Email, FullName: row.FullName, PasswordHash: row.PasswordHash,
		WhatsApp: row.Whatsapp, AvatarFileID: row.AvatarFileID,
		EmailVerifiedAt: row.EmailVerifiedAt, IsDemo: row.IsDemo,
		Failures:                  domain.LoginFailures{Count: int(row.FailedLoginCount), LockedUntil: row.LockedUntil},
		PasswordLogins:            int(row.PasswordLoginCount),
		PasskeyPromptSnoozedUntil: row.PasskeyPromptSnoozedUntil,
	}
}

func (r repository) LockUser(ctx context.Context, id uuid.UUID) error {
	return r.queries.LockUser(ctx, id)
}

func (r repository) SaveLoginFailures(ctx context.Context, id uuid.UUID, failures domain.LoginFailures, at time.Time) error {
	return r.queries.UpdateLoginFailures(ctx, authdb.UpdateLoginFailuresParams{
		ID: id, FailedLoginCount: failureCountOf(failures.Count), LockedUntil: failures.LockedUntil, UpdatedAt: at,
	})
}

func failureCountOf(count int) int32 {
	if count < 0 || count > math.MaxInt32 {
		return 0
	}
	return int32(count)
}

func (r repository) RecordPasswordLogin(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.queries.RecordPasswordLogin(ctx, authdb.RecordPasswordLoginParams{ID: id, UpdatedAt: at})
}

func (r repository) MarkEmailVerified(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.queries.MarkEmailVerified(ctx, authdb.MarkEmailVerifiedParams{ID: id, VerifiedAt: &at})
}

func (r repository) UpdatePasswordHash(ctx context.Context, id uuid.UUID, hash string, at time.Time) error {
	return r.queries.UpdatePasswordHash(ctx, authdb.UpdatePasswordHashParams{ID: id, PasswordHash: hash, UpdatedAt: at})
}

func (r repository) RotateConfirmationKey(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.queries.RotateConfirmationKey(ctx, authdb.RotateConfirmationKeyParams{ID: id, UpdatedAt: at})
}

func (r repository) SnoozePasskeyPrompt(ctx context.Context, id uuid.UUID, until, at time.Time) error {
	return r.queries.SnoozePasskeyPrompt(ctx, authdb.SnoozePasskeyPromptParams{ID: id, SnoozedUntil: &until, UpdatedAt: at})
}

func (r repository) IssueEmailToken(ctx context.Context, token usecase.NewEmailToken) error {
	err := r.queries.RevokeOpenEmailTokens(ctx, authdb.RevokeOpenEmailTokensParams{
		UserID: token.UserID, Purpose: string(token.Purpose), RevokedAt: &token.At,
	})
	if err != nil {
		return fmt.Errorf("revoke open email tokens: %w", err)
	}
	return r.queries.CreateEmailToken(ctx, authdb.CreateEmailTokenParams{
		ID: token.ID, UserID: token.UserID, Purpose: string(token.Purpose),
		TokenHash: token.TokenHash, NewEmail: textOrNil(token.NewEmail), ExpiresAt: token.ExpiresAt, CreatedAt: token.At,
	})
}

func textOrNil(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

func (r repository) ConsumeEmailToken(ctx context.Context, tokenHash []byte, purpose domain.EmailTokenPurpose, now time.Time) (uuid.UUID, error) {
	userID, err := r.queries.ConsumeEmailToken(ctx, authdb.ConsumeEmailTokenParams{
		Now: now, TokenHash: tokenHash, Purpose: string(purpose),
	})
	if err != nil {
		return uuid.Nil, notFoundOr(err, "consume email token")
	}
	return userID, nil
}

func (r repository) CountEmailTokensSince(ctx context.Context, userID uuid.UUID, purpose domain.EmailTokenPurpose, since time.Time) (int64, error) {
	return r.queries.CountEmailTokensSince(ctx, authdb.CountEmailTokensSinceParams{
		UserID: userID, Purpose: string(purpose), Since: since,
	})
}
