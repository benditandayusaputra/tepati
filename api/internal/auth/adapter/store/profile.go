package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/adapter/store/authdb"
	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func (r repository) UpdateProfile(ctx context.Context, id uuid.UUID, profile domain.AccountProfile, at time.Time) error {
	return r.queries.UpdateUserProfile(ctx, authdb.UpdateUserProfileParams{
		ID: id, FullName: profile.FullName, Whatsapp: profile.WhatsApp, UpdatedAt: at,
	})
}

func (r repository) SetAvatar(ctx context.Context, id uuid.UUID, fileID *uuid.UUID, at time.Time) error {
	return r.queries.SetUserAvatar(ctx, authdb.SetUserAvatarParams{ID: id, AvatarFileID: fileID, UpdatedAt: at})
}

func (r repository) OwnFilePurpose(ctx context.Context, userID, fileID uuid.UUID) (string, error) {
	purpose, err := r.queries.GetOwnFilePurpose(ctx, authdb.GetOwnFilePurposeParams{ID: fileID, OwnerUserID: userID})
	if err != nil {
		return "", notFoundOr(err, "get own file purpose")
	}
	return purpose, nil
}

func (r repository) UpdateEmail(ctx context.Context, id uuid.UUID, email string, at time.Time) error {
	err := r.queries.UpdateUserEmail(ctx, authdb.UpdateUserEmailParams{ID: id, Email: email, VerifiedAt: at})
	if database.IsUniqueViolation(err, usersEmailKey) {
		return domain.ErrEmailTaken
	}
	return err
}

func (r repository) ConsumeEmailChangeToken(ctx context.Context, tokenHash []byte, now time.Time) (usecase.EmailChange, error) {
	row, err := r.queries.ConsumeEmailChangeToken(ctx, authdb.ConsumeEmailChangeTokenParams{TokenHash: tokenHash, Now: now})
	if err != nil {
		return usecase.EmailChange{}, notFoundOr(err, "consume change email token")
	}
	return usecase.EmailChange{UserID: row.UserID, NewEmail: row.NewEmail}, nil
}
