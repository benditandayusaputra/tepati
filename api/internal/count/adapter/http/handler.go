package http

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/count/domain"
	"github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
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
	group := router.Group("/counts", h.auth.RequireSession)
	group.Get("/", h.list)
	group.Get("/sheet/:id", h.sheet)
	group.Post("/", h.record)
	group.Get("/:id", h.get)
	group.Post("/:id/confirm", h.confirm)
	group.Post("/:id/reject", h.reject)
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

func (h *Handler) list(c fiber.Ctx) error {
	var partnershipID *uuid.UUID
	if id, err := uuid.Parse(c.Query("mitra")); err == nil {
		partnershipID = &id
	}
	counts, orgID, err := h.service.List(c.Context(), actorOf(c), partnershipID)
	views := make([]summaryView, 0, len(counts))
	for _, count := range counts {
		views = append(views, summaryViewOf(count, orgID))
	}
	return h.responder.Result(c, h.logger, views, err)
}

func (h *Handler) sheet(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	sheet, err := h.service.Sheet(c.Context(), actorOf(c), id)
	return h.responder.Result(c, h.logger, sheetViewOf(sheet), err)
}

type lineRequest struct {
	ProductID    uuid.UUID `json:"product_id"`
	ExpectedQty  int       `json:"expected_qty"`
	RemainingQty int       `json:"remaining_qty"`
	ReturnedQty  int       `json:"returned_qty"`
	ReturnReason string    `json:"return_reason"`
	ReturnNote   string    `json:"return_note"`
}

type recordRequest struct {
	PartnershipID  uuid.UUID     `json:"partnership_id"`
	OccurredAt     *time.Time    `json:"occurred_at"`
	NoteKind       string        `json:"note_kind"`
	Lines          []lineRequest `json:"lines"`
	IdempotencyKey string        `json:"idempotency_key"`
}

func (h *Handler) record(c fiber.Ctx) error {
	var request recordRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	lines := make([]usecase.LineInput, 0, len(request.Lines))
	for _, line := range request.Lines {
		lines = append(lines, usecase.LineInput(line))
	}
	id, err := h.service.Record(c.Context(), actorOf(c), usecase.RecordInput{
		PartnershipID: request.PartnershipID, OccurredAt: request.OccurredAt, NoteKind: request.NoteKind, Lines: lines,
		IdempotencyKey: request.IdempotencyKey,
	})
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

func (h *Handler) get(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	detail, err := h.service.Get(c.Context(), actorOf(c), id)
	return h.responder.Result(c, h.logger, detailViewOf(detail), err)
}

func (h *Handler) confirm(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.Confirm(c.Context(), actorOf(c), id))
}

type rejectRequest struct {
	Reason          string           `json:"reason"`
	Note            string           `json:"note"`
	Proposal        map[string]int64 `json:"proposal"`
	EvidenceFileIDs []uuid.UUID      `json:"evidence_file_ids"`
}

func (h *Handler) reject(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var request rejectRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.Reject(c.Context(), actorOf(c), id, usecase.RejectInput(request)))
}

type summaryView struct {
	ID            uuid.UUID `json:"id"`
	Number        string    `json:"number"`
	Status        string    `json:"status"`
	RecorderSide  string    `json:"recorder_side"`
	OccurredAt    time.Time `json:"occurred_at"`
	PartnershipID uuid.UUID `json:"partnership_id"`
	PartnerName   string    `json:"partner_name"`
	SoldQty       int       `json:"sold_qty"`
}

func summaryViewOf(count usecase.CountRecord, orgID uuid.UUID) summaryView {
	partner := count.ConsignorName
	if orgID == count.ConsignorID {
		partner = count.StoreName
	}
	return summaryView{
		ID: count.ID, Number: count.Number, Status: count.Status, RecorderSide: count.RecorderSide, OccurredAt: count.OccurredAt,
		PartnershipID: count.PartnershipID, PartnerName: partner, SoldQty: count.SoldQty,
	}
}

type termsView struct {
	PricingModel  string `json:"pricing_model"`
	RetailPrice   int64  `json:"retail_price"`
	DepositPrice  int64  `json:"deposit_price"`
	CommissionBPS int    `json:"commission_bps"`
}

type sheetLineView struct {
	ProductID         uuid.UUID `json:"product_id"`
	ProductName       string    `json:"product_name"`
	SKU               string    `json:"sku"`
	Unit              string    `json:"unit"`
	Recorded          int       `json:"recorded_qty"`
	Terms             termsView `json:"terms"`
	StoreFaultClosure string    `json:"store_fault_closure"`
}

type sheetView struct {
	PartnershipID   uuid.UUID       `json:"partnership_id"`
	PartnerName     string          `json:"partner_name"`
	MySide          string          `json:"my_side"`
	Schedule        string          `json:"settlement_schedule"`
	PendingWaybills int             `json:"pending_waybills"`
	Lines           []sheetLineView `json:"lines"`
}

func sheetViewOf(sheet usecase.Sheet) sheetView {
	partner := sheet.Partnership.ConsignorName
	if sheet.MySide == domain.SideConsignor {
		partner = sheet.Partnership.StoreName
	}
	lines := make([]sheetLineView, 0, len(sheet.Lines))
	for _, line := range sheet.Lines {
		lines = append(lines, sheetLineView{
			ProductID: line.ProductID, ProductName: line.ProductName, SKU: line.SKU, Unit: line.Unit, Recorded: line.Recorded,
			Terms: termsView(line.Terms), StoreFaultClosure: line.StoreFault,
		})
	}
	return sheetView{
		PartnershipID: sheet.Partnership.ID, PartnerName: partner, MySide: sheet.MySide, Schedule: sheet.Partnership.Schedule,
		PendingWaybills: sheet.PendingWaybills, Lines: lines,
	}
}

type lineView struct {
	ProductID   uuid.UUID `json:"product_id"`
	ProductName string    `json:"product_name"`
	Unit        string    `json:"unit"`
	Recorded    int       `json:"recorded_qty"`
	Remaining   int       `json:"remaining_qty"`
	Returned    int       `json:"returned_qty"`
	Sold        int       `json:"sold_qty"`
	Reason      string    `json:"return_reason"`
	Gross       int64     `json:"gross_amount"`
	Store       int64     `json:"store_amount"`
	Consignor   int64     `json:"consignor_amount"`
}

type detailView struct {
	summaryView
	MySide           string     `json:"my_side"`
	ConsignorName    string     `json:"consignor_name"`
	StoreName        string     `json:"store_name"`
	StoreTimezone    string     `json:"store_timezone"`
	NoteKind         string     `json:"note_kind"`
	ConfirmMethod    string     `json:"confirm_method"`
	Lines            []lineView `json:"lines"`
	Gross            int64      `json:"gross_amount"`
	Store            int64      `json:"store_amount"`
	Consignor        int64      `json:"consignor_amount"`
	SettlementID     *uuid.UUID `json:"settlement_id"`
	SettlementNumber string     `json:"settlement_number"`
	CanDecide        bool       `json:"can_decide"`
	DeemedAt         *time.Time `json:"deemed_at"`
}

func detailViewOf(detail usecase.Detail) detailView {
	count := detail.Count
	view := detailView{
		summaryView: summaryViewOf(count, count.StoreID), MySide: detail.MySide, ConsignorName: count.ConsignorName,
		StoreName: count.StoreName, NoteKind: count.NoteKind, ConfirmMethod: count.ConfirmMethod, Lines: []lineView{},
		Gross: detail.Total.Gross, Store: detail.Total.Store, Consignor: detail.Total.Consignor, CanDecide: detail.CanDecide,
		DeemedAt: detail.DeemedAt,
	}
	if count.StoreZone != nil {
		view.StoreTimezone = count.StoreZone.String()
	}
	for _, line := range detail.Lines {
		view.Lines = append(view.Lines, lineView{
			ProductID: line.ProductID, ProductName: line.ProductName, Unit: line.Unit, Recorded: line.Recorded, Remaining: line.Remaining,
			Returned: line.Returned, Sold: line.Sold, Reason: line.Reason, Gross: line.Money.Gross, Store: line.Money.Store,
			Consignor: line.Money.Consignor,
		})
	}
	if detail.Settlement != nil {
		view.SettlementID, view.SettlementNumber = &detail.Settlement.ID, detail.Settlement.Number
	}
	return view
}
