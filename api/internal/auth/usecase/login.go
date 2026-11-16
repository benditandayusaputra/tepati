package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
)

const dummyPasswordHash = "$argon2id$v=19$m=19456,t=2,p=1$AQEBAQEBAQEBAQEBAQEBAQ$rtr/ASIA0xlkRZlrwcxivk0voNT7GYKFAtjjoAwKc34"

type LoginInput struct {
	Email        string
	Password     string
	CaptchaToken string
	ClientIP     string
	UserAgent    string
	DeviceID     string
}

func (s *Service) Login(ctx context.Context, input LoginInput) (LoginResult, error) {
	if err := ensureNotLimited(s.Limits.LoginFailuresByIP, input.ClientIP); err != nil {
		return LoginResult{}, err
	}
	if err := s.verifyCaptcha(ctx, input.CaptchaToken, input.ClientIP); err != nil {
		return LoginResult{}, err
	}
	var outcome loginOutcome
	err := s.Store.InTx(ctx, func(repo Repository) error {
		var err error
		outcome, err = s.attemptLogin(ctx, repo, input)
		return err
	})
	if err != nil {
		return LoginResult{}, err
	}
	if outcome.rejection != nil {
		return LoginResult{}, outcome.rejection
	}
	s.Mail.Wake()
	return outcome.result, nil
}

type loginOutcome struct {
	result    LoginResult
	rejection error
}

func rejected(reason error) loginOutcome {
	return loginOutcome{rejection: reason}
}

func (s *Service) attemptLogin(ctx context.Context, repo Repository, input LoginInput) (loginOutcome, error) {
	user, err := repo.UserByEmail(ctx, domain.NormalizeEmail(input.Email))
	if errors.Is(err, domain.ErrNotFound) {
		s.rejectUnknownEmail(input)
		return rejected(domain.ErrInvalidCredentials), nil
	}
	if err != nil {
		return loginOutcome{}, fmt.Errorf("load user by email: %w", err)
	}
	now := s.Clock.Now()
	if user.Failures.IsLocked(now) {
		return rejected(domain.RateLimitedError{RetryAfter: user.Failures.RetryAfter(now)}), nil
	}
	isMatch, needsRehash, err := s.Hasher.Verify(input.Password, user.PasswordHash)
	if err != nil {
		return loginOutcome{}, fmt.Errorf("verify password: %w", err)
	}
	if !isMatch {
		return rejected(domain.ErrInvalidCredentials), s.recordFailure(ctx, repo, user, input.ClientIP)
	}
	result, err := s.completePasswordLogin(ctx, repo, user, input, needsRehash)
	return loginOutcome{result: result}, err
}

func (s *Service) rejectUnknownEmail(input LoginInput) {
	_, _, _ = s.Hasher.Verify(input.Password, dummyPasswordHash)
	s.Limits.LoginFailuresByIP.Hit(input.ClientIP)
}

func (s *Service) recordFailure(ctx context.Context, repo Repository, user User, clientIP string) error {
	s.Limits.LoginFailuresByIP.Hit(clientIP)
	now := s.Clock.Now()
	if err := repo.SaveLoginFailures(ctx, user.ID, user.Failures.AfterFailure(now), now); err != nil {
		return fmt.Errorf("save login failures: %w", err)
	}
	return s.audit(ctx, repo, AuditEntry{ActorID: user.ID, Action: "LOGIN_FAILED", IP: clientIP})
}

func (s *Service) completePasswordLogin(ctx context.Context, repo Repository, user User, input LoginInput, needsRehash bool) (LoginResult, error) {
	now := s.Clock.Now()
	if err := repo.RecordPasswordLogin(ctx, user.ID, now); err != nil {
		return LoginResult{}, fmt.Errorf("record password login: %w", err)
	}
	if needsRehash {
		if err := repo.UpdatePasswordHash(ctx, user.ID, s.Hasher.Hash(input.Password), now); err != nil {
			return LoginResult{}, fmt.Errorf("rehash password: %w", err)
		}
	}
	return s.openSession(ctx, repo, user, deviceContext{input.ClientIP, input.UserAgent, input.DeviceID}, "LOGIN")
}

type deviceContext struct {
	clientIP  string
	userAgent string
	deviceID  string
}

func (s *Service) openSession(ctx context.Context, repo Repository, user User, device deviceContext, action string) (LoginResult, error) {
	tokens, err := s.startSession(ctx, repo, user.ID, device.userAgent)
	if err != nil {
		return LoginResult{}, err
	}
	remembered, err := s.rememberDevice(ctx, repo, user.ID, device.deviceID)
	if err != nil {
		return LoginResult{}, err
	}
	if err := s.notifyNewDevice(ctx, repo, user, remembered.isNew); err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Tokens: tokens, DeviceID: remembered.id}, s.audit(ctx, repo, AuditEntry{ActorID: user.ID, Action: action, IP: device.clientIP})
}

func (s *Service) Authenticate(ctx context.Context, accessToken string) (Principal, error) {
	if accessToken == "" {
		return Principal{}, domain.ErrSessionExpired
	}
	principal, err := s.Store.Reader().ActiveSessionByAccess(ctx, domain.HashToken(accessToken), s.Clock.Now())
	if errors.Is(err, domain.ErrNotFound) {
		return Principal{}, domain.ErrSessionExpired
	}
	if err != nil {
		return Principal{}, fmt.Errorf("load session: %w", err)
	}
	return principal, nil
}

func (s *Service) Logout(ctx context.Context, principal Principal) error {
	return s.Store.InTx(ctx, func(repo Repository) error {
		if err := repo.RevokeSession(ctx, principal.SessionID, s.Clock.Now()); err != nil {
			return fmt.Errorf("revoke session: %w", err)
		}
		return s.audit(ctx, repo, AuditEntry{ActorID: principal.UserID, Action: "LOGOUT"})
	})
}

func (s *Service) LogoutEverywhere(ctx context.Context, principal Principal) error {
	return s.Store.InTx(ctx, func(repo Repository) error {
		if err := s.endAllSessions(ctx, repo, principal.UserID); err != nil {
			return err
		}
		return s.audit(ctx, repo, AuditEntry{ActorID: principal.UserID, Action: "LOGOUT_ALL"})
	})
}

func (s *Service) endAllSessions(ctx context.Context, repo Repository, userID uuid.UUID) error {
	now := s.Clock.Now()
	if err := repo.RevokeUserSessions(ctx, userID, now); err != nil {
		return fmt.Errorf("revoke user sessions: %w", err)
	}
	if err := repo.RotateConfirmationKey(ctx, userID, now); err != nil {
		return fmt.Errorf("rotate confirmation key: %w", err)
	}
	return nil
}
