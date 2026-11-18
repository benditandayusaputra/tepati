package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
)

type ProfileUpdate struct {
	Principal Principal
	FullName  string
	WhatsApp  string
}

type PasswordChangeInput struct {
	Principal         Principal
	CurrentPassword   string
	NewPassword       string
	NewPasswordRepeat string
	ClientIP          string
	UserAgent         string
}

func (s *Service) UpdateProfile(ctx context.Context, input ProfileUpdate) error {
	profile := domain.AccountProfile{FullName: input.FullName, WhatsApp: input.WhatsApp}
	if fields := domain.ValidateProfile(profile); len(fields) > 0 {
		return domain.ValidationError{Fields: fields}
	}
	normalized := domain.AccountProfile{
		FullName: domain.NormalizeName(profile.FullName), WhatsApp: domain.NormalizeWhatsApp(profile.WhatsApp),
	}
	userID := input.Principal.UserID
	return s.Store.InTx(ctx, func(repo Repository) error {
		if err := repo.UpdateProfile(ctx, userID, normalized, s.Clock.Now()); err != nil {
			return fmt.Errorf("update profile: %w", err)
		}
		return s.audit(ctx, repo, AuditEntry{ActorID: userID, Action: "PROFILE_UPDATED"})
	})
}

func (s *Service) SetAvatar(ctx context.Context, principal Principal, fileID *uuid.UUID) error {
	return s.Store.InTx(ctx, func(repo Repository) error {
		if fileID != nil {
			if err := ensureOwnAvatar(ctx, repo, principal.UserID, *fileID); err != nil {
				return err
			}
		}
		if err := repo.SetAvatar(ctx, principal.UserID, fileID, s.Clock.Now()); err != nil {
			return fmt.Errorf("set avatar: %w", err)
		}
		return nil
	})
}

func ensureOwnAvatar(ctx context.Context, repo Repository, userID, fileID uuid.UUID) error {
	purpose, err := repo.OwnFilePurpose(ctx, userID, fileID)
	if errors.Is(err, domain.ErrNotFound) || (err == nil && purpose != string(filesdomain.PurposeAvatar)) {
		return domain.ValidationError{Fields: []domain.FieldError{{Field: "file_id", Code: domain.CodeFilePurpose}}}
	}
	if err != nil {
		return fmt.Errorf("load avatar file: %w", err)
	}
	return nil
}

func (s *Service) ChangePassword(ctx context.Context, input PasswordChangeInput) (SessionTokens, error) {
	if err := ensureNotLimited(s.Limits.LoginFailuresByIP, input.ClientIP); err != nil {
		return SessionTokens{}, err
	}
	user, err := loadChangeableUser(ctx, s.Store.Reader(), input.Principal.UserID)
	if err != nil {
		return SessionTokens{}, err
	}
	if err := s.checkPasswordChange(user, input); err != nil {
		return SessionTokens{}, err
	}
	var tokens SessionTokens
	err = s.Store.InTx(ctx, func(repo Repository) error {
		replacement := passwordReplacement{user: user, newPassword: input.NewPassword, auditAction: "PASSWORD_CHANGED"}
		if err := s.replacePassword(ctx, repo, replacement); err != nil {
			return err
		}
		var sessionErr error
		tokens, sessionErr = s.startSession(ctx, repo, user.ID, input.UserAgent)
		return sessionErr
	})
	if err != nil {
		return SessionTokens{}, err
	}
	s.Mail.Wake()
	return tokens, nil
}

func (s *Service) checkPasswordChange(user User, input PasswordChangeInput) error {
	fields := domain.ValidatePasswordChange(domain.PasswordChange{
		NewPassword: input.NewPassword, Repeat: input.NewPasswordRepeat, Email: user.Email,
	})
	isMatch, _, err := s.Hasher.Verify(input.CurrentPassword, user.PasswordHash)
	if err != nil {
		return fmt.Errorf("verify current password: %w", err)
	}
	if !isMatch {
		s.Limits.LoginFailuresByIP.Hit(input.ClientIP)
		fields = append([]domain.FieldError{domain.WrongCurrentPassword()}, fields...)
	}
	if len(fields) > 0 {
		return domain.ValidationError{Fields: fields}
	}
	return nil
}

func loadChangeableUser(ctx context.Context, repo Repository, userID uuid.UUID) (User, error) {
	user, err := repo.UserByID(ctx, userID)
	if err != nil {
		return User{}, fmt.Errorf("load user: %w", err)
	}
	if user.IsDemo {
		return User{}, domain.ErrDemoAccountProtected
	}
	return user, nil
}
