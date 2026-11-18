package http

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

type sessionView struct {
	ID               uuid.UUID `json:"id"`
	Code             string    `json:"code"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	JastiperName     string    `json:"jastiper_name"`
	JastiperSlug     string    `json:"jastiper_slug"`
	Timezone         string    `json:"timezone"`
	OrderDeadline    time.Time `json:"order_deadline"`
	ShopStart        time.Time `json:"shop_start"`
	ShopEnd          time.Time `json:"shop_end"`
	ArriveFrom       string    `json:"arrive_from"`
	ArriveTo         string    `json:"arrive_to"`
	Handover         string    `json:"handover"`
	Schemes          []string  `json:"schemes"`
	FeeModel         string    `json:"fee_model"`
	FeeBPS           int64     `json:"fee_bps"`
	ShippingModel    string    `json:"shipping_model"`
	ShippingFlat     int64     `json:"shipping_flat"`
	ShippingEstimate int64     `json:"shipping_estimate"`
	ShippingCap      int64     `json:"shipping_cap"`
	DepositBPS       int64     `json:"deposit_bps"`
	OrderQuota       int       `json:"order_quota"`
	UnitQuota        int       `json:"unit_quota"`
	Status           string    `json:"status"`
}

func sessionViewOf(session usecase.Session) sessionView {
	return sessionView{
		ID: session.ID, Code: session.Code, Title: session.Title, Description: session.Description, JastiperName: session.JastiperName,
		JastiperSlug: session.JastiperSlug, ShippingFlat: session.Terms.ShippingFlat, UnitQuota: session.UnitQuota,
		Timezone: session.Zone.String(), OrderDeadline: session.OrderDeadline, ShopStart: session.ShopStart, ShopEnd: session.ShopEnd,
		ArriveFrom: session.ArriveFrom.Format(dateLayout), ArriveTo: session.ArriveTo.Format(dateLayout), Handover: session.Handover,
		Schemes: session.Schemes, FeeModel: session.Terms.FeeModel, FeeBPS: session.Terms.FeeBPS, ShippingModel: session.Terms.ShippingModel,
		ShippingEstimate: session.Terms.ShippingEstimate, ShippingCap: session.Terms.ShippingCap, DepositBPS: session.Terms.DepositBPS,
		OrderQuota: session.OrderQuota, Status: session.Status,
	}
}

type itemView struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Place    string    `json:"place"`
	Estimate int64     `json:"estimate"`
	Limit    int       `json:"per_buyer_limit"`
}

type publicView struct {
	Session    sessionView `json:"session"`
	Items      []itemView  `json:"items"`
	Limit      int64       `json:"trust_limit"`
	Held       int64       `json:"trust_held"`
	IsFrozen   bool        `json:"is_frozen"`
	IsOpen     bool        `json:"is_open"`
	OrdersLeft int         `json:"orders_left"`
	UnitsLeft  int         `json:"units_left"`
}

func publicViewOf(view usecase.PublicSession) publicView {
	items := make([]itemView, 0, len(view.Items))
	for _, item := range view.Items {
		items = append(items, itemView{ID: item.ID, Name: item.Name, Place: item.Place, Estimate: item.Estimate, Limit: item.PerBuyerLimit})
	}
	return publicView{
		Session: sessionViewOf(view.Session), Items: items, Limit: view.Limit, Held: view.Held, IsFrozen: view.IsFrozen,
		IsOpen: view.IsOpen, OrdersLeft: view.OrdersLeft, UnitsLeft: view.UnitsLeft,
	}
}

func (h *Handler) public(c fiber.Ctx) error {
	view, err := h.service.Public(c.Context(), c.Params("code"))
	return h.responder.Result(c, h.logger, publicViewOf(view), err)
}

type summaryView struct {
	ID        uuid.UUID `json:"id"`
	Number    string    `json:"number"`
	Status    string    `json:"status"`
	Estimate  int64     `json:"estimate_total"`
	BillTotal *int64    `json:"bill_total"`
	Name      string    `json:"name"`
}

func summariesOf(orders []usecase.OrderSummary) []summaryView {
	views := make([]summaryView, 0, len(orders))
	for _, order := range orders {
		views = append(views, summaryView{ID: order.ID, Number: order.Number, Status: order.Status, Estimate: order.Estimate, BillTotal: order.BillTotal, Name: order.Name})
	}
	return views
}

func (h *Handler) dashboard(c fiber.Ctx) error {
	dashboard, err := h.service.Dashboard(c.Context(), actorOf(c))
	sessions := make([]sessionView, 0, len(dashboard.Sessions))
	for _, session := range dashboard.Sessions {
		sessions = append(sessions, sessionViewOf(session))
	}
	return h.responder.Result(c, h.logger, fiber.Map{"trust_limit": dashboard.Limit, "trust_held": dashboard.Held, "is_frozen": dashboard.IsFrozen, "sessions": sessions}, err)
}

func (h *Handler) session(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	view, orders, err := h.service.SessionDetail(c.Context(), actorOf(c), id)
	return h.responder.Result(c, h.logger, fiber.Map{"detail": publicViewOf(view), "orders": summariesOf(orders), "actions": sessionActionsViewOf(view.Actions)}, err)
}

func (h *Handler) myOrders(c fiber.Ctx) error {
	orders, err := h.service.BuyerOrders(c.Context(), actorOf(c))
	views := make([]runningOrderView, 0, len(orders))
	for _, order := range orders {
		views = append(views, runningOrderView(order))
	}
	return h.responder.Result(c, h.logger, views, err)
}

type sessionActionsView struct {
	CanAdjust bool `json:"can_adjust"`
	CanClose  bool `json:"can_close"`
	CanCancel bool `json:"can_cancel"`
}

func sessionActionsViewOf(actions domain.SessionActions) sessionActionsView {
	return sessionActionsView(actions)
}
