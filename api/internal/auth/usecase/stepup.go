package usecase

import (
	"context"
	"fmt"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
)

func (s *Service) EnsureStepUp(principal Principal) error {
	if !domain.IsStepUpValid(principal.StepUpUntil, s.Clock.Now()) {
		return domain.ErrStepUpRequired
	}
	return nil
}

func (s *Service) StepUpWithPassword(ctx context.Context, principal Principal, password, clientIP string) error {
	if err := ensureNotLimited(s.Limits.LoginFailuresByIP, clientIP); err != nil {
		return err
	}
	user, err := s.Store.Reader().UserByID(ctx, principal.UserID)
	if err != nil {
		return fmt.Errorf("load user: %w", err)
	}
	isMatch, _, err := s.Hasher.Verify(password, user.PasswordHash)
	if err != nil {
		return fmt.Errorf("verify password: %w", err)
	}
	if !isMatch {
		s.Limits.LoginFailuresByIP.Hit(clientIP)
		return domain.ErrWrongPassword
	}
	return s.Store.InTx(ctx, func(repo Repository) error {
		return s.confirmIdentity(ctx, repo, principal, StepUpPassword)
	})
}

func (s *Service) confirmIdentity(ctx context.Context, repo Repository, principal Principal, method StepUpMethod) error {
	if err := repo.SetStepUp(ctx, principal.SessionID, domain.StepUpExpiry(s.Clock.Now()), method); err != nil {
		return fmt.Errorf("set step-up: %w", err)
	}
	return s.audit(ctx, repo, AuditEntry{ActorID: principal.UserID, Action: "STEP_UP_" + string(method)})
}

func (s *Service) BeginPasskeyStepUp(ctx context.Context, principal Principal) (Ceremony, error) {
	var ceremony Ceremony
	err := s.Store.InTx(ctx, func(repo Repository) error {
		account, err := s.passkeyAccount(ctx, repo, principal.UserID)
		if err != nil {
			return err
		}
		if len(account.Credentials) == 0 {
			return domain.ErrPasskeyFailed
		}
		ceremony, err = s.Verifier.BeginAccountLogin(account)
		if err != nil {
			return fmt.Errorf("begin passkey step-up: %w", err)
		}
		return s.saveChallenge(ctx, repo, ceremony.Challenge, ChallengeStepUp, &principal.UserID)
	})
	return ceremony, err
}

func (s *Service) FinishPasskeyStepUp(ctx context.Context, principal Principal, response []byte) error {
	info, err := s.Verifier.InspectAssertion(response)
	if err != nil {
		return domain.ErrPasskeyFailed
	}
	var rejection error
	err = s.Store.InTx(ctx, func(repo Repository) error {
		if err := s.consumeOwnChallenge(ctx, repo, info.Challenge, ChallengeStepUp, principal); err != nil {
			return err
		}
		credential, err := s.verifyAssertion(ctx, repo, info, response)
		if err != nil || credential.rejection != nil {
			rejection = credential.rejection
			return err
		}
		if credential.record.UserID != principal.UserID {
			return domain.ErrPasskeyFailed
		}
		return s.confirmIdentity(ctx, repo, principal, StepUpPasskey)
	})
	if err != nil {
		return err
	}
	s.Mail.Wake()
	return rejection
}
