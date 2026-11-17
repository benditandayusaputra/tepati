package http

import (
	"context"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/proxysign"
)

const dateLayout = "2006-01-02"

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
	router.Get("/public/jastip", h.openSessions)
	router.Get("/public/jastip/:code", h.public)
	router.Get("/public/jastipers/:slug", h.jastiper)
	group := router.Group("/jastip", h.auth.RequireSession)
	group.Get("/dashboard", h.dashboard)
	group.Get("/my-orders", h.myOrders)
	group.Post("/sessions", h.createSession)
	group.Get("/sessions/:id", h.session)
	group.Post("/sessions/:id/items", h.addItem)
	group.Post("/sessions/:id/open", h.open)
	group.Post("/orders", h.placeOrder)
	group.Post("/quote", h.quote)
	group.Get("/orders/:id", h.order)
	group.Post("/orders/:id/pay", h.payment(h.service.Pay))
	group.Post("/orders/:id/refunds", h.payment(h.service.RecordRefund))
	group.Post("/orders/:id/bill", h.issueBill)
	group.Post("/orders/:id/bill/approve", h.simple(h.service.ApproveBill))
	group.Post("/orders/:id/ship", h.ship)
	group.Post("/orders/:id/receive", h.simple(h.service.Receive))
	group.Post("/orders/:id/review", h.review)
	group.Post("/payments/:id/confirm", h.simple(h.service.ConfirmPayment))
	group.Post("/refunds/:id/confirm", h.simple(h.service.ConfirmRefund))
	group.Post("/lines/:id/shopping", h.shopping)
	group.Post("/lines/:id/approve", h.simple(h.service.Approve))
	group.Post("/lines/:id/decline", h.simple(h.service.Decline))
}

func actorOf(c fiber.Ctx) usecase.Actor {
	principal, _ := authhttp.PrincipalOf(c)
	return usecase.Actor{UserID: principal.UserID}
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

func idOf(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, kernel.ErrNotFound
	}
	return id, nil
}

func (h *Handler) simple(apply func(context.Context, usecase.Actor, uuid.UUID) error) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := idOf(c)
		if err != nil {
			return h.responder.Error(c, h.logger, err)
		}
		return h.responder.Result(c, h.logger, fiber.Map{"id": id}, apply(c.Context(), actorOf(c), id))
	}
}

type sessionBody struct {
	Title            string   `json:"title"`
	Description      string   `json:"description"`
	OrderDeadline    string   `json:"order_deadline"`
	ShopStart        string   `json:"shop_start"`
	ShopEnd          string   `json:"shop_end"`
	ArriveFrom       string   `json:"arrive_from"`
	ArriveTo         string   `json:"arrive_to"`
	Handover         string   `json:"handover"`
	ShippingModel    string   `json:"shipping_model"`
	ShippingFlat     int64    `json:"shipping_flat"`
	ShippingEstimate int64    `json:"shipping_estimate"`
	ShippingCap      int64    `json:"shipping_cap"`
	FeeModel         string   `json:"fee_model"`
	FeeBPS           int64    `json:"fee_bps"`
	FeePerUnit       int64    `json:"fee_per_unit"`
	FeeMinimum       int64    `json:"fee_minimum"`
	Schemes          []string `json:"schemes"`
	DepositBPS       int64    `json:"deposit_bps"`
	ApprovalMinutes  int      `json:"approval_minutes"`
	CompensationBPS  int64    `json:"compensation_bps"`
	OrderQuota       int      `json:"order_quota"`
	UnitQuota        int      `json:"unit_quota"`
}

func (b sessionBody) input() (usecase.SessionInput, error) {
	times := map[string]string{"order_deadline": b.OrderDeadline, "shop_start": b.ShopStart, "shop_end": b.ShopEnd}
	parsed := map[string]time.Time{}
	for field, value := range times {
		at, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return usecase.SessionInput{}, kernel.Invalid(field, "DATE_INVALID")
		}
		parsed[field] = at
	}
	arriveFrom, errFrom := time.Parse(dateLayout, b.ArriveFrom)
	arriveTo, errTo := time.Parse(dateLayout, b.ArriveTo)
	if errFrom != nil || errTo != nil {
		return usecase.SessionInput{}, kernel.Invalid("arrive_from", "DATE_INVALID")
	}
	return usecase.SessionInput{
		SessionInput: domain.SessionInput{
			Title: b.Title, OrderDeadline: parsed["order_deadline"], ShopStart: parsed["shop_start"], ShopEnd: parsed["shop_end"],
			ArriveFrom: arriveFrom, ArriveTo: arriveTo, Handover: b.Handover, Schemes: b.Schemes, OrderQuota: b.OrderQuota, UnitQuota: b.UnitQuota,
			Terms: domain.Terms{
				FeeModel: b.FeeModel, FeeBPS: b.FeeBPS, FeePerUnit: b.FeePerUnit, FeeMinimum: b.FeeMinimum, ShippingModel: b.ShippingModel,
				ShippingFlat: b.ShippingFlat, ShippingEstimate: b.ShippingEstimate, ShippingCap: b.ShippingCap, DepositBPS: b.DepositBPS,
				CompensationBPS: b.CompensationBPS,
			},
		},
		Description: b.Description, ApprovalMinutes: b.ApprovalMinutes,
	}, nil
}

func (h *Handler) createSession(c fiber.Ctx) error {
	var body sessionBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input, err := body.input()
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	id, err := h.service.CreateSession(c.Context(), actorOf(c), input)
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

func (h *Handler) addItem(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var body struct {
		Name          string `json:"name"`
		Place         string `json:"place"`
		Estimate      int64  `json:"estimate"`
		PerBuyerLimit int    `json:"per_buyer_limit"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	itemID, err := h.service.AddItem(c.Context(), actorOf(c), usecase.Item{SessionID: id, Name: body.Name, Place: body.Place, Estimate: body.Estimate, PerBuyerLimit: body.PerBuyerLimit})
	return h.responder.Result(c, h.logger, fiber.Map{"id": itemID}, err)
}

func (h *Handler) open(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.Open(c.Context(), h.signer(c), id))
}

type orderBody struct {
	Code    string `json:"code"`
	Scheme  string `json:"scheme"`
	Address string `json:"address"`
	Lines   []struct {
		ItemID uuid.UUID `json:"item_id"`
		Qty    int64     `json:"qty"`
		Cap    int64     `json:"cap"`
	} `json:"lines"`
}

func (b orderBody) input() usecase.OrderInput {
	input := usecase.OrderInput{Code: b.Code, Scheme: b.Scheme, Address: b.Address}
	for _, line := range b.Lines {
		input.Lines = append(input.Lines, usecase.OrderLineInput(line))
	}
	return input
}

func (h *Handler) placeOrder(c fiber.Ctx) error {
	var body orderBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	id, err := h.service.PlaceOrder(c.Context(), h.signer(c), body.input())
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

func (h *Handler) quote(c fiber.Ctx) error {
	var body orderBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	estimate, err := h.service.Quote(c.Context(), body.input())
	view := fiber.Map{"goods": estimate.Goods, "fee": estimate.Fee, "shipping": estimate.Shipping, "total": estimate.Total, "max": estimate.Max, "upfront": estimate.Upfront}
	return h.responder.Result(c, h.logger, view, err)
}

func (h *Handler) payment(apply func(context.Context, usecase.Actor, usecase.PaymentInput) (uuid.UUID, error)) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := idOf(c)
		if err != nil {
			return h.responder.Error(c, h.logger, err)
		}
		var body struct {
			Method      string     `json:"method"`
			ProofFileID *uuid.UUID `json:"proof_file_id"`
		}
		if err := httpx.DecodeStrict(c, &body); err != nil {
			return h.responder.Error(c, h.logger, err)
		}
		paymentID, err := apply(c.Context(), actorOf(c), usecase.PaymentInput{OrderID: id, Method: body.Method, ProofFileID: body.ProofFileID})
		return h.responder.Result(c, h.logger, fiber.Map{"id": paymentID}, err)
	}
}

func (h *Handler) issueBill(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var body struct {
		Shipping int64 `json:"shipping"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.IssueBill(c.Context(), actorOf(c), id, body.Shipping))
}

func (h *Handler) ship(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var body struct {
		Courier  string `json:"courier"`
		Tracking string `json:"tracking"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.Ship(c.Context(), actorOf(c), id, body.Courier, body.Tracking))
}

func (h *Handler) review(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var body struct {
		Rating  int    `json:"rating"`
		Comment string `json:"comment"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.ReviewOrder(c.Context(), actorOf(c), id, usecase.Review{Rating: body.Rating, Comment: body.Comment}))
}

func (h *Handler) shopping(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var body struct {
		IsBought      bool       `json:"is_bought"`
		Qty           int64      `json:"qty"`
		Total         int64      `json:"total"`
		ReceiptFileID *uuid.UUID `json:"receipt_file_id"`
		Note          string     `json:"note"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input := usecase.ShoppingInput{LineID: id, IsBought: body.IsBought, Qty: body.Qty, Total: body.Total, ReceiptFileID: body.ReceiptFileID, Note: body.Note}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.RecordShopping(c.Context(), actorOf(c), input))
}
