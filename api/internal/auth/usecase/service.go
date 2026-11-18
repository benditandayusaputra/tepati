package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
)

const (
	emailVerify          = "verify_email"
	emailResetPassword   = "reset_password"
	emailPasswordChanged = "password_changed"
	emailNewDevice       = "new_device"
	emailPasskeyAdded    = "passkey_added"
	emailPasskeyRemoved  = "passkey_removed"
	emailPasskeySuspend  = "passkey_suspended"
	emailChangeEmail     = "change_email"
	emailEmailChanged    = "email_changed"
)

const (
	securitySettingsPath = "/app/pengaturan/keamanan"
	verifyEmailPath      = "/verifikasi/"
	resetPasswordPath    = "/atur-sandi/"
	changeEmailPath      = "/ganti-email/"
)

type Limits struct {
	LoginFailuresByIP RateLimiter
	Registration      RateLimiter
	PasswordReset     RateLimiter
	PasskeyLogin      RateLimiter
	EmailChange       RateLimiter
}

type Dependencies struct {
	Store      Store
	Clock      Clock
	IDs        IDGenerator
	Tokens     TokenSource
	Hasher     PasswordHasher
	Captcha    CaptchaVerifier
	Registrar  PasskeyRegistrar
	Verifier   PasskeyVerifier
	Mail       MailWaker
	Limits     Limits
	AppBaseURL string
}

type Service struct {
	Dependencies
}

func NewService(deps Dependencies) *Service {
	return &Service{Dependencies: deps}
}

type LoginResult struct {
	Tokens   SessionTokens
	DeviceID string
}

func (s *Service) startSession(ctx context.Context, repo Repository, userID uuid.UUID, userAgent string) (SessionTokens, error) {
	return s.issueSession(ctx, repo, NewSession{
		UserID:      userID,
		FamilyID:    s.IDs.NewID(),
		DeviceLabel: domain.DeviceLabel(userAgent),
	})
}

func (s *Service) issueSession(ctx context.Context, repo Repository, session NewSession) (SessionTokens, error) {
	now := s.Clock.Now()
	tokens := SessionTokens{
		Access:           s.Tokens.NewToken(),
		Refresh:          s.Tokens.NewToken(),
		AccessExpiresAt:  domain.AccessExpiry(now),
		RefreshExpiresAt: domain.RefreshExpiry(now),
	}
	session.ID = s.IDs.NewID()
	session.AccessHash = domain.HashToken(tokens.Access)
	session.RefreshHash = domain.HashToken(tokens.Refresh)
	session.AccessExpiresAt = tokens.AccessExpiresAt
	session.ExpiresAt = tokens.RefreshExpiresAt
	session.At = now
	if err := repo.CreateSession(ctx, session); err != nil {
		return SessionTokens{}, fmt.Errorf("create session: %w", err)
	}
	return tokens, nil
}

func (s *Service) enqueueEmail(ctx context.Context, repo Repository, user User, template string, payload map[string]string) error {
	payload["full_name"] = user.FullName
	email := OutgoingEmail{ID: s.IDs.NewID(), UserID: user.ID, To: user.Email, Template: template, Payload: payload, At: s.Clock.Now()}
	if err := repo.EnqueueEmail(ctx, email); err != nil {
		return fmt.Errorf("enqueue %s email: %w", template, err)
	}
	return nil
}

func (s *Service) audit(ctx context.Context, repo Repository, entry AuditEntry) error {
	entry.ID = s.IDs.NewID()
	entry.At = s.Clock.Now()
	if entry.EntityType == "" {
		entry.EntityType = "user"
		entry.EntityID = entry.ActorID
	}
	if err := repo.RecordAudit(ctx, entry); err != nil {
		return fmt.Errorf("record audit %s: %w", entry.Action, err)
	}
	return nil
}

type rememberedDevice struct {
	id    string
	isNew bool
}

func (s *Service) rememberDevice(ctx context.Context, repo Repository, userID uuid.UUID, deviceID string) (rememberedDevice, error) {
	if deviceID == "" {
		deviceID = s.Tokens.NewToken()
	}
	device := KnownDevice{ID: s.IDs.NewID(), UserID: userID, FingerprintHash: domain.HashToken(deviceID), At: s.Clock.Now()}
	isNew, err := repo.RememberDevice(ctx, device)
	if err != nil {
		return rememberedDevice{}, fmt.Errorf("remember device: %w", err)
	}
	return rememberedDevice{id: deviceID, isNew: isNew}, nil
}

func (s *Service) notifyNewDevice(ctx context.Context, repo Repository, user User, isNew bool) error {
	if !isNew {
		return nil
	}
	return s.enqueueEmail(ctx, repo, user, emailNewDevice, map[string]string{"security_url": s.link(securitySettingsPath)})
}

func (s *Service) link(path string) string {
	return s.AppBaseURL + path
}

func (s *Service) verifyCaptcha(ctx context.Context, token, clientIP string) error {
	if err := s.Captcha.Verify(ctx, token, clientIP); err != nil {
		return domain.ErrCaptchaFailed
	}
	return nil
}

func ensureNotLimited(limiter RateLimiter, key string) error {
	if wait := limiter.RetryAfter(key); wait > 0 {
		return domain.RateLimitedError{RetryAfter: wait}
	}
	return nil
}
