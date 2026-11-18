package domain

import (
	"crypto/sha256"
	"errors"
	"time"
)

var (
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrWrongPassword        = errors.New("wrong password")
	ErrEmailTaken           = errors.New("email already registered")
	ErrLinkInvalid          = errors.New("email link invalid or expired")
	ErrCaptchaFailed        = errors.New("captcha failed")
	ErrSessionExpired       = errors.New("session expired")
	ErrStepUpRequired       = errors.New("step-up required")
	ErrEmailNotVerified     = errors.New("email not verified")
	ErrAlreadyVerified      = errors.New("email already verified")
	ErrPasskeyLimitReached  = errors.New("passkey limit reached")
	ErrPasskeyCloned        = errors.New("passkey counter regressed")
	ErrPasskeyFailed        = errors.New("passkey ceremony failed")
	ErrNotFound             = errors.New("not found")
	ErrDemoAccountProtected = errors.New("demo account credentials are shared")
	ErrAddressLimitReached  = errors.New("delivery address limit reached")
)

type RateLimitedError struct {
	RetryAfter time.Duration
}

func (e RateLimitedError) Error() string {
	return "rate limited"
}

type ValidationError struct {
	Fields []FieldError
}

func (e ValidationError) Error() string {
	return "validation failed"
}

func HashToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}
