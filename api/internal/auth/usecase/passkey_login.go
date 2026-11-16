package usecase

import (
	"context"
	"fmt"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
)

func (s *Service) BeginPasskeyLogin(ctx context.Context, clientIP string) (Ceremony, error) {
	if err := ensureNotLimited(s.Limits.PasskeyLogin, clientIP); err != nil {
		return Ceremony{}, err
	}
	s.Limits.PasskeyLogin.Hit(clientIP)
	ceremony, err := s.Verifier.BeginDiscoverableLogin()
	if err != nil {
		return Ceremony{}, fmt.Errorf("begin passkey login: %w", err)
	}
	err = s.Store.InTx(ctx, func(repo Repository) error {
		return s.saveChallenge(ctx, repo, ceremony.Challenge, ChallengeLogin, nil)
	})
	return ceremony, err
}

type PasskeyLoginInput struct {
	Response  []byte
	ClientIP  string
	UserAgent string
	DeviceID  string
}

func (s *Service) FinishPasskeyLogin(ctx context.Context, input PasskeyLoginInput) (LoginResult, error) {
	info, err := s.Verifier.InspectAssertion(input.Response)
	if err != nil {
		return LoginResult{}, domain.ErrPasskeyFailed
	}
	var outcome loginOutcome
	err = s.Store.InTx(ctx, func(repo Repository) error {
		if _, err := s.consumeChallenge(ctx, repo, info.Challenge, ChallengeLogin); err != nil {
			return err
		}
		var err error
		outcome, err = s.loginWithAssertion(ctx, repo, info, input)
		return err
	})
	if err != nil {
		return LoginResult{}, err
	}
	s.Mail.Wake()
	if outcome.rejection != nil {
		return LoginResult{}, outcome.rejection
	}
	return outcome.result, nil
}

func (s *Service) loginWithAssertion(ctx context.Context, repo Repository, info AssertionInfo, input PasskeyLoginInput) (loginOutcome, error) {
	verified, err := s.verifyAssertion(ctx, repo, info, input.Response)
	if err != nil || verified.rejection != nil {
		return rejected(verified.rejection), err
	}
	user, err := repo.UserByID(ctx, verified.record.UserID)
	if err != nil {
		return loginOutcome{}, fmt.Errorf("load user: %w", err)
	}
	device := deviceContext{input.ClientIP, input.UserAgent, input.DeviceID}
	result, err := s.openSession(ctx, repo, user, device, "LOGIN_PASSKEY")
	return loginOutcome{result: result}, err
}
