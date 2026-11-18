package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
)

type RegisterInput struct {
	Registration domain.Registration
	CaptchaToken string
	ClientIP     string
	UserAgent    string
	DeviceID     string
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (LoginResult, error) {
	if err := ensureNotLimited(s.Limits.Registration, input.ClientIP); err != nil {
		return LoginResult{}, err
	}
	if err := s.verifyCaptcha(ctx, input.CaptchaToken, input.ClientIP); err != nil {
		return LoginResult{}, err
	}
	if fields := domain.ValidateRegistration(input.Registration); len(fields) > 0 {
		return LoginResult{}, domain.ValidationError{Fields: fields}
	}
	s.Limits.Registration.Hit(input.ClientIP)
	user := s.newUser(input.Registration)
	var result LoginResult
	err := s.Store.InTx(ctx, func(repo Repository) error {
		var err error
		result, err = s.createAccount(ctx, repo, user, input)
		return err
	})
	if err != nil {
		return LoginResult{}, err
	}
	s.Mail.Wake()
	return result, nil
}

func (s *Service) newUser(registration domain.Registration) NewUser {
	return NewUser{
		ID:           s.IDs.NewID(),
		Email:        domain.NormalizeEmail(registration.Email),
		FullName:     domain.NormalizeName(registration.FullName),
		WhatsApp:     domain.NormalizeWhatsApp(registration.WhatsApp),
		PasswordHash: s.Hasher.Hash(registration.Password),
		At:           s.Clock.Now(),
	}
}

func (s *Service) createAccount(ctx context.Context, repo Repository, newUser NewUser, input RegisterInput) (LoginResult, error) {
	if err := repo.CreateUser(ctx, newUser); err != nil {
		return LoginResult{}, fmt.Errorf("create user: %w", err)
	}
	user := User{ID: newUser.ID, Email: newUser.Email, FullName: newUser.FullName}
	if err := s.sendVerification(ctx, repo, user); err != nil {
		return LoginResult{}, err
	}
	tokens, err := s.startSession(ctx, repo, user.ID, input.UserAgent)
	if err != nil {
		return LoginResult{}, err
	}
	device, err := s.rememberDevice(ctx, repo, user.ID, input.DeviceID)
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Tokens: tokens, DeviceID: device.id}, s.audit(ctx, repo, AuditEntry{ActorID: user.ID, Action: "REGISTER", IP: input.ClientIP})
}

func (s *Service) sendVerification(ctx context.Context, repo Repository, user User) error {
	raw, err := s.issueEmailToken(ctx, repo, user, domain.PurposeVerifyEmail)
	if err != nil {
		return err
	}
	return s.enqueueEmail(ctx, repo, user, emailVerify, map[string]string{"verify_url": s.link(verifyEmailPath + raw)})
}

func (s *Service) issueEmailToken(ctx context.Context, repo Repository, user User, purpose domain.EmailTokenPurpose) (string, error) {
	token, raw := s.newEmailToken(user.ID, purpose)
	return raw, saveEmailToken(ctx, repo, token)
}

func (s *Service) newEmailToken(userID uuid.UUID, purpose domain.EmailTokenPurpose) (NewEmailToken, string) {
	raw := s.Tokens.NewToken()
	now := s.Clock.Now()
	return NewEmailToken{
		ID: s.IDs.NewID(), UserID: userID, Purpose: purpose,
		TokenHash: domain.HashToken(raw), ExpiresAt: now.Add(purpose.Lifetime()), At: now,
	}, raw
}

func saveEmailToken(ctx context.Context, repo Repository, token NewEmailToken) error {
	if err := repo.IssueEmailToken(ctx, token); err != nil {
		return fmt.Errorf("issue %s token: %w", token.Purpose, err)
	}
	return nil
}

type ResendInput struct {
	Principal    Principal
	CaptchaToken string
	ClientIP     string
}

func (s *Service) ResendVerification(ctx context.Context, input ResendInput) error {
	if err := s.verifyCaptcha(ctx, input.CaptchaToken, input.ClientIP); err != nil {
		return err
	}
	err := s.Store.InTx(ctx, func(repo Repository) error {
		user, err := repo.UserByID(ctx, input.Principal.UserID)
		if err != nil {
			return fmt.Errorf("load user: %w", err)
		}
		if user.IsVerified() {
			return domain.ErrAlreadyVerified
		}
		if err := s.ensureResendAllowed(ctx, repo, user); err != nil {
			return err
		}
		return s.sendVerification(ctx, repo, user)
	})
	if err != nil {
		return err
	}
	s.Mail.Wake()
	return nil
}

func (s *Service) ensureResendAllowed(ctx context.Context, repo Repository, user User) error {
	since := domain.VerificationResendWindowStart(s.Clock.Now())
	sent, err := repo.CountEmailTokensSince(ctx, user.ID, domain.PurposeVerifyEmail, since)
	if err != nil {
		return fmt.Errorf("count verification emails: %w", err)
	}
	if !domain.CanResendVerification(sent) {
		return domain.RateLimitedError{RetryAfter: time.Hour}
	}
	return nil
}

func (s *Service) VerifyEmail(ctx context.Context, rawToken string) error {
	return s.Store.InTx(ctx, func(repo Repository) error {
		now := s.Clock.Now()
		userID, err := consumeEmailToken(ctx, repo, rawToken, domain.PurposeVerifyEmail, now)
		if err != nil {
			return err
		}
		if err := repo.MarkEmailVerified(ctx, userID, now); err != nil {
			return fmt.Errorf("mark email verified: %w", err)
		}
		return s.audit(ctx, repo, AuditEntry{ActorID: userID, Action: "EMAIL_VERIFIED"})
	})
}

func consumeEmailToken(ctx context.Context, repo Repository, raw string, purpose domain.EmailTokenPurpose, now time.Time) (uuid.UUID, error) {
	userID, err := repo.ConsumeEmailToken(ctx, domain.HashToken(raw), purpose, now)
	if errors.Is(err, domain.ErrNotFound) {
		return uuid.Nil, domain.ErrLinkInvalid
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("consume %s token: %w", purpose, err)
	}
	return userID, nil
}
