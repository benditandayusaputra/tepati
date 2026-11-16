package http

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
)

const (
	AccessCookie   = "tp_akses"
	RefreshCookie  = "tp_segar"
	DeviceCookie   = "tp_perangkat"
	deviceLifetime = 400 * 24 * time.Hour
	principalKey   = "principal"
)

type CookiePolicy struct {
	IsSecure bool
	Clock    usecase.Clock
}

func (p CookiePolicy) set(c fiber.Ctx, name, value string, expiresAt time.Time) {
	c.Cookie(&fiber.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   int(expiresAt.Sub(p.Clock.Now()).Seconds()),
		Secure:   p.IsSecure,
		HTTPOnly: true,
		SameSite: fiber.CookieSameSiteLaxMode,
	})
}

func (p CookiePolicy) clear(c fiber.Ctx, name string) {
	c.Cookie(&fiber.Cookie{Name: name, Value: "", Path: "/", MaxAge: -1, Secure: p.IsSecure, HTTPOnly: true, SameSite: fiber.CookieSameSiteLaxMode})
}

func (p CookiePolicy) startSession(c fiber.Ctx, result usecase.LoginResult) {
	p.setTokens(c, result.Tokens)
	p.set(c, DeviceCookie, result.DeviceID, p.Clock.Now().Add(deviceLifetime))
}

func (p CookiePolicy) setTokens(c fiber.Ctx, tokens usecase.SessionTokens) {
	p.set(c, AccessCookie, tokens.Access, tokens.AccessExpiresAt)
	p.set(c, RefreshCookie, tokens.Refresh, tokens.RefreshExpiresAt)
}

func (p CookiePolicy) endSession(c fiber.Ctx) {
	p.clear(c, AccessCookie)
	p.clear(c, RefreshCookie)
}

func (h *Handler) RequireSession(c fiber.Ctx) error {
	principal, err := h.service.Authenticate(c.Context(), c.Cookies(AccessCookie))
	if err != nil {
		return h.fail(c, err)
	}
	c.Locals(principalKey, principal)
	return c.Next()
}

func (h *Handler) OptionalSession(c fiber.Ctx) error {
	if principal, err := h.service.Authenticate(c.Context(), c.Cookies(AccessCookie)); err == nil {
		c.Locals(principalKey, principal)
	}
	return c.Next()
}

func principalOf(c fiber.Ctx) usecase.Principal {
	principal, _ := c.Locals(principalKey).(usecase.Principal)
	return principal
}

func PrincipalOf(c fiber.Ctx) (usecase.Principal, bool) {
	principal, found := c.Locals(principalKey).(usecase.Principal)
	return principal, found
}

func (h *Handler) HasFreshStepUp(principal usecase.Principal) bool {
	return h.service.EnsureStepUp(principal) == nil
}
