package config

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const minSecretLength = 32

type Environment string

const (
	Development Environment = "development"
	Test        Environment = "test"
	Production  Environment = "production"
)

type Config struct {
	Environment     Environment
	HTTPAddress     string
	DatabaseURL     string
	ProxySecret     []byte
	PasswordPepper  []byte
	TurnstileSecret string
	AppBaseURL      string
	IsCookieSecure  bool
	RateLimitScale  int
	SealPrivateKey  string
	PaymentDataKey  string
	InPersonMaster  []byte
	FilesDir        string
	CanResetDemo    bool
	WebAuthn        WebAuthn
	SMTP            SMTP
}

type WebAuthn struct {
	RPID    string
	RPName  string
	Origins []string
}

type SMTP struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

func (s SMTP) IsConfigured() bool {
	return s.Host != ""
}

func Load(lookup func(string) (string, bool)) (Config, error) {
	reader := envReader{lookup: lookup}
	cfg := Config{
		Environment:     Environment(reader.withDefault("APP_ENV", string(Development))),
		HTTPAddress:     reader.withDefault("HTTP_ADDR", "127.0.0.1:8081"),
		DatabaseURL:     reader.required("DATABASE_URL"),
		ProxySecret:     []byte(reader.secret("PROXY_SECRET")),
		PasswordPepper:  []byte(reader.secret("PASSWORD_PEPPER")),
		TurnstileSecret: reader.required("TURNSTILE_SECRET"),
		AppBaseURL:      strings.TrimSuffix(reader.required("APP_BASE_URL"), "/"),
		IsCookieSecure:  reader.boolean("COOKIE_SECURE", true),
		RateLimitScale:  reader.positiveInt("RATE_LIMIT_SCALE", 1),
		SealPrivateKey:  reader.required("SEAL_PRIVATE_KEY"),
		PaymentDataKey:  reader.required("PAYMENT_DATA_KEY"),
		FilesDir:        reader.withDefault("FILES_DIR", "data/files"),
		CanResetDemo:    reader.boolean("DEMO_RESET_ALLOWED", false),
		WebAuthn:        loadWebAuthn(&reader),
		SMTP:            loadSMTP(&reader),
	}
	cfg.InPersonMaster = inPersonMaster(reader.withDefault("KLG_MASTER", ""), cfg.PasswordPepper)
	cfg.validateEnvironment(&reader)
	if len(reader.problems) > 0 {
		return Config{}, fmt.Errorf("config: %w", errors.Join(reader.problems...))
	}
	return cfg, nil
}

func FromEnvironment() (Config, error) {
	return Load(os.LookupEnv)
}

func loadWebAuthn(reader *envReader) WebAuthn {
	return WebAuthn{
		RPID:    reader.required("WEBAUTHN_RP_ID"),
		RPName:  reader.withDefault("WEBAUTHN_RP_NAME", "Tepati"),
		Origins: strings.Split(reader.required("WEBAUTHN_ORIGINS"), ","),
	}
}

func loadSMTP(reader *envReader) SMTP {
	return SMTP{
		Host:     reader.withDefault("SMTP_HOST", ""),
		Port:     reader.withDefault("SMTP_PORT", "587"),
		Username: reader.withDefault("SMTP_USERNAME", ""),
		Password: reader.withDefault("SMTP_PASSWORD", ""),
		From:     reader.withDefault("MAIL_FROM", "Tepati <noreply@tepati.local>"),
	}
}

func (c Config) validateEnvironment(reader *envReader) {
	switch c.Environment {
	case Development, Test:
	case Production:
		if !c.SMTP.IsConfigured() {
			reader.problems = append(reader.problems, errors.New("SMTP_HOST wajib di production"))
		}
		if !c.IsCookieSecure {
			reader.problems = append(reader.problems, errors.New("COOKIE_SECURE wajib true di production"))
		}
	default:
		reader.problems = append(reader.problems, fmt.Errorf("APP_ENV tidak dikenal: %q", c.Environment))
	}
}

type envReader struct {
	lookup   func(string) (string, bool)
	problems []error
}

func (r *envReader) required(name string) string {
	value, found := r.lookup(name)
	if !found || strings.TrimSpace(value) == "" {
		r.problems = append(r.problems, fmt.Errorf("%s wajib diisi", name))
	}
	return strings.TrimSpace(value)
}

func (r *envReader) secret(name string) string {
	value := r.required(name)
	if value != "" && len(value) < minSecretLength {
		r.problems = append(r.problems, fmt.Errorf("%s minimal %d karakter", name, minSecretLength))
	}
	return value
}

func (r *envReader) withDefault(name, fallback string) string {
	if value, found := r.lookup(name); found && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

func (r *envReader) positiveInt(name string, fallback int) int {
	value, err := strconv.Atoi(r.withDefault(name, strconv.Itoa(fallback)))
	if err != nil || value < 1 {
		r.problems = append(r.problems, fmt.Errorf("%s harus bilangan bulat positif", name))
	}
	return value
}

func (r *envReader) boolean(name string, fallback bool) bool {
	raw := r.withDefault(name, strconv.FormatBool(fallback))
	value, err := strconv.ParseBool(raw)
	if err != nil {
		r.problems = append(r.problems, fmt.Errorf("%s harus true atau false", name))
	}
	return value
}

const inPersonLabel = "tepati-klg-master"

func inPersonMaster(explicit string, pepper []byte) []byte {
	if explicit != "" {
		return []byte(explicit)
	}
	mac := hmac.New(sha256.New, pepper)
	mac.Write([]byte(inPersonLabel))
	return mac.Sum(nil)
}
