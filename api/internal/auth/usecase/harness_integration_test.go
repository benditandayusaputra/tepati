//go:build integration

package usecase_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/auth/adapter/passkeys"
	"github.com/benditandayusaputra/tepati/api/internal/auth/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	"github.com/benditandayusaputra/tepati/api/internal/platform/mail/maildb"
	"github.com/benditandayusaputra/tepati/api/internal/platform/passkey"
	"github.com/benditandayusaputra/tepati/api/internal/platform/password"
	"github.com/benditandayusaputra/tepati/api/internal/platform/random"
	"github.com/benditandayusaputra/tepati/api/internal/platform/ratelimit"
)

const (
	testRPID     = "localhost"
	testOrigin   = "http://localhost:4173"
	testPassword = "roti-manis-pagi-2026"
	testIP       = "203.0.113.7"
	browserUA    = "Mozilla/5.0 (Linux; Android 14) Chrome/131.0 Mobile Safari/537.36"
)

type manualClock struct {
	mu  sync.Mutex
	now time.Time
}

func (m *manualClock) Now() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.now
}

func (m *manualClock) Advance(by time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = m.now.Add(by)
}

type switchableCaptcha struct{ isFailing bool }

func (c *switchableCaptcha) Verify(context.Context, string, string) error {
	if c.isFailing {
		return errors.New("captcha rejected")
	}
	return nil
}

type silentMail struct{}

func (silentMail) Wake() {}

type harness struct {
	t       *testing.T
	ctx     context.Context
	pool    *pgxpool.Pool
	clock   *manualClock
	captcha *switchableCaptcha
	service *usecase.Service
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	clock := &manualClock{now: time.Date(2026, 11, 23, 1, 0, 0, 0, time.UTC)}
	captcha := &switchableCaptcha{}
	ceremonies, err := passkey.New(passkey.Config{RPID: testRPID, RPName: "Tepati", Origins: []string{testOrigin}})
	if err != nil {
		t.Fatal(err)
	}
	adapter := passkeys.New(ceremonies)
	service := usecase.NewService(usecase.Dependencies{
		Store: store.New(pool), Clock: clock, IDs: idgen.UUIDv7{}, Tokens: random.Source{},
		Hasher:  password.NewHasher([]byte("pepper-uji-tepati-paling-sedikit-32"), random.Source{}),
		Captcha: captcha, Registrar: adapter, Verifier: adapter, Mail: silentMail{},
		Limits: usecase.Limits{
			LoginFailuresByIP: ratelimit.NewWindow(clock, 100, time.Minute),
			Registration:      ratelimit.NewWindow(clock, 100, time.Hour),
			PasswordReset:     ratelimit.NewWindow(clock, 100, time.Hour),
			PasskeyLogin:      ratelimit.NewWindow(clock, 100, time.Minute),
			EmailChange:       ratelimit.NewWindow(clock, domain.EmailChangesPerHour, time.Hour),
		},
		AppBaseURL: testOrigin,
	})
	return &harness{t: t, ctx: context.Background(), pool: pool, clock: clock, captcha: captcha, service: service}
}

func (h *harness) register(email string) usecase.LoginResult {
	h.t.Helper()
	result, err := h.service.Register(h.ctx, usecase.RegisterInput{
		Registration: domain.Registration{
			FullName: "Anton Wijaya", Email: email, Password: testPassword, WhatsApp: "081234567890",
			AcceptsTerms: true,
		},
		CaptchaToken: "token", ClientIP: testIP, UserAgent: browserUA,
	})
	if err != nil {
		h.t.Fatal(err)
	}
	return result
}

func (h *harness) login(email, plain, deviceID string) (usecase.LoginResult, error) {
	return h.service.Login(h.ctx, usecase.LoginInput{
		Email: email, Password: plain, CaptchaToken: "token", ClientIP: testIP, UserAgent: browserUA, DeviceID: deviceID,
	})
}

func (h *harness) principal(tokens usecase.SessionTokens) usecase.Principal {
	h.t.Helper()
	principal, err := h.service.Authenticate(h.ctx, tokens.Access)
	if err != nil {
		h.t.Fatal(err)
	}
	return principal
}

type sentEmail struct {
	Template string
	Payload  map[string]string
}

func (h *harness) mailbox(to string) []sentEmail {
	h.t.Helper()
	rows, err := maildb.New(h.pool).ListEmailsTo(h.ctx, to)
	if err != nil {
		h.t.Fatal(err)
	}
	emails := []sentEmail{}
	for _, row := range rows {
		email := sentEmail{Template: row.Template}
		if err := json.Unmarshal(row.Payload, &email.Payload); err != nil {
			h.t.Fatal(err)
		}
		emails = append(emails, email)
	}
	return emails
}

func (h *harness) latestLinkToken(to, template, field string) string {
	h.t.Helper()
	for _, email := range h.mailbox(to) {
		if email.Template == template {
			url := email.Payload[field]
			return url[strings.LastIndex(url, "/")+1:]
		}
	}
	h.t.Fatalf("no %s email for %s", template, to)
	return ""
}

func (h *harness) countTemplate(to, template string) int {
	count := 0
	for _, email := range h.mailbox(to) {
		if email.Template == template {
			count++
		}
	}
	return count
}

func expectError(t *testing.T, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("want %v, got %v", target, err)
	}
}

func expectRateLimited(t *testing.T, err error) {
	t.Helper()
	var limited domain.RateLimitedError
	if !errors.As(err, &limited) {
		t.Fatalf("want RateLimitedError, got %v", err)
	}
}
