package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
)

type EmailChangeRequest struct {
	Principal Principal
	NewEmail  string
}

func (s *Service) RequestEmailChange(ctx context.Context, input EmailChangeRequest) (string, error) {
	newEmail := domain.NormalizeEmail(input.NewEmail)
	err := s.Store.InTx(ctx, func(repo Repository) error {
		user, err := s.admitEmailChange(ctx, repo, input.Principal, newEmail)
		if err != nil {
			return err
		}
		return s.sendEmailChange(ctx, repo, user, newEmail)
	})
	if err != nil {
		return "", err
	}
	s.Mail.Wake()
	return newEmail, nil
}

func (s *Service) admitEmailChange(ctx context.Context, repo Repository, principal Principal, newEmail string) (User, error) {
	user, err := loadChangeableUser(ctx, repo, principal.UserID)
	if err != nil {
		return User{}, err
	}
	if fields := domain.ValidateNewEmail(newEmail, user.Email); len(fields) > 0 {
		return User{}, domain.ValidationError{Fields: fields}
	}
	if err := s.EnsureStepUp(principal); err != nil {
		return User{}, err
	}
	if err := s.hitEmailChangeLimit(user.ID); err != nil {
		return User{}, err
	}
	return user, ensureEmailFree(ctx, repo, newEmail)
}

func (s *Service) hitEmailChangeLimit(userID uuid.UUID) error {
	key := userID.String()
	if err := ensureNotLimited(s.Limits.EmailChange, key); err != nil {
		return err
	}
	s.Limits.EmailChange.Hit(key)
	return nil
}

func ensureEmailFree(ctx context.Context, repo Repository, email string) error {
	_, err := repo.UserByEmail(ctx, email)
	if err == nil {
		return domain.ErrEmailTaken
	}
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	return fmt.Errorf("load user by email: %w", err)
}

func (s *Service) sendEmailChange(ctx context.Context, repo Repository, user User, newEmail string) error {
	token, raw := s.newEmailToken(user.ID, domain.PurposeChangeEmail)
	token.NewEmail = newEmail
	if err := saveEmailToken(ctx, repo, token); err != nil {
		return err
	}
	recipient := user
	recipient.Email = newEmail
	payload := map[string]string{"confirm_url": s.link(changeEmailPath + raw)}
	if err := s.enqueueEmail(ctx, repo, recipient, emailChangeEmail, payload); err != nil {
		return err
	}
	return s.audit(ctx, repo, AuditEntry{ActorID: user.ID, Action: "EMAIL_CHANGE_REQUESTED"})
}

func (s *Service) ConfirmEmailChange(ctx context.Context, rawToken string) (string, error) {
	var change EmailChange
	err := s.Store.InTx(ctx, func(repo Repository) error {
		var err error
		change, err = consumeEmailChange(ctx, repo, rawToken, s.Clock.Now())
		if err != nil {
			return err
		}
		return s.applyEmailChange(ctx, repo, change)
	})
	if err != nil {
		return "", err
	}
	s.Mail.Wake()
	return change.NewEmail, nil
}

func consumeEmailChange(ctx context.Context, repo Repository, raw string, now time.Time) (EmailChange, error) {
	change, err := repo.ConsumeEmailChangeToken(ctx, domain.HashToken(raw), now)
	if errors.Is(err, domain.ErrNotFound) {
		return EmailChange{}, domain.ErrLinkInvalid
	}
	if err != nil {
		return EmailChange{}, fmt.Errorf("consume change email token: %w", err)
	}
	return change, nil
}

func (s *Service) applyEmailChange(ctx context.Context, repo Repository, change EmailChange) error {
	user, err := repo.UserByID(ctx, change.UserID)
	if err != nil {
		return fmt.Errorf("load user: %w", err)
	}
	if err := repo.UpdateEmail(ctx, user.ID, change.NewEmail, s.Clock.Now()); err != nil {
		return err
	}
	payload := map[string]string{"new_email": change.NewEmail, "security_url": s.link(securitySettingsPath)}
	if err := s.enqueueEmail(ctx, repo, user, emailEmailChanged, payload); err != nil {
		return err
	}
	return s.audit(ctx, repo, AuditEntry{ActorID: user.ID, Action: "EMAIL_CHANGED"})
}
