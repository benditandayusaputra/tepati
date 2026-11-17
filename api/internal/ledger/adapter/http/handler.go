package http

import (
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

const (
	dateLayout  = "2006-01-02"
	monthLayout = "2006-01"
)

type Handler struct {
	service   *usecase.Service
	auth      *authhttp.Handler
	responder httpx.Responder
	logger    *slog.Logger
}

func NewHandler(service *usecase.Service, auth *authhttp.Handler, responder httpx.Responder, logger *slog.Logger) *Handler {
	return &Handler{service: service, auth: auth, responder: responder, logger: logger}
}

func (h *Handler) Register(router fiber.Router) {
	group := router.Group("/ledger", h.auth.RequireSession)
	group.Get("/book", h.book)
	group.Post("/book", h.enable)
	group.Get("/accounts", h.accounts)
	group.Get("/entries", h.entries)
	group.Get("/entries/:id", h.entry)
	group.Post("/entries", h.manual)
	group.Post("/entries/:id/reverse", h.reverse)
	group.Post("/transactions", h.quick)
	group.Post("/opening", h.opening)
	group.Get("/account-ledger", h.ledger)
	group.Get("/trial-balance", h.trialBalance)
	group.Get("/statements", h.statements)
	group.Post("/statements/issue", h.issueStatement)
	group.Get("/partners", h.partners)
	group.Post("/periods", h.closePeriod)
	group.Post("/price-check", h.priceCheck)
	h.registerInventory(group)
	h.registerAssets(group)
}

func actorOf(c fiber.Ctx) usecase.Actor {
	principal, _ := authhttp.PrincipalOf(c)
	return usecase.Actor{UserID: principal.UserID}
}

func idOf(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, kernel.ErrNotFound
	}
	return id, nil
}

func parseDate(value, field string) (time.Time, error) {
	date, err := time.Parse(dateLayout, value)
	if err != nil {
		return time.Time{}, kernel.Invalid(field, "DATE_INVALID")
	}
	return date, nil
}

func periodOf(c fiber.Ctx) (usecase.Period, error) {
	from, err := parseDate(c.Query("from"), "from")
	if err != nil {
		return usecase.Period{}, err
	}
	to, err := parseDate(c.Query("to"), "to")
	if err != nil || to.Before(from) {
		return usecase.Period{}, kernel.Invalid("to", "DATE_INVALID")
	}
	return usecase.Period{From: from, To: to}, nil
}

func (h *Handler) book(c fiber.Ctx) error {
	book, err := h.service.BookOf(c.Context(), actorOf(c))
	var rule kernel.RuleError
	if errors.As(err, &rule) && rule.Code == usecase.ErrBookNotActive.Code {
		return h.responder.OK(c, bookView{IsActive: false, Role: string(book.Role), Name: book.Name, Timezone: zoneName(book), Today: book.Today.Format(dateLayout)})
	}
	return h.responder.Result(c, h.logger, bookViewOf(book), err)
}

type enableBody struct {
	StartedOn      string `json:"started_on"`
	TaxpayerForm   string `json:"taxpayer_form"`
	Method         string `json:"depreciation_method"`
	Capitalization int64  `json:"capitalization_threshold"`
}

func (h *Handler) enable(c fiber.Ctx) error {
	var body enableBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	started, err := parseDate(body.StartedOn, "started_on")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input := usecase.EnableInput{StartedOn: started, TaxpayerForm: body.TaxpayerForm, Method: body.Method, Capitalization: body.Capitalization}
	return h.responder.Result(c, h.logger, fiber.Map{"active": true}, h.service.Enable(c.Context(), actorOf(c), input))
}

func (h *Handler) accounts(c fiber.Ctx) error {
	book, err := h.service.BookOf(c.Context(), actorOf(c))
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	views := make([]accountView, 0)
	for _, account := range domain.AccountsFor(book.Role) {
		views = append(views, accountView{Code: account.Code, Name: account.Name, Group: string(account.Group)})
	}
	return h.responder.OK(c, views)
}

func (h *Handler) entries(c fiber.Ctx) error {
	period, err := periodOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	entries, err := h.service.Entries(c.Context(), actorOf(c), period)
	views := make([]entryView, 0, len(entries))
	for _, entry := range entries {
		views = append(views, entryViewOf(usecase.EntryView{EntryRecord: entry}))
	}
	return h.responder.Result(c, h.logger, views, err)
}

func (h *Handler) entry(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	entry, err := h.service.Entry(c.Context(), actorOf(c), id)
	return h.responder.Result(c, h.logger, entryViewOf(entry), err)
}

type manualBody struct {
	Date        string     `json:"date"`
	Description string     `json:"description"`
	Lines       []lineBody `json:"lines"`
}

type lineBody struct {
	Account string `json:"account"`
	Debit   int64  `json:"debit"`
	Credit  int64  `json:"credit"`
}

func (h *Handler) manual(c fiber.Ctx) error {
	var body manualBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	date, err := parseDate(body.Date, "date")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	lines := make([]domain.Line, 0, len(body.Lines))
	for _, line := range body.Lines {
		lines = append(lines, domain.Line{Account: line.Account, Debit: line.Debit, Credit: line.Credit})
	}
	id, err := h.service.PostManual(c.Context(), actorOf(c), usecase.ManualInput{Date: date, Description: body.Description, Lines: lines})
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

func (h *Handler) reverse(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	reversalID, err := h.service.Reverse(c.Context(), actorOf(c), id)
	return h.responder.Result(c, h.logger, fiber.Map{"id": reversalID}, err)
}

type quickBody struct {
	Type          string     `json:"type"`
	Amount        int64      `json:"amount"`
	Date          string     `json:"date"`
	Description   string     `json:"description"`
	Account       string     `json:"account"`
	CashAccount   string     `json:"cash_account"`
	TargetAccount string     `json:"target_account"`
	PartnershipID *uuid.UUID `json:"partnership_id"`
}

func (h *Handler) quick(c fiber.Ctx) error {
	var body quickBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	date, err := parseDate(body.Date, "date")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input := usecase.QuickInput{
		Type: body.Type, Amount: body.Amount, Date: date, Description: body.Description, Account: body.Account,
		CashAccount: body.CashAccount, TargetAccount: body.TargetAccount, PartnershipID: body.PartnershipID,
	}
	id, err := h.service.PostQuick(c.Context(), actorOf(c), input)
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

func (h *Handler) opening(c fiber.Ctx) error {
	var body struct {
		Amounts map[string]int64 `json:"amounts"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	id, err := h.service.PostOpening(c.Context(), actorOf(c), body.Amounts)
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

func (h *Handler) closePeriod(c fiber.Ctx) error {
	var body struct {
		Month string `json:"month"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	month, err := time.Parse(monthLayout, body.Month)
	if err != nil {
		return h.responder.Error(c, h.logger, kernel.Invalid("month", "DATE_INVALID"))
	}
	return h.responder.Result(c, h.logger, fiber.Map{"month": body.Month}, h.service.ClosePeriod(c.Context(), actorOf(c), month))
}

func (h *Handler) partners(c fiber.Ctx) error {
	period, err := periodOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	profits, err := h.service.PartnerProfits(c.Context(), actorOf(c), period)
	views := make([]partnerView, 0, len(profits))
	for _, profit := range profits {
		views = append(views, partnerView{PartnershipID: profit.PartnershipID, Name: profit.Name, Sales: profit.Sales, Profit: profit.Profit, MarginPermil: profit.MarginPermil})
	}
	return h.responder.Result(c, h.logger, views, err)
}

func queryInt(c fiber.Ctx, name string) int {
	value, err := strconv.Atoi(c.Query(name))
	if err != nil {
		return 0
	}
	return value
}
