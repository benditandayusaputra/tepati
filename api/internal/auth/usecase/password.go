package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
)

type PasswordResetRequest struct {
	Email        string
	CaptchaToken string
	ClientIP     string
}

func (s *Service) RequestPasswordReset(ctx context.Context, input PasswordResetRequest) error {
	if err := ensureNotLimited(s.Limits.PasswordReset, input.ClientIP); err != nil {
		return err
	}
	if err := s.verifyCaptcha(ctx, input.CaptchaToken, input.ClientIP); err != nil {
		return err
	}
	s.Limits.PasswordReset.Hit(input.ClientIP)
	err := s.Store.InTx(ctx, func(repo Repository) error {
		user, err := repo.UserByEmail(ctx, domain.NormalizeEmail(input.Email))
		if errors.Is(err, domain.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("load user by email: %w", err)
		}
		return s.sendPasswordReset(ctx, repo, user)
	})
	if err != nil {
		return err
	}
	s.Mail.Wake()
	return nil
}

func (s *Service) sendPasswordReset(ctx context.Context, repo Repository, user User) error {
	raw, err := s.issueEmailToken(ctx, repo, user, domain.PurposeResetPassword)
	if err != nil {
		return err
	}
	passkeys, err := repo.PasskeysOf(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("load passkeys: %w", err)
	}
	return s.enqueueEmail(ctx, repo, user, emailResetPassword, map[string]string{
		"reset_url":    s.link(resetPasswordPath + raw),
		"passkeys":     passkeyNames(passkeys),
		"security_url": s.link(securitySettingsPath),
	})
}

func passkeyNames(passkeys []PasskeyRecord) string {
	names := make([]string, 0, len(passkeys))
	for _, passkey := range passkeys {
		if !passkey.IsSuspended() {
			names = append(names, passkey.Name)
		}
	}
	return strings.Join(names, ", ")
}

func (s *Service) ResetPassword(ctx context.Context, rawToken, newPassword string) error {
	err := s.Store.InTx(ctx, func(repo Repository) error {
		now := s.Clock.Now()
		userID, err := consumeEmailToken(ctx, repo, rawToken, domain.PurposeResetPassword, now)
		if err != nil {
			return err
		}
		user, err := repo.UserByID(ctx, userID)
		if err != nil {
			return fmt.Errorf("load user: %w", err)
		}
		if fields := domain.ValidatePassword(newPassword, user.Email); len(fields) > 0 {
			return domain.ValidationError{Fields: fields}
		}
		return s.replacePassword(ctx, repo, passwordReplacement{user: user, newPassword: newPassword, auditAction: "PASSWORD_RESET"})
	})
	if err != nil {
		return err
	}
	s.Mail.Wake()
	return nil
}

type passwordReplacement struct {
	user        User
	newPassword string
	auditAction string
}

func (s *Service) replacePassword(ctx context.Context, repo Repository, replacement passwordReplacement) error {
	now := s.Clock.Now()
	user := replacement.user
	if err := repo.UpdatePasswordHash(ctx, user.ID, s.Hasher.Hash(replacement.newPassword), now); err != nil {
		return fmt.Errorf("update password hash: %w", err)
	}
	if err := repo.SaveLoginFailures(ctx, user.ID, domain.LoginFailures{}, now); err != nil {
		return fmt.Errorf("clear login failures: %w", err)
	}
	if err := s.endAllSessions(ctx, repo, user.ID); err != nil {
		return err
	}
	if err := s.enqueueEmail(ctx, repo, user, emailPasswordChanged, map[string]string{"security_url": s.link(securitySettingsPath)}); err != nil {
		return err
	}
	return s.audit(ctx, repo, AuditEntry{ActorID: user.ID, Action: replacement.auditAction})
}
