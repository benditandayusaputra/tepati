package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/adapter/store/jastipdb"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func (r repository) BuyerOpenOrders(ctx context.Context, sessionID, buyerID uuid.UUID) (int, error) {
	count, err := r.queries.BuyerOpenOrders(ctx, jastipdb.BuyerOpenOrdersParams{SessionID: sessionID, BuyerUserID: buyerID})
	return int(count), wrap(err, "buyer open orders")
}

func (r repository) InsertOrder(ctx context.Context, order usecase.Order) error {
	err := r.queries.InsertOrder(ctx, jastipdb.InsertOrderParams{
		ID: order.ID, SessionID: order.Session.ID, BuyerUserID: order.BuyerID, Number: order.Number, Status: order.Status,
		Scheme: order.Scheme, Address: order.Address, EstimateTotal: order.Estimate.Total, MaxTotal: order.Estimate.Max,
		Upfront: order.Estimate.Upfront, UpfrontDueAt: order.UpfrontDueAt, AgreedAt: order.AgreedAt,
	})
	if err != nil {
		return wrap(err, "insert order")
	}
	for _, line := range order.Lines {
		err := r.queries.InsertOrderLine(ctx, jastipdb.InsertOrderLineParams{
			ID: line.ID, OrderID: order.ID, CatalogItemID: line.ItemID, Position: int32OrZero(int64(line.Position)), Name: line.Name,
			Qty: int32OrZero(line.Qty), Estimate: line.Estimate, Cap: line.Cap, UpdatedAt: order.AgreedAt,
		})
		if err != nil {
			return wrap(err, "insert order line")
		}
	}
	return nil
}

func (r repository) Order(ctx context.Context, orderID uuid.UUID) (usecase.Order, error) {
	row, err := r.queries.GetOrder(ctx, orderID)
	if err != nil {
		return usecase.Order{}, notFoundOr(err, "get order")
	}
	return r.orderOf(ctx, jastipdb.LockOrderRow(row))
}

func (r repository) LockOrder(ctx context.Context, orderID uuid.UUID) (usecase.Order, error) {
	row, err := r.queries.LockOrder(ctx, orderID)
	if err != nil {
		return usecase.Order{}, notFoundOr(err, "lock order")
	}
	return r.orderOf(ctx, row)
}

func (r repository) orderOf(ctx context.Context, row jastipdb.LockOrderRow) (usecase.Order, error) {
	session, err := sessionOf(row.JastipSession, row.JastiperName)
	if err != nil {
		return usecase.Order{}, err
	}
	record := row.JastipOrder
	order := usecase.Order{
		ID: record.ID, Session: session, BuyerID: record.BuyerUserID, BuyerName: row.BuyerName, Number: record.Number,
		Status: record.Status, Scheme: record.Scheme, Address: record.Address,
		Estimate:     domain.Estimate{Total: record.EstimateTotal, Max: record.MaxTotal, Upfront: record.Upfront},
		UpfrontDueAt: record.UpfrontDueAt, AgreedAt: record.AgreedAt, BillApproved: record.BillApprovedAt, Courier: record.Courier,
		Tracking: record.Tracking, ShippedAt: record.ShippedAt, ReceivedAt: record.ReceivedAt, RefundDueAt: record.RefundDueAt,
		RefundOverdue: record.RefundOverdueAt,
	}
	if record.BillNumber != nil {
		order.BillNumber = *record.BillNumber
		order.Bill = &domain.Bill{Goods: deref(record.BillGoods), Fee: deref(record.BillFee), Shipping: deref(record.BillShipping), Total: deref(record.BillTotal)}
	}
	lines, err := r.queries.OrderLines(ctx, record.ID)
	if err != nil {
		return usecase.Order{}, wrap(err, "list order lines")
	}
	for _, line := range lines {
		order.Lines = append(order.Lines, lineOf(line))
	}
	return order, nil
}

func deref(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}

func lineOf(row jastipdb.JastipOrderLine) usecase.Line {
	return usecase.Line{
		ID: row.ID, OrderID: row.OrderID, ItemID: row.CatalogItemID, Position: int(row.Position), Name: row.Name, Qty: int64(row.Qty),
		Estimate: row.Estimate, Cap: row.Cap, Status: row.Status, BoughtQty: int64(row.BoughtQty), LineTotal: row.LineTotal,
		ApprovalTotal: row.ApprovalTotal, ApprovalDueAt: row.ApprovalDueAt, ReceiptFileID: row.ReceiptFileID, Note: row.Note,
	}
}

func (r repository) LockLine(ctx context.Context, lineID uuid.UUID) (usecase.Line, error) {
	row, err := r.queries.LockLine(ctx, lineID)
	if err != nil {
		return usecase.Line{}, notFoundOr(err, "lock line")
	}
	return lineOf(row), nil
}

func (r repository) SaveLine(ctx context.Context, line usecase.Line, at time.Time) error {
	err := r.queries.UpdateLine(ctx, jastipdb.UpdateLineParams{
		ID: line.ID, Status: line.Status, BoughtQty: int32OrZero(line.BoughtQty), LineTotal: line.LineTotal, Cap: line.Cap,
		ApprovalTotal: line.ApprovalTotal, ApprovalDueAt: line.ApprovalDueAt, ReceiptFileID: line.ReceiptFileID, Note: line.Note, UpdatedAt: at,
	})
	if database.IsCheckViolation(err) {
		return domainInvalid()
	}
	return wrap(err, "save line")
}

func (r repository) SetOrderStatus(ctx context.Context, orderID uuid.UUID, status string, at time.Time) error {
	return wrap(r.queries.UpdateOrderStatus(ctx, jastipdb.UpdateOrderStatusParams{ID: orderID, Status: status, UpdatedAt: at}), "set order status")
}

func (r repository) IssueBill(ctx context.Context, orderID uuid.UUID, number string, bill domain.Bill, at time.Time) error {
	return wrap(r.queries.IssueBill(ctx, jastipdb.IssueBillParams{
		ID: orderID, BillNumber: &number, BillGoods: &bill.Goods, BillFee: &bill.Fee, BillShipping: &bill.Shipping, BillTotal: &bill.Total, IssuedAt: &at,
	}), "issue bill")
}

func (r repository) ApproveBill(ctx context.Context, orderID uuid.UUID, at time.Time, refundDue *time.Time) error {
	return wrap(r.queries.ApproveBill(ctx, jastipdb.ApproveBillParams{ID: orderID, ApprovedAt: &at, RefundDueAt: refundDue}), "approve bill")
}

func (r repository) Ship(ctx context.Context, orderID uuid.UUID, courier, tracking string, at time.Time) error {
	return wrap(r.queries.ShipOrder(ctx, jastipdb.ShipOrderParams{ID: orderID, Courier: courier, Tracking: tracking, ShippedAt: &at}), "ship order")
}

func (r repository) Receive(ctx context.Context, orderID uuid.UUID, status string, at time.Time) error {
	return wrap(r.queries.ReceiveOrder(ctx, jastipdb.ReceiveOrderParams{ID: orderID, Status: status, ReceivedAt: &at}), "receive order")
}

func (r repository) SettleRefund(ctx context.Context, orderID uuid.UUID, status string, at time.Time) error {
	return wrap(r.queries.SettleRefund(ctx, jastipdb.SettleRefundParams{ID: orderID, Status: status, At: at}), "settle refund")
}

func (r repository) MarkRefundOverdue(ctx context.Context, orderID uuid.UUID, at time.Time) error {
	return wrap(r.queries.MarkRefundOverdue(ctx, jastipdb.MarkRefundOverdueParams{ID: orderID, At: &at}), "mark refund overdue")
}

func summaries[T any](rows []T, convert func(T) usecase.OrderSummary) []usecase.OrderSummary {
	result := make([]usecase.OrderSummary, 0, len(rows))
	for _, row := range rows {
		result = append(result, convert(row))
	}
	return result
}

func (r repository) OrdersOfSession(ctx context.Context, sessionID uuid.UUID) ([]usecase.OrderSummary, error) {
	rows, err := r.queries.OrdersOfSession(ctx, sessionID)
	return summaries(rows, func(row jastipdb.OrdersOfSessionRow) usecase.OrderSummary {
		return usecase.OrderSummary{ID: row.ID, Number: row.Number, Status: row.Status, Estimate: row.EstimateTotal, BillTotal: row.BillTotal, Name: row.BuyerName, CreatedAt: row.CreatedAt}
	}), wrap(err, "orders of session")
}

func (r repository) OrdersOfBuyer(ctx context.Context, buyerID uuid.UUID) ([]usecase.OrderSummary, error) {
	rows, err := r.queries.OrdersOfBuyer(ctx, buyerID)
	return summaries(rows, func(row jastipdb.OrdersOfBuyerRow) usecase.OrderSummary {
		return usecase.OrderSummary{ID: row.ID, Number: row.Number, Status: row.Status, Estimate: row.EstimateTotal, BillTotal: row.BillTotal, Name: row.SessionTitle, CreatedAt: row.CreatedAt}
	}), wrap(err, "orders of buyer")
}

func (r repository) ActiveOrders(ctx context.Context, sessionID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := r.queries.ActiveOrdersOfSession(ctx, sessionID)
	return ids, wrap(err, "active orders")
}

func (r repository) InsertReview(ctx context.Context, orderID uuid.UUID, review usecase.Review) error {
	return wrap(r.queries.InsertReview(ctx, jastipdb.InsertReviewParams{OrderID: orderID, Rating: int32OrZero(int64(review.Rating)), Comment: review.Comment, CreatedAt: review.CreatedAt}), "insert review")
}

func (r repository) Review(ctx context.Context, orderID uuid.UUID) (*usecase.Review, error) {
	row, err := r.queries.GetReview(ctx, orderID)
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, wrap(err, "get review")
	}
	return &usecase.Review{Rating: int(row.Rating), Comment: row.Comment, CreatedAt: row.CreatedAt}, nil
}

func (r repository) InsertPayment(ctx context.Context, payment usecase.Payment) error {
	return wrap(r.queries.InsertPayment(ctx, jastipdb.InsertPaymentParams{
		ID: payment.ID, OrderID: payment.OrderID, Kind: payment.Kind, Amount: payment.Amount, Method: payment.Method,
		ProofFileID: payment.ProofFileID, RecordedBy: payment.RecordedBy, CreatedAt: payment.CreatedAt,
	}), "insert payment")
}

func (r repository) Payments(ctx context.Context, orderID uuid.UUID) ([]usecase.Payment, error) {
	rows, err := r.queries.OrderPayments(ctx, orderID)
	payments := make([]usecase.Payment, 0, len(rows))
	for _, row := range rows {
		payments = append(payments, usecase.Payment{
			ID: row.ID, OrderID: orderID, Kind: row.Kind, Amount: row.Amount, Method: row.Method, ProofFileID: row.ProofFileID,
			Status: row.Status, CreatedAt: row.CreatedAt, ReviewedAt: row.ReviewedAt,
		})
	}
	return payments, wrap(err, "list payments")
}

func (r repository) LockPayment(ctx context.Context, paymentID uuid.UUID) (usecase.Payment, error) {
	row, err := r.queries.LockPayment(ctx, paymentID)
	if err != nil {
		return usecase.Payment{}, notFoundOr(err, "lock payment")
	}
	return usecase.Payment{ID: row.ID, OrderID: row.OrderID, Kind: row.Kind, Amount: row.Amount, Method: row.Method, Status: row.Status}, nil
}

func (r repository) ReviewPayment(ctx context.Context, paymentID uuid.UUID, status string, at time.Time) error {
	return wrap(r.queries.ReviewPayment(ctx, jastipdb.ReviewPaymentParams{ID: paymentID, Status: status, ReviewedAt: &at}), "review payment")
}

func domainInvalid() error {
	return kernel.Invalid("qty", "SHOPPING_INVALID")
}
