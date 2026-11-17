package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

type jastiperView struct {
	Name     string        `json:"name"`
	Slug     string        `json:"slug"`
	CityName string        `json:"city_name"`
	Bio      string        `json:"bio"`
	Tier     int           `json:"tier"`
	Limit    int64         `json:"trust_limit"`
	Held     int64         `json:"trust_held"`
	IsFrozen bool          `json:"is_frozen"`
	Sessions []sessionView `json:"sessions"`
}

func sessionViewsOf(sessions []usecase.Session) []sessionView {
	views := make([]sessionView, 0, len(sessions))
	for _, session := range sessions {
		views = append(views, sessionViewOf(session))
	}
	return views
}

func (h *Handler) openSessions(c fiber.Ctx) error {
	sessions, err := h.service.OpenSessions(c.Context())
	return h.responder.Result(c, h.logger, sessionViewsOf(sessions), err)
}

func (h *Handler) jastiper(c fiber.Ctx) error {
	view, err := h.service.Jastiper(c.Context(), c.Params("slug"))
	profile := view.Profile
	return h.responder.Result(c, h.logger, jastiperView{
		Name: profile.Name, Slug: profile.Slug, CityName: profile.CityName, Bio: profile.Bio, Tier: profile.Tier,
		Limit: view.Limit, Held: view.Held, IsFrozen: view.IsFrozen, Sessions: sessionViewsOf(view.Sessions),
	}, err)
}
