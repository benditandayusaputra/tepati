package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
)

func (s *Service) Refresh(ctx context.Context, refreshToken string) (SessionTokens, error) {
	if refreshToken == "" {
		return SessionTokens{}, domain.ErrSessionExpired
	}
	var tokens SessionTokens
	var isRejected bool
	err := s.Store.InTx(ctx, func(repo Repository) error {
		var err error
		tokens, isRejected, err = s.rotate(ctx, repo, domain.HashToken(refreshToken))
		return err
	})
	if err != nil {
		return SessionTokens{}, err
	}
	if isRejected {
		return SessionTokens{}, domain.ErrSessionExpired
	}
	return tokens, nil
}

func (s *Service) rotate(ctx context.Context, repo Repository, refreshHash []byte) (SessionTokens, bool, error) {
	session, err := repo.SessionByRefreshForUpdate(ctx, refreshHash)
	if errors.Is(err, domain.ErrNotFound) {
		return SessionTokens{}, true, nil
	}
	if err != nil {
		return SessionTokens{}, false, fmt.Errorf("load session by refresh token: %w", err)
	}
	now := s.Clock.Now()
	if session.RotatedAt != nil && !domain.IsRefreshReuseWithinGrace(*session.RotatedAt, now) {
		return SessionTokens{}, true, s.revokeReusedFamily(ctx, repo, session)
	}
	if session.RevokedAt != nil || !now.Before(session.ExpiresAt) {
		return SessionTokens{}, true, nil
	}
	if session.RotatedAt == nil {
		if err := repo.MarkSessionRotated(ctx, session.ID, now); err != nil {
			return SessionTokens{}, false, fmt.Errorf("mark session rotated: %w", err)
		}
	}
	tokens, err := s.issueSession(ctx, repo, NewSession{
		UserID: session.UserID, FamilyID: session.FamilyID, DeviceLabel: session.DeviceLabel,
		StepUpUntil: session.StepUpUntil, StepUpMethod: session.StepUpMethod,
	})
	return tokens, false, err
}

func (s *Service) revokeReusedFamily(ctx context.Context, repo Repository, session SessionRecord) error {
	now := s.Clock.Now()
	if err := repo.RevokeSessionFamily(ctx, session.FamilyID, now); err != nil {
		return fmt.Errorf("revoke reused session family: %w", err)
	}
	return s.audit(ctx, repo, AuditEntry{ActorID: session.UserID, Action: "REFRESH_TOKEN_REUSED"})
}

type Profile struct {
	FullName            string
	Email               string
	WhatsApp            string
	AvatarFileID        *uuid.UUID
	IsVerified          bool
	IsDemo              bool
	ShouldPromptPasskey bool
	StepUpUntil         *time.Time
}

func (s *Service) CurrentUser(ctx context.Context, principal Principal) (Profile, error) {
	reader := s.Store.Reader()
	user, err := reader.UserByID(ctx, principal.UserID)
	if err != nil {
		return Profile{}, fmt.Errorf("load current user: %w", err)
	}
	passkeys, err := reader.PasskeysOf(ctx, principal.UserID)
	if err != nil {
		return Profile{}, fmt.Errorf("load passkeys: %w", err)
	}
	prompt := domain.PasskeyPromptState{
		PasswordLogins: user.PasswordLogins, HasPasskey: len(passkeys) > 0, SnoozedUntil: user.PasskeyPromptSnoozedUntil,
	}
	return Profile{
		FullName:            user.FullName,
		Email:               user.Email,
		WhatsApp:            user.WhatsApp,
		AvatarFileID:        user.AvatarFileID,
		IsVerified:          user.IsVerified(),
		IsDemo:              user.IsDemo,
		ShouldPromptPasskey: domain.ShouldPromptPasskey(prompt, s.Clock.Now()),
		StepUpUntil:         principal.StepUpUntil,
	}, nil
}

func (s *Service) SnoozePasskeyPrompt(ctx context.Context, principal Principal) error {
	return s.Store.InTx(ctx, func(repo Repository) error {
		now := s.Clock.Now()
		if err := repo.SnoozePasskeyPrompt(ctx, principal.UserID, domain.PasskeyPromptSnoozeUntil(now), now); err != nil {
			return fmt.Errorf("snooze passkey prompt: %w", err)
		}
		return nil
	})
}
