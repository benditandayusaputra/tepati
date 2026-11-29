package http

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

type jastiperOrderView struct {
	ID              uuid.UUID  `json:"id"`
	Number          string     `json:"number"`
	Status          string     `json:"status"`
	SessionID       uuid.UUID  `json:"session_id"`
	SessionTitle    string     `json:"session_title"`
	BuyerName       string     `json:"buyer_name"`
	EstimateTotal   int64      `json:"estimate_total"`
	BillTotal       *int64     `json:"bill_total"`
	AgreedAt        time.Time  `json:"agreed_at"`
	RefundDueAt     *time.Time `json:"refund_due_at"`
	IsRefundOverdue bool       `json:"is_refund_overdue"`
	PendingPayments int        `json:"pending_payments"`
	Held            int64      `json:"held"`
}

type refundOwedView struct {
	OrderID   uuid.UUID  `json:"order_id"`
	Number    string     `json:"number"`
	BuyerName string     `json:"buyer_name"`
	Amount    int64      `json:"amount"`
	DueAt     *time.Time `json:"due_at"`
	IsOverdue bool       `json:"is_overdue"`
}

type paymentRowView struct {
	paymentView
	OrderID      uuid.UUID `json:"order_id"`
	OrderNumber  string    `json:"order_number"`
	BuyerName    string    `json:"buyer_name"`
	SessionTitle string    `json:"session_title"`
}

type moneyView struct {
	RefundsOwed []refundOwedView    `json:"refunds_owed"`
	Payments    []paymentRowView    `json:"payments"`
	HeldOrders  []jastiperOrderView `json:"held_orders"`
}

type shoppingLineView struct {
	ID            uuid.UUID  `json:"id"`
	OrderID       uuid.UUID  `json:"order_id"`
	OrderNumber   string     `json:"order_number"`
	OrderStatus   string     `json:"order_status"`
	BuyerName     string     `json:"buyer_name"`
	Place         string     `json:"place"`
	Name          string     `json:"name"`
	Status        string     `json:"status"`
	Qty           int64      `json:"qty"`
	BoughtQty     int64      `json:"bought_qty"`
	Cap           int64      `json:"cap"`
	LineTotal     int64      `json:"line_total"`
	ApprovalTotal *int64     `json:"approval_total"`
	ApprovalDueAt *time.Time `json:"approval_due_at"`
	Note          string     `json:"note"`
}

type shoppingView struct {
	Session         sessionView        `json:"session"`
	IsRecordingOpen bool               `json:"is_recording_open"`
	Lines           []shoppingLineView `json:"lines"`
}

func (h *Handler) jastiperOrders(c fiber.Ctx) error {
	orders, err := h.service.JastiperOrders(c.Context(), actorOf(c))
	return h.responder.Result(c, h.logger, jastiperOrderViewsOf(orders), err)
}

func (h *Handler) money(c fiber.Ctx) error {
	money, err := h.service.Money(c.Context(), actorOf(c))
	return h.responder.Result(c, h.logger, moneyView{
		RefundsOwed: refundsOwedViewOf(money.RefundsOwed), Payments: paymentRowsViewOf(money.Payments),
		HeldOrders: jastiperOrderViewsOf(money.HeldOrders),
	}, err)
}

func (h *Handler) shoppingList(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	list, err := h.service.ShoppingList(c.Context(), actorOf(c), id)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	lines := make([]shoppingLineView, 0, len(list.Lines))
	for _, line := range list.Lines {
		lines = append(lines, shoppingLineView(line))
	}
	return h.responder.OK(c, shoppingView{Session: sessionViewOf(list.Session), IsRecordingOpen: list.IsRecordingOpen, Lines: lines})
}

func jastiperOrderViewsOf(orders []usecase.JastiperOrder) []jastiperOrderView {
	views := make([]jastiperOrderView, 0, len(orders))
	for _, order := range orders {
		views = append(views, jastiperOrderView{
			ID: order.ID, Number: order.Number, Status: order.Status, SessionID: order.SessionID, SessionTitle: order.SessionTitle,
			BuyerName: order.BuyerName, EstimateTotal: order.EstimateTotal, BillTotal: order.BillTotal, AgreedAt: order.AgreedAt,
			RefundDueAt: order.RefundDueAt, IsRefundOverdue: order.IsRefundOverdue, PendingPayments: order.PendingPayments, Held: order.Held,
		})
	}
	return views
}

func refundsOwedViewOf(owed []usecase.OrderView) []refundOwedView {
	views := make([]refundOwedView, 0, len(owed))
	for _, view := range owed {
		order := view.Order
		views = append(views, refundOwedView{
			OrderID: order.ID, Number: order.Number, BuyerName: order.BuyerName, Amount: view.RefundOwed,
			DueAt: order.RefundDueAt, IsOverdue: order.RefundOverdue != nil,
		})
	}
	return views
}

func paymentRowsViewOf(payments []usecase.PaymentRow) []paymentRowView {
	views := make([]paymentRowView, 0, len(payments))
	for _, row := range payments {
		views = append(views, paymentRowView{
			paymentView: paymentViewOf(row.Payment), OrderID: row.OrderID, OrderNumber: row.OrderNumber,
			BuyerName: row.BuyerName, SessionTitle: row.SessionTitle,
		})
	}
	return views
}
