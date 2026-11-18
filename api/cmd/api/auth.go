package main

import (
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/auth/adapter/passkeys"
	"github.com/benditandayusaputra/tepati/api/internal/auth/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/captcha"
	"github.com/benditandayusaputra/tepati/api/internal/platform/config"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/passkey"
	"github.com/benditandayusaputra/tepati/api/internal/platform/password"
	"github.com/benditandayusaputra/tepati/api/internal/platform/random"
	"github.com/benditandayusaputra/tepati/api/internal/platform/ratelimit"
)

const (
	registrationsPerHour   = 10
	passwordResetsPerHour  = 5
	passkeyLoginsPerMinute = 30
)

type authModule struct {
	cfg       config.Config
	pool      *pgxpool.Pool
	clock     usecase.Clock
	ids       usecase.IDGenerator
	mail      usecase.MailWaker
	responder httpx.Responder
	logger    *slog.Logger
}

func newAuthHandler(module authModule) (*authhttp.Handler, error) {
	ceremonies, err := passkey.New(passkey.Config(module.cfg.WebAuthn))
	if err != nil {
		return nil, err
	}
	adapter := passkeys.New(ceremonies)
	service := usecase.NewService(usecase.Dependencies{
		Store:      store.New(module.pool),
		Clock:      module.clock,
		IDs:        module.ids,
		Tokens:     random.Source{},
		Hasher:     newHasher(module.cfg),
		Captcha:    captcha.NewTurnstile(module.cfg.TurnstileSecret, captcha.SiteverifyURL),
		Registrar:  adapter,
		Verifier:   adapter,
		Mail:       module.mail,
		Limits:     newLimits(module.clock, module.cfg.RateLimitScale),
		AppBaseURL: module.cfg.AppBaseURL,
	})
	cookies := authhttp.CookiePolicy{IsSecure: module.cfg.IsCookieSecure, Clock: module.clock}
	return authhttp.NewHandler(service, module.responder, cookies, module.logger), nil
}

func newHasher(cfg config.Config) password.Hasher {
	return password.NewHasher(cfg.PasswordPepper, random.Source{})
}

func newLimits(clock usecase.Clock, scale int) usecase.Limits {
	return usecase.Limits{
		LoginFailuresByIP: ratelimit.NewWindow(clock, domain.IPLoginFailureLimit*scale, domain.IPLoginFailureWindow),
		Registration:      ratelimit.NewWindow(clock, registrationsPerHour*scale, time.Hour),
		PasswordReset:     ratelimit.NewWindow(clock, passwordResetsPerHour*scale, time.Hour),
		PasskeyLogin:      ratelimit.NewWindow(clock, passkeyLoginsPerMinute*scale, time.Minute),
		EmailChange:       ratelimit.NewWindow(clock, domain.EmailChangesPerHour*scale, time.Hour),
	}
}
