//go:build integration

package usecase_test

import (
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/passkey/passkeytest"
)

type passkeyOwner struct {
	tokens        usecase.SessionTokens
	authenticator *passkeytest.Authenticator
}

func (h *harness) ownerWithPasskey() passkeyOwner {
	h.t.Helper()
	tokens := h.register("anton@contoh.id").Tokens
	principal := h.principal(tokens)
	if err := h.service.StepUpWithPassword(h.ctx, principal, testPassword, testIP); err != nil {
		h.t.Fatal(err)
	}
	principal = h.principal(tokens)
	ceremony, err := h.service.BeginPasskeyRegistration(h.ctx, principal)
	if err != nil {
		h.t.Fatal(err)
	}
	authenticator := passkeytest.New(h.t, testRPID, testOrigin)
	response := authenticator.Create(ceremony.Challenge, principal.UserID[:])
	err = h.service.FinishPasskeyRegistration(h.ctx, usecase.PasskeyRegistration{Principal: principal, Name: "HP Android Anton", Response: response})
	if err != nil {
		h.t.Fatal(err)
	}
	return passkeyOwner{tokens: tokens, authenticator: authenticator}
}

func (h *harness) passkeyLogin(authenticator *passkeytest.Authenticator) ([]byte, error) {
	h.t.Helper()
	ceremony, err := h.service.BeginPasskeyLogin(h.ctx, testIP)
	if err != nil {
		h.t.Fatal(err)
	}
	response := authenticator.Get(ceremony.Challenge)
	_, err = h.service.FinishPasskeyLogin(h.ctx, usecase.PasskeyLoginInput{Response: response, ClientIP: testIP, UserAgent: browserUA})
	return response, err
}

func TestBR_AUTH_14_AddingPasskeyNeedsStepUp(t *testing.T) {
	h := newHarness(t)
	tokens := h.register("anton@contoh.id").Tokens
	_, err := h.service.BeginPasskeyRegistration(h.ctx, h.principal(tokens))
	expectError(t, err, domain.ErrStepUpRequired)
}

func TestFR_AUTH_17_PasskeyAddedAndAnnounced(t *testing.T) {
	h := newHarness(t)
	owner := h.ownerWithPasskey()
	passkeys, err := h.service.ListPasskeys(h.ctx, h.principal(owner.tokens))
	if err != nil || len(passkeys) != 1 || passkeys[0].Name != "HP Android Anton" || !passkeys[0].BackupEligible {
		t.Fatalf("unexpected passkeys %+v %v", passkeys, err)
	}
	if h.countTemplate("anton@contoh.id", "passkey_added") != 1 {
		t.Fatal("want passkey added email")
	}
}

func TestFR_AUTH_18_LoginWithPasskeyWithoutPassword(t *testing.T) {
	h := newHarness(t)
	owner := h.ownerWithPasskey()
	owner.authenticator.Counter = 1
	if _, err := h.passkeyLogin(owner.authenticator); err != nil {
		t.Fatal(err)
	}
	if h.countTemplate("anton@contoh.id", "new_device") != 1 {
		t.Fatal("want new device email for passkey login from new device")
	}
}

func TestEC_116_PasskeyChallengeUsedTwiceRejected(t *testing.T) {
	h := newHarness(t)
	owner := h.ownerWithPasskey()
	response, err := h.passkeyLogin(owner.authenticator)
	if err != nil {
		t.Fatal(err)
	}
	_, err = h.service.FinishPasskeyLogin(h.ctx, usecase.PasskeyLoginInput{Response: response, ClientIP: testIP})
	expectError(t, err, domain.ErrPasskeyFailed)
}

func TestBR_AUTH_10_PasskeyChallengeExpiresAfter5Minutes(t *testing.T) {
	h := newHarness(t)
	owner := h.ownerWithPasskey()
	ceremony, err := h.service.BeginPasskeyLogin(h.ctx, testIP)
	if err != nil {
		t.Fatal(err)
	}
	h.clock.Advance(5 * time.Minute)
	_, err = h.service.FinishPasskeyLogin(h.ctx, usecase.PasskeyLoginInput{Response: owner.authenticator.Get(ceremony.Challenge), ClientIP: testIP})
	expectError(t, err, domain.ErrPasskeyFailed)
}

func TestEC_114_CounterNotIncreasingSuspendsPasskey(t *testing.T) {
	h := newHarness(t)
	owner := h.ownerWithPasskey()
	owner.authenticator.Counter = 5
	if _, err := h.passkeyLogin(owner.authenticator); err != nil {
		t.Fatal(err)
	}
	_, err := h.passkeyLogin(owner.authenticator)
	expectError(t, err, domain.ErrPasskeyCloned)
	passkeys, err := h.service.ListPasskeys(h.ctx, h.principal(owner.tokens))
	if err != nil || !passkeys[0].IsSuspended() {
		t.Fatalf("want suspended passkey, got %+v %v", passkeys, err)
	}
	if h.countTemplate("anton@contoh.id", "passkey_suspended") != 1 {
		t.Fatal("want suspension email")
	}
	owner.authenticator.Counter = 9
	_, err = h.passkeyLogin(owner.authenticator)
	expectError(t, err, domain.ErrPasskeyCloned)
}

func TestBR_AUTH_13_StepUpWithPasskey(t *testing.T) {
	h := newHarness(t)
	owner := h.ownerWithPasskey()
	h.clock.Advance(11 * time.Minute)
	principal := h.principal(owner.tokens)
	expectError(t, h.service.EnsureStepUp(principal), domain.ErrStepUpRequired)
	ceremony, err := h.service.BeginPasskeyStepUp(h.ctx, principal)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.service.FinishPasskeyStepUp(h.ctx, principal, owner.authenticator.Get(ceremony.Challenge)); err != nil {
		t.Fatal(err)
	}
	if err := h.service.EnsureStepUp(h.principal(owner.tokens)); err != nil {
		t.Fatal(err)
	}
}

func TestBR_AUTH_13_PasskeyStepUpRequiresUserVerification(t *testing.T) {
	h := newHarness(t)
	owner := h.ownerWithPasskey()
	principal := h.principal(owner.tokens)
	ceremony, err := h.service.BeginPasskeyStepUp(h.ctx, principal)
	if err != nil {
		t.Fatal(err)
	}
	owner.authenticator.Flags &^= passkeytest.FlagUserVerified
	expectError(t, h.service.FinishPasskeyStepUp(h.ctx, principal, owner.authenticator.Get(ceremony.Challenge)), domain.ErrPasskeyFailed)
}

func TestEC_115_DeletingLastPasskeyFallsBackToPassword(t *testing.T) {
	h := newHarness(t)
	owner := h.ownerWithPasskey()
	principal := h.principal(owner.tokens)
	passkeys, err := h.service.ListPasskeys(h.ctx, principal)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.service.DeletePasskey(h.ctx, principal, passkeys[0].ID); err != nil {
		t.Fatal(err)
	}
	_, err = h.service.BeginPasskeyStepUp(h.ctx, principal)
	expectError(t, err, domain.ErrPasskeyFailed)
	if err := h.service.StepUpWithPassword(h.ctx, principal, testPassword, testIP); err != nil {
		t.Fatal(err)
	}
	if h.countTemplate("anton@contoh.id", "passkey_removed") != 1 {
		t.Fatal("want passkey removed email")
	}
}

func TestBR_AUTHZ_02_OtherUsersPasskeyIsNotFound(t *testing.T) {
	h := newHarness(t)
	owner := h.ownerWithPasskey()
	passkeys, err := h.service.ListPasskeys(h.ctx, h.principal(owner.tokens))
	if err != nil {
		t.Fatal(err)
	}
	intruder := h.register("budi@contoh.id").Tokens
	if err := h.service.StepUpWithPassword(h.ctx, h.principal(intruder), testPassword, testIP); err != nil {
		t.Fatal(err)
	}
	expectError(t, h.service.DeletePasskey(h.ctx, h.principal(intruder), passkeys[0].ID), domain.ErrNotFound)
	expectError(t, h.service.RenamePasskey(h.ctx, h.principal(intruder), passkeys[0].ID, "Curian"), domain.ErrNotFound)
}
