package domain

import (
	"strings"
	"testing"
)

func validRegistration() Registration {
	return Registration{
		FullName:     "Anton Wijaya",
		Email:        "Anton@Contoh.id",
		Password:     "roti-manis-pagi-2026",
		WhatsApp:     "0812-3456-7890",
		IsAdult:      true,
		AcceptsTerms: true,
	}
}

func TestFR_AUTH_01_RegistrationValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Registration)
		field  string
		code   string
	}{
		{"nama satu huruf", func(r *Registration) { r.FullName = "A" }, "full_name", CodeNameInvalid},
		{"nama berisi angka", func(r *Registration) { r.FullName = "Anton 2" }, "full_name", CodeNameInvalid},
		{"nama 81 karakter", func(r *Registration) { r.FullName = strings.Repeat("a", 81) }, "full_name", CodeNameInvalid},
		{"email tanpa domain", func(r *Registration) { r.Email = "anton@contoh" }, "email", CodeEmailInvalid},
		{"email dengan nama tampilan", func(r *Registration) { r.Email = "Anton <anton@contoh.id>" }, "email", CodeEmailInvalid},
		{"kata sandi 9 karakter", func(r *Registration) { r.Password = "123456789" }, "password", CodePasswordLength},
		{"kata sandi 129 karakter", func(r *Registration) { r.Password = strings.Repeat("x", 129) }, "password", CodePasswordLength},
		{"kata sandi sama dengan email", func(r *Registration) { r.Password = "anton@contoh.id" }, "password", CodePasswordIsEmail},
		{"kata sandi terumum", func(r *Registration) { r.Password = "1234567890" }, "password", CodePasswordCommon},
		{"whatsapp terlalu pendek", func(r *Registration) { r.WhatsApp = "0812" }, "whatsapp", CodeWhatsAppInvalid},
		{"whatsapp luar negeri", func(r *Registration) { r.WhatsApp = "+1 202 555 0100" }, "whatsapp", CodeWhatsAppInvalid},
		{"EC-70 di bawah 18 tahun", func(r *Registration) { r.IsAdult = false }, "is_adult", CodeAgeNotConfirmed},
		{"tanpa persetujuan ketentuan", func(r *Registration) { r.AcceptsTerms = false }, "accepts_terms", CodeTermsNotAccepted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := validRegistration()
			tc.mutate(&input)
			errors := ValidateRegistration(input)
			if len(errors) != 1 || errors[0].Field != tc.field || errors[0].Code != tc.code {
				t.Fatalf("want %s %s, got %v", tc.field, tc.code, errors)
			}
		})
	}
}

func TestFR_AUTH_01_ValidRegistrationPasses(t *testing.T) {
	if errors := ValidateRegistration(validRegistration()); len(errors) != 0 {
		t.Fatalf("want no errors, got %v", errors)
	}
}

func TestFR_AUTH_01_WhatsAppNormalizedTo62(t *testing.T) {
	cases := map[string]string{
		"0812-3456-7890":   "6281234567890",
		"+62 812 3456 789": "628123456789",
		"81234567890":      "6281234567890",
		"62812345678901":   "62812345678901",
		"0812":             "",
	}
	for raw, want := range cases {
		if got := NormalizeWhatsApp(raw); got != want {
			t.Errorf("%q: want %q, got %q", raw, want, got)
		}
	}
}

func TestFR_AUTH_01_EmailStoredLowercase(t *testing.T) {
	if got := NormalizeEmail("  Anton@Contoh.ID "); got != "anton@contoh.id" {
		t.Fatalf("got %q", got)
	}
}

func TestFR_AUTH_17_PasskeyNameLength(t *testing.T) {
	cases := map[string]int{"": 1, "   ": 1, "HP Android Anton": 0, strings.Repeat("a", 40): 0, strings.Repeat("a", 41): 1}
	for name, want := range cases {
		if got := len(ValidatePasskeyName(name)); got != want {
			t.Errorf("%q: want %d errors, got %d", name, want, got)
		}
	}
}
