package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/proxysign"
)

type ledgerRowView struct {
	EntryID     uuid.UUID `json:"entry_id"`
	Number      string    `json:"number"`
	Date        string    `json:"date"`
	Description string    `json:"description"`
	Debit       int64     `json:"debit"`
	Credit      int64     `json:"credit"`
	Balance     int64     `json:"balance"`
}

func (h *Handler) ledger(c fiber.Ctx) error {
	period, err := periodOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	opening, rows, err := h.service.Ledger(c.Context(), actorOf(c), c.Query("account"), period)
	views := make([]ledgerRowView, 0, len(rows))
	for _, row := range rows {
		views = append(views, ledgerRowView{EntryID: row.EntryID, Number: row.Number, Date: row.Date.Format(dateLayout), Description: row.Description, Debit: row.Debit, Credit: row.Credit, Balance: row.Balance})
	}
	return h.responder.Result(c, h.logger, fiber.Map{"opening": opening, "rows": views}, err)
}

func (h *Handler) issueStatement(c fiber.Ctx) error {
	var body struct {
		From  string `json:"from"`
		To    string `json:"to"`
		Notes string `json:"notes"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	from, err := parseDate(body.From, "from")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	to, err := parseDate(body.To, "to")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input := usecase.StatementInput{Period: usecase.Period{From: from, To: to}, Notes: body.Notes}
	id, err := h.service.IssueStatement(c.Context(), h.signer(c), input)
	return h.responder.Result(c, h.logger, fiber.Map{"document_id": id}, err)
}

func (h *Handler) signer(c fiber.Ctx) usecase.Signer {
	principal, _ := authhttp.PrincipalOf(c)
	signer := usecase.Signer{
		UserID: principal.UserID, IsVerified: principal.IsVerified, HasFreshStepUp: h.auth.HasFreshStepUp(principal),
		IP: proxysign.ClientIP(c), UserAgent: c.Get(fiber.HeaderUserAgent),
	}
	if principal.StepUpMethod != nil {
		signer.StepUpMethod = string(*principal.StepUpMethod)
	}
	return signer
}

func (h *Handler) trialBalance(c fiber.Ctx) error {
	period, err := periodOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	trial, err := h.service.TrialBalance(c.Context(), actorOf(c), period)
	return h.responder.Result(c, h.logger, trialViewOf(trial), err)
}

func (h *Handler) statements(c fiber.Ctx) error {
	period, err := periodOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	statements, err := h.service.Statements(c.Context(), actorOf(c), period)
	return h.responder.Result(c, h.logger, statementsViewOf(statements), err)
}

type priceItemBody struct {
	ProductID     uuid.UUID `json:"product_id"`
	Model         string    `json:"model"`
	Price         int64     `json:"price"`
	CommissionBPS int       `json:"commission_bps"`
}

type priceNoticeView struct {
	ProductID   uuid.UUID `json:"product_id"`
	Kind        string    `json:"kind"`
	UnitCost    int64     `json:"unit_cost"`
	LossPerUnit int64     `json:"loss_per_unit"`
	MarginBPS   int64     `json:"margin_bps"`
	TargetBPS   int       `json:"target_bps"`
}

func (h *Handler) priceCheck(c fiber.Ctx) error {
	var body struct {
		Items []priceItemBody `json:"items"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	items := make([]usecase.PriceItem, 0, len(body.Items))
	for _, item := range body.Items {
		items = append(items, usecase.PriceItem(item))
	}
	notices, err := h.service.CheckPrices(c.Context(), actorOf(c), items)
	views := make([]priceNoticeView, 0, len(notices))
	for _, notice := range notices {
		views = append(views, priceNoticeView{
			ProductID: notice.ProductID, Kind: notice.Warning.Kind, UnitCost: notice.UnitCost, LossPerUnit: notice.Warning.LossPerUnit,
			MarginBPS: notice.Warning.MarginBPS, TargetBPS: notice.TargetBPS,
		})
	}
	return h.responder.Result(c, h.logger, views, err)
}
