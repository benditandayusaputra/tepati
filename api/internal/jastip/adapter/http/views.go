package http

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

type sessionView struct {
	ID               uuid.UUID `json:"id"`
	Code             string    `json:"code"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	JastiperName     string    `json:"jastiper_name"`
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
	ShippingEstimate int64     `json:"shipping_estimate"`
	ShippingCap      int64     `json:"shipping_cap"`
	DepositBPS       int64     `json:"deposit_bps"`
	OrderQuota       int       `json:"order_quota"`
	Status           string    `json:"status"`
}

func sessionViewOf(session usecase.Session) sessionView {
	return sessionView{
		ID: session.ID, Code: session.Code, Title: session.Title, Description: session.Description, JastiperName: session.JastiperName,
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
		items = append(items, itemView{ID: item.ID, Name: item.Name, Place: item.Place, Estimate: item.Estimate})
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
	return h.responder.Result(c, h.logger, fiber.Map{"detail": publicViewOf(view), "orders": summariesOf(orders)}, err)
}

func (h *Handler) myOrders(c fiber.Ctx) error {
	orders, err := h.service.BuyerOrders(c.Context(), actorOf(c))
	return h.responder.Result(c, h.logger, summariesOf(orders), err)
}

type lineView struct {
	ID            uuid.UUID  `json:"id"`
	Name          string     `json:"name"`
	Qty           int64      `json:"qty"`
	Estimate      int64      `json:"estimate"`
	Cap           int64      `json:"cap"`
	Status        string     `json:"status"`
	BoughtQty     int64      `json:"bought_qty"`
	LineTotal     int64      `json:"line_total"`
	ApprovalTotal *int64     `json:"approval_total"`
	ApprovalDueAt *time.Time `json:"approval_due_at"`
	Note          string     `json:"note"`
}

type paymentView struct {
	ID     uuid.UUID `json:"id"`
	Kind   string    `json:"kind"`
	Amount int64     `json:"amount"`
	Method string    `json:"method"`
	Status string    `json:"status"`
}

type orderView struct {
	ID          uuid.UUID     `json:"id"`
	Number      string        `json:"number"`
	Status      string        `json:"status"`
	Session     sessionView   `json:"session"`
	BuyerName   string        `json:"buyer_name"`
	Scheme      string        `json:"scheme"`
	Estimate    int64         `json:"estimate_total"`
	Max         int64         `json:"max_total"`
	Upfront     int64         `json:"upfront"`
	BillNumber  string        `json:"bill_number"`
	Bill        any           `json:"bill"`
	IsApproved  bool          `json:"is_bill_approved"`
	Courier     string        `json:"courier"`
	Tracking    string        `json:"tracking"`
	IsShipped   bool          `json:"is_shipped"`
	IsReceived  bool          `json:"is_received"`
	RefundDueAt *time.Time    `json:"refund_due_at"`
	IsOverdue   bool          `json:"is_refund_overdue"`
	Lines       []lineView    `json:"lines"`
	Payments    []paymentView `json:"payments"`
	PaidNet     int64         `json:"paid_net"`
	Obligation  int64         `json:"obligation"`
	RefundOwed  int64         `json:"refund_owed"`
	Review      any           `json:"review"`
	IsBuyer     bool          `json:"is_buyer"`
}

func (h *Handler) order(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	view, err := h.service.OrderFor(c.Context(), actorOf(c), id)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.OK(c, orderViewOf(view))
}

func orderViewOf(view usecase.OrderView) orderView {
	order := view.Order
	result := orderView{
		ID: order.ID, Number: order.Number, Status: order.Status, Session: sessionViewOf(order.Session), BuyerName: order.BuyerName,
		Scheme: order.Scheme, Estimate: order.Estimate.Total, Max: order.Estimate.Max, Upfront: order.Estimate.Upfront,
		BillNumber: order.BillNumber, IsApproved: order.BillApproved != nil, Courier: order.Courier, Tracking: order.Tracking,
		IsShipped: order.ShippedAt != nil, IsReceived: order.ReceivedAt != nil, RefundDueAt: order.RefundDueAt, IsOverdue: order.RefundOverdue != nil,
		PaidNet: view.PaidNet, Obligation: view.Obligation, RefundOwed: view.RefundOwed, IsBuyer: view.IsBuyer,
		Lines: make([]lineView, 0, len(order.Lines)), Payments: make([]paymentView, 0, len(view.Payments)),
	}
	if order.Bill != nil {
		result.Bill = fiber.Map{"goods": order.Bill.Goods, "fee": order.Bill.Fee, "shipping": order.Bill.Shipping, "total": order.Bill.Total}
	}
	if view.Review != nil {
		result.Review = fiber.Map{"rating": view.Review.Rating, "comment": view.Review.Comment}
	}
	for _, line := range order.Lines {
		result.Lines = append(result.Lines, lineView{
			ID: line.ID, Name: line.Name, Qty: line.Qty, Estimate: line.Estimate, Cap: line.Cap, Status: line.Status, BoughtQty: line.BoughtQty,
			LineTotal: line.LineTotal, ApprovalTotal: line.ApprovalTotal, ApprovalDueAt: line.ApprovalDueAt, Note: line.Note,
		})
	}
	for _, payment := range view.Payments {
		result.Payments = append(result.Payments, paymentView{ID: payment.ID, Kind: payment.Kind, Amount: payment.Amount, Method: payment.Method, Status: payment.Status})
	}
	return result
}
