package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
)

type SessionChangeRepository interface {
	UpdateDraftSession(ctx context.Context, session Session, at time.Time) error
	AdjustSession(ctx context.Context, sessionID uuid.UUID, change SessionChange) error
	SetSessionStatus(ctx context.Context, sessionID uuid.UUID, status string, at time.Time) error
	SessionHasPurchases(ctx context.Context, sessionID uuid.UUID) (bool, error)
}

type CatalogChangeRepository interface {
	LockItem(ctx context.Context, itemID uuid.UUID) (Item, error)
	UpdateItem(ctx context.Context, item Item) error
	DeleteItem(ctx context.Context, itemID uuid.UUID) error
}

type EndingRepository interface {
	EndOrder(ctx context.Context, ending OrderEnding) error
	RejectPayment(ctx context.Context, paymentID uuid.UUID, reason string, at time.Time) error
	UpdateReview(ctx context.Context, orderID uuid.UUID, review Review) error
	ReplyReview(ctx context.Context, orderID uuid.UUID, reply string, at time.Time) error
}

type ListRepository interface {
	OrdersOfJastiper(ctx context.Context, orgID uuid.UUID) ([]JastiperOrder, error)
	ShoppingLines(ctx context.Context, sessionID uuid.UUID) ([]ShoppingLine, error)
	JastiperPayments(ctx context.Context, orgID uuid.UUID) ([]PaymentRow, error)
	BuyerOrderHistory(ctx context.Context, buyerID uuid.UUID) ([]RunningOrder, error)
}

type ReputationRepository interface {
	JastiperReviews(ctx context.Context, orgID uuid.UUID) ([]PublicReview, error)
	JastiperRating(ctx context.Context, orgID uuid.UUID) (stars, reviews int, err error)
}

type SessionChange struct {
	Limits domain.Limits
	Status string
	At     time.Time
}

type OrderEnding struct {
	OrderID     uuid.UUID
	Status      string
	CancelCode  string
	Note        string
	Withheld    domain.Default
	RefundDueAt *time.Time
	At          time.Time
}

type OrderActions struct {
	CancelKind     string
	LateFrom       *time.Time
	CanDefault     bool
	DefaultOpensAt *time.Time
	DefaultPreview *domain.Default
	CanReview      bool
	ReviewUntil    *time.Time
	CanEditReview  bool
	CanReply       bool
}

type JastiperOrder struct {
	ID, SessionID                           uuid.UUID
	Number, Status, SessionTitle, BuyerName string
	EstimateTotal                           int64
	BillTotal                               *int64
	AgreedAt                                time.Time
	RefundDueAt                             *time.Time
	IsRefundOverdue                         bool
	PendingPayments                         int
	Held                                    int64
}

type ShoppingLine struct {
	ID, OrderID                                              uuid.UUID
	OrderNumber, OrderStatus, BuyerName, Place, Name, Status string
	Qty, BoughtQty, Cap, LineTotal                           int64
	ApprovalTotal                                            *int64
	ApprovalDueAt                                            *time.Time
	Note                                                     string
}

type PaymentRow struct {
	Payment
	OrderNumber, BuyerName, SessionTitle string
}

type PublicReview struct {
	Rating         int
	Comment, Reply string
	CreatedAt      time.Time
	RepliedAt      *time.Time
}
