package domain

import "time"

const (
	emailVerificationLifetime  = 24 * time.Hour
	passwordResetLifetime      = 30 * time.Minute
	verificationResendLimit    = 3
	verificationResendWindow   = time.Hour
	maxConsecutiveLoginFailure = 5
	loginLockDuration          = 15 * time.Minute
	accessTokenLifetime        = 15 * time.Minute
	refreshTokenLifetime       = 30 * 24 * time.Hour
	refreshReuseGrace          = 10 * time.Second
	stepUpLifetime             = 10 * time.Minute
	passkeyChallengeLifetime   = 5 * time.Minute
	maxActivePasskeys          = 10
	passkeyPromptAfterLogins   = 3
	passkeyPromptSnooze        = 30 * 24 * time.Hour
)

const EmailChangesPerHour = 3

type EmailTokenPurpose string

const (
	PurposeVerifyEmail   EmailTokenPurpose = "VERIFY"
	PurposeResetPassword EmailTokenPurpose = "RESET"
	PurposeChangeEmail   EmailTokenPurpose = "CHANGE_EMAIL"
)

func (p EmailTokenPurpose) Lifetime() time.Duration {
	if p == PurposeResetPassword {
		return passwordResetLifetime
	}
	return emailVerificationLifetime
}

func AccessExpiry(issuedAt time.Time) time.Time {
	return issuedAt.Add(accessTokenLifetime)
}

func RefreshExpiry(issuedAt time.Time) time.Time {
	return issuedAt.Add(refreshTokenLifetime)
}

func PasskeyChallengeExpiry(issuedAt time.Time) time.Time {
	return issuedAt.Add(passkeyChallengeLifetime)
}

func StepUpExpiry(confirmedAt time.Time) time.Time {
	return confirmedAt.Add(stepUpLifetime)
}

func PasskeyPromptSnoozeUntil(now time.Time) time.Time {
	return now.Add(passkeyPromptSnooze)
}

func VerificationResendWindowStart(now time.Time) time.Time {
	return now.Add(-verificationResendWindow)
}

func CanResendVerification(sentInWindow int64) bool {
	return sentInWindow < verificationResendLimit
}

func CanAddPasskey(activePasskeys int64) bool {
	return activePasskeys < maxActivePasskeys
}

func IsStepUpValid(until *time.Time, now time.Time) bool {
	return until != nil && now.Before(*until)
}

func IsRefreshReuseWithinGrace(rotatedAt, now time.Time) bool {
	return now.Sub(rotatedAt) <= refreshReuseGrace
}

type PasskeyPromptState struct {
	PasswordLogins int
	HasPasskey     bool
	SnoozedUntil   *time.Time
}

func ShouldPromptPasskey(state PasskeyPromptState, now time.Time) bool {
	if state.HasPasskey || state.PasswordLogins < passkeyPromptAfterLogins {
		return false
	}
	return state.SnoozedUntil == nil || !now.Before(*state.SnoozedUntil)
}
