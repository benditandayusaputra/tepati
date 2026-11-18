package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

func (h *Handler) registerAccounts(group fiber.Router) {
	group.Get("/accounts", h.accounts)
	group.Post("/accounts", h.addSubaccount)
	group.Put("/accounts/:code", h.renameAccount)
	group.Post("/accounts/:code/deactivate", h.deactivateAccount)
	group.Post("/accounts/:code/activate", h.activateAccount)
}

type accountView struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	DefaultName   string `json:"default_name"`
	Group         string `json:"group"`
	ParentCode    string `json:"parent_code"`
	IsSystem      bool   `json:"is_system"`
	IsActive      bool   `json:"is_active"`
	IsCash        bool   `json:"is_cash"`
	Balance       int64  `json:"balance"`
	CanDeactivate bool   `json:"can_deactivate"`
}

func (h *Handler) accounts(c fiber.Ctx) error {
	accounts, err := h.service.Accounts(c.Context(), actorOf(c))
	views := make([]accountView, 0, len(accounts))
	for _, account := range accounts {
		views = append(views, accountView{
			Code: account.Code, Name: account.Name, DefaultName: account.DefaultName, Group: string(account.Group),
			ParentCode: account.ParentCode, IsSystem: account.IsSystem, IsActive: account.IsActive, IsCash: account.IsCash,
			Balance: account.Balance, CanDeactivate: account.CanDeactivate,
		})
	}
	return h.responder.Result(c, h.logger, views, err)
}

func (h *Handler) addSubaccount(c fiber.Ctx) error {
	var body struct {
		ParentCode string `json:"parent_code"`
		Name       string `json:"name"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	code, err := h.service.AddSubaccount(c.Context(), actorOf(c), usecase.SubaccountInput{ParentCode: body.ParentCode, Name: body.Name})
	return h.responder.Result(c, h.logger, fiber.Map{"code": code}, err)
}

func (h *Handler) renameAccount(c fiber.Ctx) error {
	var body struct {
		Name string `json:"name"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	code := c.Params("code")
	err := h.service.RenameAccount(c.Context(), actorOf(c), domain.CustomAccount{Code: code, Name: body.Name})
	return h.responder.Result(c, h.logger, fiber.Map{"code": code}, err)
}

func (h *Handler) deactivateAccount(c fiber.Ctx) error {
	code := c.Params("code")
	return h.responder.Result(c, h.logger, fiber.Map{"code": code}, h.service.DeactivateAccount(c.Context(), actorOf(c), code))
}

func (h *Handler) activateAccount(c fiber.Ctx) error {
	code := c.Params("code")
	return h.responder.Result(c, h.logger, fiber.Map{"code": code}, h.service.ActivateAccount(c.Context(), actorOf(c), code))
}
