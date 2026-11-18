package mail

import (
	"errors"
	"maps"
	"strings"
	"testing"
)

func TestRenderEveryTemplateWithItsPayload(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	base := map[string]string{"full_name": "Anton", "security_url": "https://tepati.test/app/pengaturan/keamanan"}
	cases := map[string]map[string]string{
		"verify_email":           {"verify_url": "https://tepati.test/verifikasi/abc"},
		"reset_password":         {"reset_url": "https://tepati.test/atur-sandi/abc", "passkeys": "HP Android Anton"},
		"password_changed":       {},
		"new_device":             {},
		"passkey_added":          {"passkey_name": "HP Android Anton"},
		"passkey_removed":        {"passkey_name": "HP Android Anton"},
		"passkey_suspended":      {"passkey_name": "HP Android Anton"},
		"payment_method_changed": {"org_name": "Anton", "settings_url": "https://tepati.test/app/pengaturan/pembayaran"},
		"change_email":           {"confirm_url": "https://tepati.test/ganti-email/abc"},
		"email_changed":          {"new_email": "anton.baru@contoh.id"},
	}
	for name, extra := range cases {
		t.Run(name, func(t *testing.T) {
			payload := maps.Clone(base)
			maps.Copy(payload, extra)
			message, err := renderer.Render("anton@contoh.id", name, payload)
			if err != nil {
				t.Fatal(err)
			}
			if message.Subject == "" || strings.HasPrefix(message.Body, "\n") || !strings.Contains(message.Body, "Anton") {
				t.Fatalf("unexpected message %+v", message)
			}
		})
	}
}

func TestBR_AUTH_15_ResetEmailListsActivePasskeys(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	message, err := renderer.Render("anton@contoh.id", "reset_password", map[string]string{
		"full_name": "Anton", "reset_url": "u", "passkeys": "HP Android Anton, Laptop", "security_url": "s",
	})
	if err != nil || !strings.Contains(message.Body, "HP Android Anton, Laptop") {
		t.Fatalf("want passkey list in body, got %q %v", message.Body, err)
	}
}

func TestRenderRejectsUnknownTemplateAndMissingKey(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := renderer.Render("a@b.id", "tidak_ada", map[string]string{}); !errors.Is(err, ErrUnknownTemplate) {
		t.Fatalf("want ErrUnknownTemplate, got %v", err)
	}
	if _, err := renderer.Render("a@b.id", "verify_email", map[string]string{"full_name": "A"}); err == nil {
		t.Fatal("want error for missing verify_url")
	}
}

func TestSMTPComposeUsesCRLFAndEnvelopeAddress(t *testing.T) {
	sender := NewSMTPSender(SMTPConfig{From: "Tepati <noreply@tepati.test>"})
	composed := string(sender.compose(Message{To: "a@b.id", Subject: "Halo", Body: "baris 1\nbaris 2"}))
	if !strings.Contains(composed, "\r\n\r\nbaris 1\r\nbaris 2") || envelopeAddress("Tepati <noreply@tepati.test>") != "noreply@tepati.test" {
		t.Fatalf("unexpected composition %q", composed)
	}
}
