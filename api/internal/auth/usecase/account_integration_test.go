//go:build integration

package usecase_test

import (
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
)

func TestFR_AUTH_01_RegisterOpensUnverifiedSessionAndQueuesVerification(t *testing.T) {
	h := newHarness(t)
	result := h.register("Anton@Contoh.id")
	if h.principal(result.Tokens).IsVerified {
		t.Fatal("want unverified principal")
	}
	if h.countTemplate("anton@contoh.id", "verify_email") != 1 || result.DeviceID == "" {
		t.Fatal("want one verification email and a device id")
	}
}

func TestFR_AUTH_01_DuplicateEmailRejected(t *testing.T) {
	h := newHarness(t)
	h.register("anton@contoh.id")
	_, err := h.service.Register(h.ctx, usecase.RegisterInput{
		Registration: domain.Registration{FullName: "Anton", Email: "ANTON@contoh.id", Password: testPassword, WhatsApp: "081234567890", AcceptsTerms: true},
		CaptchaToken: "token", ClientIP: testIP,
	})
	expectError(t, err, domain.ErrEmailTaken)
}

func TestBR_AUTH_03_CaptchaFailureRejectsLogin(t *testing.T) {
	h := newHarness(t)
	h.register("anton@contoh.id")
	h.captcha.isFailing = true
	_, err := h.login("anton@contoh.id", testPassword, "")
	expectError(t, err, domain.ErrCaptchaFailed)
}

func TestFR_AUTH_02_VerificationLinkIsSingleUse(t *testing.T) {
	h := newHarness(t)
	result := h.register("anton@contoh.id")
	token := h.latestLinkToken("anton@contoh.id", "verify_email", "verify_url")
	if err := h.service.VerifyEmail(h.ctx, token); err != nil {
		t.Fatal(err)
	}
	if !h.principal(result.Tokens).IsVerified {
		t.Fatal("want verified principal")
	}
	expectError(t, h.service.VerifyEmail(h.ctx, token), domain.ErrLinkInvalid)
}

func TestFR_AUTH_02_VerificationLinkExpiresAfter24Hours(t *testing.T) {
	h := newHarness(t)
	h.register("anton@contoh.id")
	token := h.latestLinkToken("anton@contoh.id", "verify_email", "verify_url")
	h.clock.Advance(24 * time.Hour)
	expectError(t, h.service.VerifyEmail(h.ctx, token), domain.ErrLinkInvalid)
}

func TestFR_AUTH_02_ResendLimitedTo3PerHour(t *testing.T) {
	h := newHarness(t)
	principal := h.principal(h.register("anton@contoh.id").Tokens)
	first := h.latestLinkToken("anton@contoh.id", "verify_email", "verify_url")
	resend := usecase.ResendInput{Principal: principal, CaptchaToken: "token", ClientIP: testIP}
	for range 2 {
		if err := h.service.ResendVerification(h.ctx, resend); err != nil {
			t.Fatal(err)
		}
	}
	expectRateLimited(t, h.service.ResendVerification(h.ctx, resend))
	expectError(t, h.service.VerifyEmail(h.ctx, first), domain.ErrLinkInvalid)
}

func TestBR_AUTH_01_FiveFailuresLockAccountFor15Minutes(t *testing.T) {
	h := newHarness(t)
	h.register("anton@contoh.id")
	for range 5 {
		_, err := h.login("anton@contoh.id", "kata-sandi-keliru", "")
		expectError(t, err, domain.ErrInvalidCredentials)
	}
	_, err := h.login("anton@contoh.id", testPassword, "")
	expectRateLimited(t, err)
	h.clock.Advance(15 * time.Minute)
	if _, err := h.login("anton@contoh.id", testPassword, ""); err != nil {
		t.Fatal(err)
	}
}

func TestBR_AUTH_01_UnknownEmailGetsSameError(t *testing.T) {
	h := newHarness(t)
	_, err := h.login("tidak-ada@contoh.id", testPassword, "")
	expectError(t, err, domain.ErrInvalidCredentials)
}

func TestFR_AUTH_10_NewDeviceEmailOnlyForUnknownDevice(t *testing.T) {
	h := newHarness(t)
	registered := h.register("anton@contoh.id")
	if _, err := h.login("anton@contoh.id", testPassword, registered.DeviceID); err != nil {
		t.Fatal(err)
	}
	if h.countTemplate("anton@contoh.id", "new_device") != 0 {
		t.Fatal("want no email for known device")
	}
	if _, err := h.login("anton@contoh.id", testPassword, ""); err != nil {
		t.Fatal(err)
	}
	if h.countTemplate("anton@contoh.id", "new_device") != 1 {
		t.Fatal("want email for new device")
	}
}

func TestNFR_06_RefreshRotatesAndReuseRevokesFamily(t *testing.T) {
	h := newHarness(t)
	original := h.register("anton@contoh.id").Tokens
	rotated, err := h.service.Refresh(h.ctx, original.Refresh)
	if err != nil {
		t.Fatal(err)
	}
	_, err = h.service.Authenticate(h.ctx, original.Access)
	expectError(t, err, domain.ErrSessionExpired)
	h.clock.Advance(11 * time.Second)
	_, err = h.service.Refresh(h.ctx, original.Refresh)
	expectError(t, err, domain.ErrSessionExpired)
	_, err = h.service.Authenticate(h.ctx, rotated.Access)
	expectError(t, err, domain.ErrSessionExpired)
}

func TestNFR_06_ConcurrentRefreshWithinGraceKeepsSession(t *testing.T) {
	h := newHarness(t)
	original := h.register("anton@contoh.id").Tokens
	first, err := h.service.Refresh(h.ctx, original.Refresh)
	if err != nil {
		t.Fatal(err)
	}
	h.clock.Advance(2 * time.Second)
	second, err := h.service.Refresh(h.ctx, original.Refresh)
	if err != nil {
		t.Fatalf("concurrent refresh within grace must not log out: %v", err)
	}
	for _, tokens := range []usecase.SessionTokens{first, second} {
		if _, err := h.service.Authenticate(h.ctx, tokens.Access); err != nil {
			t.Fatalf("session after concurrent refresh: %v", err)
		}
	}
}

func TestNFR_06_AccessTokenExpiresAfter15Minutes(t *testing.T) {
	h := newHarness(t)
	tokens := h.register("anton@contoh.id").Tokens
	h.clock.Advance(15 * time.Minute)
	_, err := h.service.Authenticate(h.ctx, tokens.Access)
	expectError(t, err, domain.ErrSessionExpired)
	if _, err := h.service.Refresh(h.ctx, tokens.Refresh); err != nil {
		t.Fatal(err)
	}
}

func TestFR_AUTH_05_LogoutEverywhereEndsAllSessions(t *testing.T) {
	h := newHarness(t)
	first := h.register("anton@contoh.id").Tokens
	second, err := h.login("anton@contoh.id", testPassword, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := h.service.LogoutEverywhere(h.ctx, h.principal(second.Tokens)); err != nil {
		t.Fatal(err)
	}
	for _, tokens := range []usecase.SessionTokens{first, second.Tokens} {
		_, err := h.service.Authenticate(h.ctx, tokens.Access)
		expectError(t, err, domain.ErrSessionExpired)
	}
}

func TestBR_AUTH_08_ResetPasswordEndsSessionsAndNotifies(t *testing.T) {
	h := newHarness(t)
	session := h.register("anton@contoh.id").Tokens
	request := usecase.PasswordResetRequest{Email: "anton@contoh.id", CaptchaToken: "token", ClientIP: testIP}
	if err := h.service.RequestPasswordReset(h.ctx, request); err != nil {
		t.Fatal(err)
	}
	token := h.latestLinkToken("anton@contoh.id", "reset_password", "reset_url")
	if err := h.service.ResetPassword(h.ctx, token, "roti-keju-sore-2026"); err != nil {
		t.Fatal(err)
	}
	_, err := h.service.Authenticate(h.ctx, session.Access)
	expectError(t, err, domain.ErrSessionExpired)
	if h.countTemplate("anton@contoh.id", "password_changed") != 1 {
		t.Fatal("want password changed email")
	}
	if _, err := h.login("anton@contoh.id", "roti-keju-sore-2026", ""); err != nil {
		t.Fatal(err)
	}
	expectError(t, h.service.ResetPassword(h.ctx, token, "roti-keju-sore-2027"), domain.ErrLinkInvalid)
}

func TestFR_AUTH_04_ResetLinkExpiresAfter30MinutesAndUnknownEmailIsSilent(t *testing.T) {
	h := newHarness(t)
	h.register("anton@contoh.id")
	if err := h.service.RequestPasswordReset(h.ctx, usecase.PasswordResetRequest{Email: "lain@contoh.id", CaptchaToken: "t", ClientIP: testIP}); err != nil {
		t.Fatalf("want silent success for unknown email, got %v", err)
	}
	if err := h.service.RequestPasswordReset(h.ctx, usecase.PasswordResetRequest{Email: "anton@contoh.id", CaptchaToken: "t", ClientIP: testIP}); err != nil {
		t.Fatal(err)
	}
	token := h.latestLinkToken("anton@contoh.id", "reset_password", "reset_url")
	h.clock.Advance(30 * time.Minute)
	expectError(t, h.service.ResetPassword(h.ctx, token, "roti-keju-sore-2026"), domain.ErrLinkInvalid)
}

func TestEC_04_StepUpExpiresAfter10Minutes(t *testing.T) {
	h := newHarness(t)
	tokens := h.register("anton@contoh.id").Tokens
	expectError(t, h.service.EnsureStepUp(h.principal(tokens)), domain.ErrStepUpRequired)
	if err := h.service.StepUpWithPassword(h.ctx, h.principal(tokens), testPassword, testIP); err != nil {
		t.Fatal(err)
	}
	if err := h.service.EnsureStepUp(h.principal(tokens)); err != nil {
		t.Fatal(err)
	}
	h.clock.Advance(11 * time.Minute)
	expectError(t, h.service.EnsureStepUp(h.principal(tokens)), domain.ErrStepUpRequired)
}

func TestFR_AUTH_09_StepUpRejectsWrongPassword(t *testing.T) {
	h := newHarness(t)
	tokens := h.register("anton@contoh.id").Tokens
	err := h.service.StepUpWithPassword(h.ctx, h.principal(tokens), "kata-sandi-keliru", testIP)
	expectError(t, err, domain.ErrWrongPassword)
}

func TestFR_AUTH_21_PasskeyPromptAfterThirdPasswordLogin(t *testing.T) {
	h := newHarness(t)
	h.register("anton@contoh.id")
	var last usecase.LoginResult
	for range 3 {
		var err error
		if last, err = h.login("anton@contoh.id", testPassword, ""); err != nil {
			t.Fatal(err)
		}
	}
	profile, err := h.service.CurrentUser(h.ctx, h.principal(last.Tokens))
	if err != nil || !profile.ShouldPromptPasskey {
		t.Fatalf("want prompt, got %+v %v", profile, err)
	}
	if err := h.service.SnoozePasskeyPrompt(h.ctx, h.principal(last.Tokens)); err != nil {
		t.Fatal(err)
	}
	profile, err = h.service.CurrentUser(h.ctx, h.principal(last.Tokens))
	if err != nil || profile.ShouldPromptPasskey {
		t.Fatalf("want prompt snoozed, got %+v %v", profile, err)
	}
}
