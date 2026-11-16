package usecase

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
)

func (s *Service) BeginPasskeyRegistration(ctx context.Context, principal Principal) (Ceremony, error) {
	if err := s.EnsureStepUp(principal); err != nil {
		return Ceremony{}, err
	}
	var ceremony Ceremony
	err := s.Store.InTx(ctx, func(repo Repository) error {
		account, err := s.passkeyAccount(ctx, repo, principal.UserID)
		if err != nil {
			return err
		}
		if !domain.CanAddPasskey(int64(len(account.Credentials))) {
			return domain.ErrPasskeyLimitReached
		}
		ceremony, err = s.Registrar.BeginRegistration(account)
		if err != nil {
			return fmt.Errorf("begin passkey registration: %w", err)
		}
		return s.saveChallenge(ctx, repo, ceremony.Challenge, ChallengeRegister, &principal.UserID)
	})
	return ceremony, err
}

type PasskeyRegistration struct {
	Principal Principal
	Name      string
	Response  []byte
}

func (s *Service) FinishPasskeyRegistration(ctx context.Context, input PasskeyRegistration) error {
	if err := s.EnsureStepUp(input.Principal); err != nil {
		return err
	}
	if fields := domain.ValidatePasskeyName(input.Name); len(fields) > 0 {
		return domain.ValidationError{Fields: fields}
	}
	challenge, err := s.Registrar.RegistrationChallenge(input.Response)
	if err != nil {
		return domain.ErrPasskeyFailed
	}
	err = s.Store.InTx(ctx, func(repo Repository) error {
		if err := s.consumeOwnChallenge(ctx, repo, challenge, ChallengeRegister, input.Principal); err != nil {
			return err
		}
		return s.addPasskey(ctx, repo, input, challenge)
	})
	if err != nil {
		return err
	}
	s.Mail.Wake()
	return nil
}

func (s *Service) addPasskey(ctx context.Context, repo Repository, input PasskeyRegistration, challenge string) error {
	if err := repo.LockUser(ctx, input.Principal.UserID); err != nil {
		return fmt.Errorf("lock user: %w", err)
	}
	account, err := s.passkeyAccount(ctx, repo, input.Principal.UserID)
	if err != nil {
		return err
	}
	if !domain.CanAddPasskey(int64(len(account.Credentials))) {
		return domain.ErrPasskeyLimitReached
	}
	created, err := s.Registrar.FinishRegistration(account, challenge, input.Response)
	if err != nil {
		return domain.ErrPasskeyFailed
	}
	record := PasskeyRecord{
		ID: s.IDs.NewID(), UserID: input.Principal.UserID, CredentialID: created.CredentialID,
		PublicKey: created.PublicKey, SignCount: created.SignCount, AAGUID: created.AAGUID,
		BackupEligible: created.BackupEligible, BackupState: created.BackupState,
		Transports: created.Transports, Name: strings.TrimSpace(input.Name), CreatedAt: s.Clock.Now(),
	}
	if err := repo.InsertPasskey(ctx, record); err != nil {
		return fmt.Errorf("insert passkey: %w", err)
	}
	return s.announcePasskeyChange(ctx, repo, account, emailPasskeyAdded, record)
}

func (s *Service) announcePasskeyChange(ctx context.Context, repo Repository, account PasskeyAccount, template string, record PasskeyRecord) error {
	user := User{ID: record.UserID, Email: account.Email, FullName: account.FullName}
	payload := map[string]string{"passkey_name": record.Name, "security_url": s.link(securitySettingsPath)}
	if err := s.enqueueEmail(ctx, repo, user, template, payload); err != nil {
		return err
	}
	return s.audit(ctx, repo, AuditEntry{ActorID: record.UserID, Action: strings.ToUpper(template), EntityType: "passkey", EntityID: record.ID})
}

func (s *Service) ListPasskeys(ctx context.Context, principal Principal) ([]PasskeyRecord, error) {
	passkeys, err := s.Store.Reader().PasskeysOf(ctx, principal.UserID)
	if err != nil {
		return nil, fmt.Errorf("list passkeys: %w", err)
	}
	return passkeys, nil
}

func (s *Service) RenamePasskey(ctx context.Context, principal Principal, id uuid.UUID, name string) error {
	if fields := domain.ValidatePasskeyName(name); len(fields) > 0 {
		return domain.ValidationError{Fields: fields}
	}
	return s.Store.InTx(ctx, func(repo Repository) error {
		return repo.RenamePasskey(ctx, principal.UserID, id, strings.TrimSpace(name))
	})
}

func (s *Service) DeletePasskey(ctx context.Context, principal Principal, id uuid.UUID) error {
	if err := s.EnsureStepUp(principal); err != nil {
		return err
	}
	err := s.Store.InTx(ctx, func(repo Repository) error {
		account, err := s.passkeyAccount(ctx, repo, principal.UserID)
		if err != nil {
			return err
		}
		removed, err := findPasskey(ctx, repo, principal.UserID, id)
		if err != nil {
			return err
		}
		if err := repo.DeletePasskey(ctx, principal.UserID, id); err != nil {
			return err
		}
		return s.announcePasskeyChange(ctx, repo, account, emailPasskeyRemoved, removed)
	})
	if err != nil {
		return err
	}
	s.Mail.Wake()
	return nil
}

func findPasskey(ctx context.Context, repo Repository, userID, id uuid.UUID) (PasskeyRecord, error) {
	passkeys, err := repo.PasskeysOf(ctx, userID)
	if err != nil {
		return PasskeyRecord{}, fmt.Errorf("load passkeys: %w", err)
	}
	for _, passkey := range passkeys {
		if passkey.ID == id {
			return passkey, nil
		}
	}
	return PasskeyRecord{}, domain.ErrNotFound
}

func (s *Service) passkeyAccount(ctx context.Context, repo Repository, userID uuid.UUID) (PasskeyAccount, error) {
	user, err := repo.UserByID(ctx, userID)
	if err != nil {
		return PasskeyAccount{}, fmt.Errorf("load user: %w", err)
	}
	passkeys, err := repo.PasskeysOf(ctx, userID)
	if err != nil {
		return PasskeyAccount{}, fmt.Errorf("load passkeys: %w", err)
	}
	active := make([]PasskeyRecord, 0, len(passkeys))
	for _, passkey := range passkeys {
		if !passkey.IsSuspended() {
			active = append(active, passkey)
		}
	}
	return PasskeyAccount{Handle: userID[:], Email: user.Email, FullName: user.FullName, Credentials: active}, nil
}

func (s *Service) saveChallenge(ctx context.Context, repo Repository, challenge string, purpose ChallengePurpose, userID *uuid.UUID) error {
	now := s.Clock.Now()
	record := NewChallenge{
		ID: s.IDs.NewID(), UserID: userID, Purpose: purpose,
		ChallengeHash: domain.HashToken(challenge), ExpiresAt: domain.PasskeyChallengeExpiry(now), At: now,
	}
	if err := repo.SaveChallenge(ctx, record); err != nil {
		return fmt.Errorf("save %s challenge: %w", purpose, err)
	}
	return nil
}

func (s *Service) consumeChallenge(ctx context.Context, repo Repository, challenge string, purpose ChallengePurpose) (*uuid.UUID, error) {
	userID, err := repo.ConsumeChallenge(ctx, domain.HashToken(challenge), purpose, s.Clock.Now())
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrPasskeyFailed
	}
	if err != nil {
		return nil, fmt.Errorf("consume %s challenge: %w", purpose, err)
	}
	return userID, nil
}

func (s *Service) consumeOwnChallenge(ctx context.Context, repo Repository, challenge string, purpose ChallengePurpose, principal Principal) error {
	userID, err := s.consumeChallenge(ctx, repo, challenge, purpose)
	if err != nil {
		return err
	}
	if userID == nil || *userID != principal.UserID {
		return domain.ErrPasskeyFailed
	}
	return nil
}

type verifiedCredential struct {
	record    PasskeyRecord
	rejection error
}

func refused(reason error) verifiedCredential {
	return verifiedCredential{rejection: reason}
}

func (s *Service) verifyAssertion(ctx context.Context, repo Repository, info AssertionInfo, response []byte) (verifiedCredential, error) {
	record, err := repo.PasskeyByCredentialID(ctx, info.CredentialID)
	if errors.Is(err, domain.ErrNotFound) {
		return refused(domain.ErrPasskeyFailed), nil
	}
	if err != nil {
		return verifiedCredential{}, fmt.Errorf("load passkey: %w", err)
	}
	if record.IsSuspended() {
		return refused(domain.ErrPasskeyCloned), nil
	}
	if len(info.UserHandle) > 0 && !bytes.Equal(info.UserHandle, record.UserID[:]) {
		return refused(domain.ErrPasskeyFailed), nil
	}
	account, err := s.passkeyAccount(ctx, repo, record.UserID)
	if err != nil {
		return verifiedCredential{}, err
	}
	assertion, err := s.Verifier.FinishLogin(account, info.Challenge, response)
	if err != nil || !assertion.IsUserVerified {
		return refused(domain.ErrPasskeyFailed), nil
	}
	return s.acceptCounter(ctx, repo, account, record, assertion)
}

func (s *Service) acceptCounter(ctx context.Context, repo Repository, account PasskeyAccount, record PasskeyRecord, assertion PasskeyAssertion) (verifiedCredential, error) {
	now := s.Clock.Now()
	if domain.HasCounterRegressed(record.SignCount, assertion.SignCount) {
		if err := repo.SuspendPasskey(ctx, record.ID, now); err != nil {
			return verifiedCredential{}, fmt.Errorf("suspend passkey: %w", err)
		}
		return refused(domain.ErrPasskeyCloned), s.announcePasskeyChange(ctx, repo, account, emailPasskeySuspend, record)
	}
	if err := repo.RecordPasskeyUse(ctx, record.ID, assertion, now); err != nil {
		return verifiedCredential{}, fmt.Errorf("record passkey use: %w", err)
	}
	return verifiedCredential{record: record}, nil
}
