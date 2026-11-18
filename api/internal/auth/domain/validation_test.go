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

func TestFR_AUTH_07_ValidateProfile(t *testing.T) {
	cases := []struct {
		name    string
		profile AccountProfile
		want    []FieldError
	}{
		{"nama dan WhatsApp sah", AccountProfile{FullName: "Anton Wijaya", WhatsApp: "0812 3456 7891"}, []FieldError{}},
		{"nama satu huruf ditolak NAME_INVALID", AccountProfile{FullName: "A", WhatsApp: "0812 3456 7891"}, []FieldError{{"full_name", CodeNameInvalid}}},
		{"nomor bukan Indonesia ditolak WHATSAPP_INVALID", AccountProfile{FullName: "Anton", WhatsApp: "+1 202 555 0100"}, []FieldError{{"whatsapp", CodeWhatsAppInvalid}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertFields(t, ValidateProfile(tc.profile), tc.want)
		})
	}
}

func TestFR_AUTH_08_ValidatePasswordChange(t *testing.T) {
	cases := []struct {
		name   string
		change PasswordChange
		want   []FieldError
	}{
		{"ulangan berbeda ditolak", PasswordChange{NewPassword: "kopi-susu-sore-2027", Repeat: "kopi-susu-sore-2028", Email: "anton@contoh.id"}, []FieldError{{"password_repeat", CodePasswordRepeat}}},
		{"kata sandi umum ditolak", PasswordChange{NewPassword: "1234567890", Repeat: "1234567890", Email: "anton@contoh.id"}, []FieldError{{"password", CodePasswordCommon}}},
		{"kata sandi sah lolos", PasswordChange{NewPassword: "kopi-susu-sore-2027", Repeat: "kopi-susu-sore-2027", Email: "anton@contoh.id"}, []FieldError{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertFields(t, ValidatePasswordChange(tc.change), tc.want)
		})
	}
}

func TestFR_AUTH_11_ValidateNewEmail(t *testing.T) {
	cases := []struct {
		name     string
		newEmail string
		want     []FieldError
	}{
		{"format salah", "anton@contoh", []FieldError{{"new_email", CodeEmailInvalid}}},
		{"sama dengan email sekarang walau beda huruf besar", " Anton@Contoh.ID ", []FieldError{{"new_email", CodeEmailUnchanged}}},
		{"alamat baru lolos", "anton.baru@contoh.id", []FieldError{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertFields(t, ValidateNewEmail(tc.newEmail, "anton@contoh.id"), tc.want)
		})
	}
}

func TestFR_AUTH_08_WrongCurrentPasswordIsFieldError(t *testing.T) {
	if got := WrongCurrentPassword(); got != (FieldError{"current_password", CodeCurrentPasswordWrong}) {
		t.Fatalf("got %v", got)
	}
}

func assertFields(t *testing.T, got, want []FieldError) {
	t.Helper()
	if got == nil || len(got) != len(want) {
		t.Fatalf("want %v, got %v", want, got)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("want %v, got %v", want, got)
		}
	}
}
