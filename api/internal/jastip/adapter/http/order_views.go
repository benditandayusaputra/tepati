package http

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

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
	ID           uuid.UUID  `json:"id"`
	Kind         string     `json:"kind"`
	Amount       int64      `json:"amount"`
	Method       string     `json:"method"`
	Status       string     `json:"status"`
	ProofFileID  *uuid.UUID `json:"proof_file_id"`
	RejectReason string     `json:"reject_reason"`
	CreatedAt    time.Time  `json:"created_at"`
	ReviewedAt   *time.Time `json:"reviewed_at"`
}

type billView struct {
	Goods    int64 `json:"goods"`
	Fee      int64 `json:"fee"`
	Shipping int64 `json:"shipping"`
	Total    int64 `json:"total"`
}

type reviewView struct {
	Rating    int        `json:"rating"`
	Comment   string     `json:"comment"`
	CreatedAt time.Time  `json:"created_at"`
	Reply     string     `json:"reply"`
	RepliedAt *time.Time `json:"replied_at"`
	CanEdit   bool       `json:"can_edit"`
}

type defaultView struct {
	Fee          int64 `json:"fee"`
	Compensation int64 `json:"compensation"`
	Withheld     int64 `json:"withheld"`
	Refund       int64 `json:"refund"`
}

type actionsView struct {
	CancelKind     *string      `json:"cancel_kind"`
	LateFrom       *time.Time   `json:"late_from"`
	CanDefault     bool         `json:"can_default"`
	DefaultOpensAt *time.Time   `json:"default_opens_at"`
	DefaultPreview *defaultView `json:"default_preview"`
	CanReview      bool         `json:"can_review"`
	ReviewUntil    *time.Time   `json:"review_until"`
	CanReply       bool         `json:"can_reply"`
}

type orderView struct {
	ID                  uuid.UUID     `json:"id"`
	Number              string        `json:"number"`
	Status              string        `json:"status"`
	Session             sessionView   `json:"session"`
	BuyerName           string        `json:"buyer_name"`
	Scheme              string        `json:"scheme"`
	Estimate            int64         `json:"estimate_total"`
	Max                 int64         `json:"max_total"`
	Upfront             int64         `json:"upfront"`
	BillNumber          string        `json:"bill_number"`
	Bill                *billView     `json:"bill"`
	IsApproved          bool          `json:"is_bill_approved"`
	Courier             string        `json:"courier"`
	Tracking            string        `json:"tracking"`
	IsShipped           bool          `json:"is_shipped"`
	IsReceived          bool          `json:"is_received"`
	RefundDueAt         *time.Time    `json:"refund_due_at"`
	IsOverdue           bool          `json:"is_refund_overdue"`
	AgreedAt            time.Time     `json:"agreed_at"`
	UpfrontDueAt        *time.Time    `json:"upfront_due_at"`
	BillIssuedAt        *time.Time    `json:"bill_issued_at"`
	BillApprovedAt      *time.Time    `json:"bill_approved_at"`
	ShippedAt           *time.Time    `json:"shipped_at"`
	ReceivedAt          *time.Time    `json:"received_at"`
	EndedAt             *time.Time    `json:"ended_at"`
	CancelCode          *string       `json:"cancel_code"`
	CancelNote          string        `json:"cancel_note"`
	DefaultFee          int64         `json:"default_fee"`
	DefaultCompensation int64         `json:"default_compensation"`
	Lines               []lineView    `json:"lines"`
	Payments            []paymentView `json:"payments"`
	PaidNet             int64         `json:"paid_net"`
	Obligation          int64         `json:"obligation"`
	RefundOwed          int64         `json:"refund_owed"`
	Review              *reviewView   `json:"review"`
	IsBuyer             bool          `json:"is_buyer"`
	Actions             actionsView   `json:"actions"`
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
		AgreedAt: order.AgreedAt, UpfrontDueAt: order.UpfrontDueAt, BillIssuedAt: order.BillIssuedAt, BillApprovedAt: order.BillApproved,
		ShippedAt: order.ShippedAt, ReceivedAt: order.ReceivedAt, EndedAt: order.EndedAt, CancelCode: optionalText(order.CancelCode),
		CancelNote: order.CancelNote, DefaultFee: order.DefaultFee, DefaultCompensation: order.DefaultCompensation,
		Lines: linesViewOf(order.Lines), Payments: paymentsViewOf(view.Payments), PaidNet: view.PaidNet, Obligation: view.Obligation,
		RefundOwed: view.RefundOwed, Review: reviewViewOf(view), IsBuyer: view.IsBuyer, Actions: actionsViewOf(view.Actions),
	}
	if order.Bill != nil {
		result.Bill = &billView{Goods: order.Bill.Goods, Fee: order.Bill.Fee, Shipping: order.Bill.Shipping, Total: order.Bill.Total}
	}
	return result
}

func optionalText(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func linesViewOf(lines []usecase.Line) []lineView {
	views := make([]lineView, 0, len(lines))
	for _, line := range lines {
		views = append(views, lineView{
			ID: line.ID, Name: line.Name, Qty: line.Qty, Estimate: line.Estimate, Cap: line.Cap, Status: line.Status, BoughtQty: line.BoughtQty,
			LineTotal: line.LineTotal, ApprovalTotal: line.ApprovalTotal, ApprovalDueAt: line.ApprovalDueAt, Note: line.Note,
		})
	}
	return views
}

func paymentsViewOf(payments []usecase.Payment) []paymentView {
	views := make([]paymentView, 0, len(payments))
	for _, payment := range payments {
		views = append(views, paymentViewOf(payment))
	}
	return views
}

func paymentViewOf(payment usecase.Payment) paymentView {
	return paymentView{
		ID: payment.ID, Kind: payment.Kind, Amount: payment.Amount, Method: payment.Method, Status: payment.Status,
		ProofFileID: payment.ProofFileID, RejectReason: payment.RejectReason, CreatedAt: payment.CreatedAt, ReviewedAt: payment.ReviewedAt,
	}
}

func reviewViewOf(view usecase.OrderView) *reviewView {
	review := view.Review
	if review == nil {
		return nil
	}
	return &reviewView{
		Rating: review.Rating, Comment: review.Comment, CreatedAt: review.CreatedAt, Reply: review.Reply, RepliedAt: review.RepliedAt,
		CanEdit: view.Actions.CanEditReview,
	}
}

func actionsViewOf(actions usecase.OrderActions) actionsView {
	return actionsView{
		CancelKind: optionalText(actions.CancelKind), LateFrom: actions.LateFrom, CanDefault: actions.CanDefault,
		DefaultOpensAt: actions.DefaultOpensAt, DefaultPreview: defaultViewOf(actions.DefaultPreview), CanReview: actions.CanReview,
		ReviewUntil: actions.ReviewUntil, CanReply: actions.CanReply,
	}
}

func defaultViewOf(settlement *domain.Default) *defaultView {
	if settlement == nil {
		return nil
	}
	return &defaultView{Fee: settlement.Fee, Compensation: settlement.Compensation, Withheld: settlement.Withheld, Refund: settlement.Refund}
}
