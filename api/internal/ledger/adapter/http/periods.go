package http

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

func (h *Handler) registerPeriods(group fiber.Router) {
	group.Get("/periods", h.periods)
	group.Post("/periods", h.closePeriod)
	group.Post("/periods/:month/reopen", h.reopenPeriod)
}

type checkView struct {
	Code       string   `json:"code"`
	IsPassed   bool     `json:"is_passed"`
	IsBlocking bool     `json:"is_blocking"`
	Count      int64    `json:"count"`
	Names      []string `json:"names"`
}

type periodView struct {
	Month        string  `json:"month"`
	ClosedAt     string  `json:"closed_at"`
	ReopenedAt   *string `json:"reopened_at"`
	ReopenReason string  `json:"reopen_reason"`
	CanReopen    bool    `json:"can_reopen"`
}

type periodsView struct {
	Month      string       `json:"month"`
	CanClose   bool         `json:"can_close"`
	IsClosed   bool         `json:"is_closed"`
	LastClosed *string      `json:"last_closed"`
	Checklist  []checkView  `json:"checklist"`
	Periods    []periodView `json:"periods"`
}

func parseMonth(value, field string) (time.Time, error) {
	month, err := time.Parse(monthLayout, value)
	if err != nil {
		return time.Time{}, kernel.Invalid(field, "DATE_INVALID")
	}
	return month, nil
}

func (h *Handler) periods(c fiber.Ctx) error {
	var month time.Time
	if raw := c.Query("month"); raw != "" {
		parsed, err := parseMonth(raw, "month")
		if err != nil {
			return h.responder.Error(c, h.logger, err)
		}
		month = parsed
	}
	view, err := h.service.Periods(c.Context(), actorOf(c), month)
	return h.responder.Result(c, h.logger, periodsViewOf(view), err)
}

func periodsViewOf(view usecase.PeriodsView) periodsView {
	result := periodsView{
		Month: view.Month.Format(monthLayout), CanClose: view.CanClose, IsClosed: view.IsClosed, LastClosed: optionalMonth(view.LastClosed),
		Checklist: make([]checkView, 0, len(view.Checklist)), Periods: make([]periodView, 0, len(view.Periods)),
	}
	for _, check := range view.Checklist {
		result.Checklist = append(result.Checklist, checkView{Code: check.Code, IsPassed: check.IsPassed, IsBlocking: check.IsBlocking, Count: check.Count, Names: namesOf(check)})
	}
	for _, period := range view.Periods {
		result.Periods = append(result.Periods, periodView{
			Month: period.Month.Format(monthLayout), ClosedAt: period.ClosedAt.UTC().Format(time.RFC3339),
			ReopenedAt: optionalInstant(period.ReopenedAt), ReopenReason: period.ReopenReason,
			CanReopen: period.ReopenedAt == nil && view.LastClosed != nil && period.Month.Equal(*view.LastClosed),
		})
	}
	return result
}

func namesOf(check domain.ClosingCheck) []string {
	if check.Names == nil {
		return []string{}
	}
	return check.Names
}

func optionalInstant(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.UTC().Format(time.RFC3339)
	return &formatted
}

func (h *Handler) closePeriod(c fiber.Ctx) error {
	var body struct {
		Month string `json:"month"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	month, err := parseMonth(body.Month, "month")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"month": body.Month}, h.service.ClosePeriod(c.Context(), actorOf(c), month))
}

func (h *Handler) reopenPeriod(c fiber.Ctx) error {
	raw := c.Params("month")
	month, err := parseMonth(raw, "month")
	if err != nil {
		return h.responder.Error(c, h.logger, kernel.ErrNotFound)
	}
	var body struct {
		Reason string `json:"reason"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	err = h.service.ReopenPeriod(c.Context(), h.signer(c), usecase.ReopenInput{Month: month, Reason: body.Reason})
	return h.responder.Result(c, h.logger, fiber.Map{"month": raw}, err)
}
