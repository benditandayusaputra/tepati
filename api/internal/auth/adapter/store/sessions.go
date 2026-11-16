package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/adapter/store/authdb"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
)

func (r repository) CreateSession(ctx context.Context, session usecase.NewSession) error {
	return r.queries.CreateSession(ctx, authdb.CreateSessionParams{
		ID: session.ID, UserID: session.UserID, FamilyID: session.FamilyID,
		TokenHash: session.RefreshHash, AccessHash: session.AccessHash,
		AccessExpiresAt: session.AccessExpiresAt, ExpiresAt: session.ExpiresAt,
		StepUpUntil: session.StepUpUntil, StepUpMethod: methodText(session.StepUpMethod),
		DeviceLabel: session.DeviceLabel, CreatedAt: session.At,
	})
}

func (r repository) ActiveSessionByAccess(ctx context.Context, accessHash []byte, now time.Time) (usecase.Principal, error) {
	row, err := r.queries.GetActiveSessionByAccessHash(ctx, authdb.GetActiveSessionByAccessHashParams{AccessHash: accessHash, Now: now})
	if err != nil {
		return usecase.Principal{}, notFoundOr(err, "get session by access hash")
	}
	return usecase.Principal{
		UserID: row.UserID, SessionID: row.ID, FamilyID: row.FamilyID,
		StepUpUntil: row.StepUpUntil, StepUpMethod: methodOf(row.StepUpMethod),
		IsVerified: row.EmailVerifiedAt != nil || row.IsDemo,
	}, nil
}

func (r repository) SessionByRefreshForUpdate(ctx context.Context, refreshHash []byte) (usecase.SessionRecord, error) {
	row, err := r.queries.GetSessionByTokenHashForUpdate(ctx, refreshHash)
	if err != nil {
		return usecase.SessionRecord{}, notFoundOr(err, "get session by refresh hash")
	}
	return usecase.SessionRecord{
		ID: row.ID, UserID: row.UserID, FamilyID: row.FamilyID, ExpiresAt: row.ExpiresAt,
		RotatedAt: row.RotatedAt, RevokedAt: row.RevokedAt, StepUpUntil: row.StepUpUntil,
		StepUpMethod: methodOf(row.StepUpMethod), DeviceLabel: row.DeviceLabel,
	}, nil
}

func (r repository) MarkSessionRotated(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.queries.MarkSessionRotated(ctx, authdb.MarkSessionRotatedParams{ID: id, RotatedAt: &at})
}

func (r repository) RevokeSession(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.queries.RevokeSession(ctx, authdb.RevokeSessionParams{ID: id, RevokedAt: &at})
}

func (r repository) RevokeSessionFamily(ctx context.Context, familyID uuid.UUID, at time.Time) error {
	return r.queries.RevokeSessionFamily(ctx, authdb.RevokeSessionFamilyParams{FamilyID: familyID, RevokedAt: &at})
}

func (r repository) RevokeUserSessions(ctx context.Context, userID uuid.UUID, at time.Time) error {
	return r.queries.RevokeUserSessions(ctx, authdb.RevokeUserSessionsParams{UserID: userID, RevokedAt: &at})
}

func (r repository) SetStepUp(ctx context.Context, sessionID uuid.UUID, until time.Time, method usecase.StepUpMethod) error {
	return r.queries.SetSessionStepUp(ctx, authdb.SetSessionStepUpParams{ID: sessionID, StepUpUntil: &until, StepUpMethod: methodText(&method)})
}

func methodText(method *usecase.StepUpMethod) *string {
	if method == nil {
		return nil
	}
	text := string(*method)
	return &text
}

func methodOf(text *string) *usecase.StepUpMethod {
	if text == nil {
		return nil
	}
	method := usecase.StepUpMethod(*text)
	return &method
}
