package store

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/adapter/store/authdb"
	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func (r repository) InsertPasskey(ctx context.Context, passkey usecase.PasskeyRecord) error {
	err := r.queries.InsertPasskey(ctx, authdb.InsertPasskeyParams{
		ID: passkey.ID, UserID: passkey.UserID, CredentialID: passkey.CredentialID,
		PublicKeyCose: passkey.PublicKey, SignCount: int64(passkey.SignCount), Transports: passkey.Transports,
		Aaguid: passkey.AAGUID, BackupEligible: passkey.BackupEligible, BackupState: passkey.BackupState,
		Nickname: passkey.Name, CreatedAt: passkey.CreatedAt,
	})
	if database.IsCheckViolation(err) {
		return domain.ErrPasskeyLimitReached
	}
	return err
}

func (r repository) PasskeysOf(ctx context.Context, userID uuid.UUID) ([]usecase.PasskeyRecord, error) {
	rows, err := r.queries.ListPasskeys(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list passkeys: %w", err)
	}
	passkeys := make([]usecase.PasskeyRecord, 0, len(rows))
	for _, row := range rows {
		passkeys = append(passkeys, toPasskey(row))
	}
	return passkeys, nil
}

func (r repository) PasskeyByCredentialID(ctx context.Context, credentialID []byte) (usecase.PasskeyRecord, error) {
	row, err := r.queries.GetPasskeyByCredentialID(ctx, credentialID)
	if err != nil {
		return usecase.PasskeyRecord{}, notFoundOr(err, "get passkey")
	}
	return toPasskey(row), nil
}

func toPasskey(row authdb.WebauthnCredential) usecase.PasskeyRecord {
	return usecase.PasskeyRecord{
		ID: row.ID, UserID: row.UserID, CredentialID: row.CredentialID, PublicKey: row.PublicKeyCose,
		SignCount: signCountOf(row.SignCount), AAGUID: row.Aaguid, BackupEligible: row.BackupEligible,
		BackupState: row.BackupState, Transports: row.Transports, Name: row.Nickname,
		LastUsedAt: row.LastUsedAt, SuspendedAt: row.SuspendedAt, CreatedAt: row.CreatedAt,
	}
}

func signCountOf(stored int64) uint32 {
	if stored < 0 || stored > math.MaxUint32 {
		return 0
	}
	return uint32(stored)
}

func (r repository) RecordPasskeyUse(ctx context.Context, id uuid.UUID, assertion usecase.PasskeyAssertion, at time.Time) error {
	return r.queries.RecordPasskeyUse(ctx, authdb.RecordPasskeyUseParams{
		ID: id, SignCount: int64(assertion.SignCount), BackupState: assertion.BackupState, UsedAt: &at,
	})
}

func (r repository) SuspendPasskey(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.queries.SuspendPasskey(ctx, authdb.SuspendPasskeyParams{ID: id, SuspendedAt: &at})
}

func (r repository) DeletePasskey(ctx context.Context, userID, id uuid.UUID) error {
	deleted, err := r.queries.DeletePasskey(ctx, authdb.DeletePasskeyParams{ID: id, UserID: userID})
	return affectedOne(deleted, err, "delete passkey")
}

func (r repository) RenamePasskey(ctx context.Context, userID, id uuid.UUID, name string) error {
	renamed, err := r.queries.RenamePasskey(ctx, authdb.RenamePasskeyParams{ID: id, UserID: userID, Nickname: name})
	return affectedOne(renamed, err, "rename passkey")
}

func affectedOne(rows int64, err error, action string) error {
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r repository) SaveChallenge(ctx context.Context, challenge usecase.NewChallenge) error {
	return r.queries.InsertChallenge(ctx, authdb.InsertChallengeParams{
		ID: challenge.ID, UserID: challenge.UserID, Purpose: string(challenge.Purpose),
		ChallengeHash: challenge.ChallengeHash, ExpiresAt: challenge.ExpiresAt, CreatedAt: challenge.At,
	})
}

func (r repository) ConsumeChallenge(ctx context.Context, challengeHash []byte, purpose usecase.ChallengePurpose, now time.Time) (*uuid.UUID, error) {
	userID, err := r.queries.ConsumeChallenge(ctx, authdb.ConsumeChallengeParams{
		Now: now, ChallengeHash: challengeHash, Purpose: string(purpose),
	})
	if err != nil {
		return nil, notFoundOr(err, "consume challenge")
	}
	return userID, nil
}

func (r repository) RememberDevice(ctx context.Context, device usecase.KnownDevice) (bool, error) {
	inserted, err := r.queries.RememberDevice(ctx, authdb.RememberDeviceParams{
		ID: device.ID, UserID: device.UserID, FingerprintHash: device.FingerprintHash, FirstSeenAt: device.At,
	})
	return inserted == 1, err
}

func (r repository) EnqueueEmail(ctx context.Context, email usecase.OutgoingEmail) error {
	payload, err := json.Marshal(email.Payload)
	if err != nil {
		return fmt.Errorf("encode email payload: %w", err)
	}
	return r.queries.EnqueueEmail(ctx, authdb.EnqueueEmailParams{
		ID: email.ID, UserID: &email.UserID, ToEmail: email.To, Template: email.Template,
		Payload: payload, CreatedAt: email.At,
	})
}

func (r repository) RecordAudit(ctx context.Context, entry usecase.AuditEntry) error {
	return r.queries.InsertAuditLog(ctx, authdb.InsertAuditLogParams{
		ID: entry.ID, ActorID: &entry.ActorID, Action: entry.Action, EntityType: entry.EntityType,
		EntityID: &entry.EntityID, Ip: entry.IP, CreatedAt: entry.At,
	})
}
