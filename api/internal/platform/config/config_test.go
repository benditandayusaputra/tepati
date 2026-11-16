package config

import (
	"strings"
	"testing"
)

func validEnvironment() map[string]string {
	return map[string]string{
		"APP_ENV":          "test",
		"DATABASE_URL":     "postgres://localhost/tepati",
		"PROXY_SECRET":     strings.Repeat("p", minSecretLength),
		"PASSWORD_PEPPER":  strings.Repeat("q", minSecretLength),
		"TURNSTILE_SECRET": "1x0000000000000000000000000000000AA",
		"APP_BASE_URL":     "http://localhost:4173/",
		"WEBAUTHN_RP_ID":   "localhost",
		"WEBAUTHN_ORIGINS": "http://localhost:4173",
		"SEAL_PRIVATE_KEY": "c2VlZC11amktc2VnZWwtdGVwYXRpLTMyLWJ5dGUhISE=",
		"PAYMENT_DATA_KEY": "a3VuY2ktdWppLXJla2VuaW5nLXRlcGF0aS0zMmJ5dGU=",
	}
}

func lookupFrom(values map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		value, found := values[name]
		return value, found
	}
}

func TestLoadAcceptsCompleteEnvironment(t *testing.T) {
	cfg, err := Load(lookupFrom(validEnvironment()))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppBaseURL != "http://localhost:4173" || cfg.WebAuthn.RPName != "Tepati" {
		t.Fatalf("unexpected config %+v", cfg)
	}
}

func TestLoadRefusesMissingOrShortSecrets(t *testing.T) {
	cases := map[string]func(map[string]string){
		"proxy secret kosong":      func(v map[string]string) { delete(v, "PROXY_SECRET") },
		"pepper terlalu pendek":    func(v map[string]string) { v["PASSWORD_PEPPER"] = "pendek" },
		"turnstile kosong":         func(v map[string]string) { v["TURNSTILE_SECRET"] = " " },
		"production tanpa SMTP":    func(v map[string]string) { v["APP_ENV"] = "production" },
		"lingkungan tidak dikenal": func(v map[string]string) { v["APP_ENV"] = "staging" },
		"cookie secure bukan bool": func(v map[string]string) { v["COOKIE_SECURE"] = "ya" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			values := validEnvironment()
			mutate(values)
			if _, err := Load(lookupFrom(values)); err == nil {
				t.Fatal("want error")
			}
		})
	}
}
