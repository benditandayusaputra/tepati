//go:build integration

package usecase_test

import (
	"strings"
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
)

const (
	oldEmail = "anton@contoh.id"
	newEmail = "anton.baru@contoh.id"
)

func (h *harness) stepUp(tokens usecase.SessionTokens) usecase.Principal {
	h.t.Helper()
	if err := h.service.StepUpWithPassword(h.ctx, h.principal(tokens), testPassword, testIP); err != nil {
		h.t.Fatal(err)
	}
	return h.principal(tokens)
}

func (h *harness) steppedUp(email string) usecase.Principal {
	h.t.Helper()
	return h.stepUp(h.register(email).Tokens)
}

func (h *harness) requestEmailChange(principal usecase.Principal, email string) (string, error) {
	return h.service.RequestEmailChange(h.ctx, usecase.EmailChangeRequest{Principal: principal, NewEmail: email})
}

func (h *harness) mustRequestEmailChange(principal usecase.Principal, email string) string {
	h.t.Helper()
	if _, err := h.requestEmailChange(principal, email); err != nil {
		h.t.Fatal(err)
	}
	return h.latestLinkToken(domain.NormalizeEmail(email), "change_email", "confirm_url")
}

func TestFR_AUTH_11_ChangeEmailNeedsStepUp(t *testing.T) {
	h := newHarness(t)
	principal := h.principal(h.register(oldEmail).Tokens)
	_, err := h.requestEmailChange(principal, newEmail)
	expectError(t, err, domain.ErrStepUpRequired)
	if h.countTemplate(newEmail, "change_email") != 0 {
		t.Fatal("want no change_email mail")
	}
}

func TestFR_AUTH_11_ChangeEmailVerifiesNewAndNotifiesOld(t *testing.T) {
	h := newHarness(t)
	principal := h.steppedUp(oldEmail)
	token := h.mustRequestEmailChange(principal, "Anton.Baru@Contoh.id")
	if h.countTemplate(oldEmail, "change_email") != 0 {
		t.Fatal("want the link sent only to the new address")
	}
	if _, err := h.login(oldEmail, testPassword, ""); err != nil {
		t.Fatal(err)
	}
	confirmed, err := h.service.ConfirmEmailChange(h.ctx, token)
	if err != nil || confirmed != newEmail {
		t.Fatalf("want %s, got %s %v", newEmail, confirmed, err)
	}
	if _, err := h.login(oldEmail, testPassword, ""); err == nil {
		t.Fatal("want old email rejected")
	}
	if _, err := h.login(newEmail, testPassword, ""); err != nil {
		t.Fatal(err)
	}
	if !h.currentUser(principal).IsVerified {
		t.Fatal("want verified email")
	}
	assertEmailChangedNotice(t, h.mailbox(oldEmail), token)
}

func assertEmailChangedNotice(t *testing.T, mailbox []sentEmail, token string) {
	t.Helper()
	for _, email := range mailbox {
		if email.Template != "email_changed" {
			continue
		}
		for _, value := range email.Payload {
			if strings.Contains(value, token) {
				t.Fatal("want no token in the notice to the old address")
			}
		}
		if email.Payload["new_email"] != newEmail {
			t.Fatalf("got payload %v", email.Payload)
		}
		return
	}
	t.Fatal("want email_changed sent to the old address")
}

func TestFR_AUTH_11_ChangeEmailLinkIsSingleUse(t *testing.T) {
	h := newHarness(t)
	token := h.mustRequestEmailChange(h.steppedUp(oldEmail), newEmail)
	if _, err := h.service.ConfirmEmailChange(h.ctx, token); err != nil {
		t.Fatal(err)
	}
	_, err := h.service.ConfirmEmailChange(h.ctx, token)
	expectError(t, err, domain.ErrLinkInvalid)
}

func TestFR_AUTH_11_ChangeEmailLinkExpiresAfter24Hours(t *testing.T) {
	h := newHarness(t)
	token := h.mustRequestEmailChange(h.steppedUp(oldEmail), newEmail)
	h.clock.Advance(24*time.Hour + time.Minute)
	_, err := h.service.ConfirmEmailChange(h.ctx, token)
	expectError(t, err, domain.ErrLinkInvalid)
}

func TestBR_AUTH_04_NewChangeEmailLinkRevokesPrevious(t *testing.T) {
	h := newHarness(t)
	principal := h.steppedUp(oldEmail)
	first := h.mustRequestEmailChange(principal, newEmail)
	h.clock.Advance(time.Second)
	second := h.mustRequestEmailChange(principal, "anton.lagi@contoh.id")
	_, err := h.service.ConfirmEmailChange(h.ctx, first)
	expectError(t, err, domain.ErrLinkInvalid)
	if _, err := h.service.ConfirmEmailChange(h.ctx, second); err != nil {
		t.Fatal(err)
	}
}

func TestFR_AUTH_11_TakenEmailRejected(t *testing.T) {
	h := newHarness(t)
	principal := h.steppedUp(oldEmail)
	h.register("budi@contoh.id")
	_, err := h.requestEmailChange(principal, "budi@contoh.id")
	expectError(t, err, domain.ErrEmailTaken)
	token := h.mustRequestEmailChange(principal, newEmail)
	h.register(newEmail)
	_, err = h.service.ConfirmEmailChange(h.ctx, token)
	expectError(t, err, domain.ErrEmailTaken)
	if got := h.currentUser(principal).Email; got != oldEmail {
		t.Fatalf("want email unchanged, got %s", got)
	}
}

func TestFR_AUTH_11_SameEmailRejected(t *testing.T) {
	h := newHarness(t)
	_, err := h.requestEmailChange(h.steppedUp(oldEmail), " ANTON@contoh.id ")
	expectField(t, err, "new_email", domain.CodeEmailUnchanged)
}

func TestFR_AUTH_11_ChangeEmailLimitedTo3PerHourIncludingTakenAddresses(t *testing.T) {
	h := newHarness(t)
	principal := h.steppedUp(oldEmail)
	for _, taken := range []string{"budi@contoh.id", "citra@contoh.id", "dewi@contoh.id"} {
		h.register(taken)
		_, err := h.requestEmailChange(principal, taken)
		expectError(t, err, domain.ErrEmailTaken)
	}
	_, err := h.requestEmailChange(principal, newEmail)
	expectRateLimited(t, err)
	h.clock.Advance(time.Hour)
	session, err := h.login(oldEmail, testPassword, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.requestEmailChange(h.stepUp(session.Tokens), newEmail); err != nil {
		t.Fatal(err)
	}
}
