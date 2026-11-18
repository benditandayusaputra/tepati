//go:build integration

package usecase_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/adapter/store/authdb"
	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/demo/demodb"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

const newPassword = "kopi-susu-sore-2027"

func expectField(t *testing.T, err error, field, code string) {
	t.Helper()
	var validation domain.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("want ValidationError, got %v", err)
	}
	for _, found := range validation.Fields {
		if found.Field == field && found.Code == code {
			return
		}
	}
	t.Fatalf("want %s %s, got %v", field, code, validation.Fields)
}

func (h *harness) currentUser(principal usecase.Principal) usecase.Profile {
	h.t.Helper()
	profile, err := h.service.CurrentUser(h.ctx, principal)
	if err != nil {
		h.t.Fatal(err)
	}
	return profile
}

func (h *harness) seedFile(owner uuid.UUID, purpose filesdomain.Purpose) uuid.UUID {
	h.t.Helper()
	return testkit.Seeder{T: h.t, Pool: h.pool, At: h.clock.Now()}.File(owner, purpose, filesdomain.SourceGallery)
}

func (h *harness) changePassword(principal usecase.Principal, current string) (usecase.SessionTokens, error) {
	return h.service.ChangePassword(h.ctx, usecase.PasswordChangeInput{
		Principal: principal, CurrentPassword: current, NewPassword: newPassword, NewPasswordRepeat: newPassword,
		ClientIP: testIP, UserAgent: browserUA,
	})
}

func TestFR_AUTH_07_UpdateProfileNormalizesNameAndWhatsApp(t *testing.T) {
	h := newHarness(t)
	principal := h.principal(h.register("anton@contoh.id").Tokens)
	other := h.principal(h.register("budi@contoh.id").Tokens)
	err := h.service.UpdateProfile(h.ctx, usecase.ProfileUpdate{Principal: principal, FullName: "  Anton   Wijaya ", WhatsApp: "0812 3456 7891"})
	if err != nil {
		t.Fatal(err)
	}
	profile := h.currentUser(principal)
	if profile.FullName != "Anton Wijaya" || profile.WhatsApp != "6281234567891" {
		t.Fatalf("got %+v", profile)
	}
	if untouched := h.currentUser(other); untouched.WhatsApp != "6281234567890" {
		t.Fatalf("other user changed: %+v", untouched)
	}
}

func TestFR_AUTH_07_AvatarMustBeOwnAvatarFile(t *testing.T) {
	h := newHarness(t)
	principal := h.principal(h.register("anton@contoh.id").Tokens)
	avatar := h.seedFile(principal.UserID, filesdomain.PurposeAvatar)
	if err := h.service.SetAvatar(h.ctx, principal, &avatar); err != nil {
		t.Fatal(err)
	}
	if got := h.currentUser(principal).AvatarFileID; got == nil || *got != avatar {
		t.Fatalf("want avatar %s, got %v", avatar, got)
	}
	logo := h.seedFile(principal.UserID, filesdomain.PurposeOrgLogo)
	expectField(t, h.service.SetAvatar(h.ctx, principal, &logo), "file_id", domain.CodeFilePurpose)
	if err := h.service.SetAvatar(h.ctx, principal, nil); err != nil {
		t.Fatal(err)
	}
	if got := h.currentUser(principal).AvatarFileID; got != nil {
		t.Fatalf("want cleared avatar, got %v", got)
	}
}

func TestFR_AUTH_07_AvatarCannotUseOtherUsersFile(t *testing.T) {
	h := newHarness(t)
	principal := h.principal(h.register("anton@contoh.id").Tokens)
	other := h.principal(h.register("budi@contoh.id").Tokens)
	foreign := h.seedFile(other.UserID, filesdomain.PurposeAvatar)
	unknown := uuid.New()
	expectField(t, h.service.SetAvatar(h.ctx, principal, &foreign), "file_id", domain.CodeFilePurpose)
	expectField(t, h.service.SetAvatar(h.ctx, principal, &unknown), "file_id", domain.CodeFilePurpose)
	if got := h.currentUser(principal).AvatarFileID; got != nil {
		t.Fatalf("want no avatar, got %v", got)
	}
}

func TestFR_AUTH_08_ChangePasswordEndsOtherSessionsAndKeepsThisDevice(t *testing.T) {
	h := newHarness(t)
	thisDevice := h.register("anton@contoh.id").Tokens
	otherDevice, err := h.login("anton@contoh.id", testPassword, "")
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := h.changePassword(h.principal(thisDevice), testPassword)
	if err != nil {
		t.Fatal(err)
	}
	for _, old := range []string{thisDevice.Access, otherDevice.Tokens.Access} {
		if _, err := h.service.Authenticate(h.ctx, old); err == nil {
			t.Fatal("want old sessions ended")
		}
	}
	h.principal(tokens)
	if _, err := h.login("anton@contoh.id", testPassword, ""); err == nil {
		t.Fatal("want old password rejected")
	}
	if _, err := h.login("anton@contoh.id", newPassword, ""); err != nil {
		t.Fatal(err)
	}
	if h.countTemplate("anton@contoh.id", "password_changed") != 1 {
		t.Fatal("want one password_changed email")
	}
}

func TestBR_AUTH_08_ChangePasswordRotatesConfirmationKey(t *testing.T) {
	h := newHarness(t)
	principal := h.principal(h.register("anton@contoh.id").Tokens)
	before, err := authdb.New(h.pool).GetUserByID(h.ctx, principal.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.changePassword(principal, testPassword); err != nil {
		t.Fatal(err)
	}
	after, err := authdb.New(h.pool).GetUserByID(h.ctx, principal.UserID)
	if err != nil || after.KlgKeyVersion != before.KlgKeyVersion+1 {
		t.Fatalf("want key version %d, got %d %v", before.KlgKeyVersion+1, after.KlgKeyVersion, err)
	}
}

func TestFR_AUTH_08_WrongCurrentPasswordIsFieldErrorAndKeepsPassword(t *testing.T) {
	h := newHarness(t)
	tokens := h.register("anton@contoh.id").Tokens
	_, err := h.changePassword(h.principal(tokens), "bukan-kata-sandi-ini")
	expectField(t, err, "current_password", domain.CodeCurrentPasswordWrong)
	h.principal(tokens)
	if _, err := h.login("anton@contoh.id", testPassword, ""); err != nil {
		t.Fatal(err)
	}
}

func TestBR_AUTH_19_DemoAccountKeepsSharedCredentials(t *testing.T) {
	h := newHarness(t)
	principal := h.principal(h.register("anton@contoh.id").Tokens)
	if err := demodb.New(h.pool).MarkDemoUser(h.ctx, principal.UserID); err != nil {
		t.Fatal(err)
	}
	_, err := h.changePassword(principal, testPassword)
	expectError(t, err, domain.ErrDemoAccountProtected)
	_, err = h.service.RequestEmailChange(h.ctx, usecase.EmailChangeRequest{Principal: principal, NewEmail: "baru@contoh.id"})
	expectError(t, err, domain.ErrDemoAccountProtected)
	err = h.service.UpdateProfile(h.ctx, usecase.ProfileUpdate{Principal: principal, FullName: "Anton Demo", WhatsApp: "081234567891"})
	if err != nil {
		t.Fatal(err)
	}
}
