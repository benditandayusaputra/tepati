package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
)

const (
	DeadlineUpfront   = "JASTIP_UPFRONT"
	DeadlineApproval  = "JASTIP_APPROVAL"
	DeadlineBill      = "JASTIP_BILL"
	DeadlineUndecided = "JASTIP_UNDECIDED"
	DeadlineRefund    = "JASTIP_REFUND"
	DeadlineFreeze    = "JASTIP_FREEZE"
)

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	NewID() uuid.UUID
}

type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, repo Repository) error) error
	Reader() Repository
}

type Journal interface {
	JastipPaymentConfirmed(ctx context.Context, paymentID uuid.UUID) error
	JastipLineBought(ctx context.Context, lineID uuid.UUID) error
	JastipShippingPaid(ctx context.Context, orderID uuid.UUID) error
	JastipReceived(ctx context.Context, orderID uuid.UUID) error
	JastipDefaulted(ctx context.Context, orderID uuid.UUID) error
	JastipLateCancelled(ctx context.Context, orderID uuid.UUID) error
}

type TermsPublisher interface {
	PublishTerms(ctx context.Context, request TermsRequest) (uuid.UUID, error)
}

type TermsRequest struct {
	Signer    Signer
	OrgID     uuid.UUID
	SessionID uuid.UUID
	Title     string
	Summary   []string
	Sections  [][2]string
}

type Signer struct {
	UserID         uuid.UUID
	IsVerified     bool
	HasFreshStepUp bool
	StepUpMethod   string
	IP             string
	UserAgent      string
}

type Repository interface {
	SessionRepository
	OrderRepository
	PaymentRepository
	PublicRepository
	JastiperSummaryRepository
	BuyerSummaryRepository
	JastipReportRepository
	SessionChangeRepository
	CatalogChangeRepository
	EndingRepository
	ListRepository
	ReputationRepository
}

type SessionRepository interface {
	OwnedOrganization(ctx context.Context, userID uuid.UUID) (Organization, error)
	Standing(ctx context.Context, orgID uuid.UUID) (Standing, error)
	Freeze(ctx context.Context, orgID uuid.UUID, reason string, at time.Time) error
	Unfreeze(ctx context.Context, orgID uuid.UUID, at time.Time) error
	InsertSession(ctx context.Context, session Session) error
	OpenSession(ctx context.Context, sessionID, documentID uuid.UUID, at time.Time) error
	Session(ctx context.Context, sessionID uuid.UUID) (Session, error)
	SessionByCode(ctx context.Context, code string) (Session, error)
	LockSession(ctx context.Context, sessionID uuid.UUID) (Session, error)
	SessionsOf(ctx context.Context, orgID uuid.UUID) ([]Session, error)
	InsertItem(ctx context.Context, item Item) error
	Items(ctx context.Context, sessionID uuid.UUID) ([]Item, error)
	QuotaUsage(ctx context.Context, sessionID uuid.UUID) (orders, units int, err error)
	HeldFunds(ctx context.Context, orgID uuid.UUID) (int64, error)
	OverdueRefunds(ctx context.Context, orgID uuid.UUID) (int, error)
	ScheduleDeadline(ctx context.Context, kind string, subjectID uuid.UUID, due time.Time) error
	Notify(ctx context.Context, notice Notice) error
}

type OrderRepository interface {
	BuyerOpenOrders(ctx context.Context, sessionID, buyerID uuid.UUID) (int, error)
	NextNumber(ctx context.Context, prefix string, session Session, at time.Time) (string, error)
	InsertOrder(ctx context.Context, order Order) error
	Order(ctx context.Context, orderID uuid.UUID) (Order, error)
	LockOrder(ctx context.Context, orderID uuid.UUID) (Order, error)
	LockLine(ctx context.Context, lineID uuid.UUID) (Line, error)
	SaveLine(ctx context.Context, line Line, at time.Time) error
	SetOrderStatus(ctx context.Context, orderID uuid.UUID, status string, at time.Time) error
	IssueBill(ctx context.Context, orderID uuid.UUID, number string, bill domain.Bill, at time.Time) error
	ApproveBill(ctx context.Context, orderID uuid.UUID, at time.Time, refundDue *time.Time) error
	Ship(ctx context.Context, orderID uuid.UUID, courier, tracking string, at time.Time) error
	Receive(ctx context.Context, orderID uuid.UUID, status string, at time.Time) error
	SettleRefund(ctx context.Context, orderID uuid.UUID, status string, at time.Time) error
	MarkRefundOverdue(ctx context.Context, orderID uuid.UUID, at time.Time) error
	OrdersOfSession(ctx context.Context, sessionID uuid.UUID) ([]OrderSummary, error)
	ActiveOrders(ctx context.Context, sessionID uuid.UUID) ([]uuid.UUID, error)
	InsertReview(ctx context.Context, orderID uuid.UUID, review Review) error
	Review(ctx context.Context, orderID uuid.UUID) (*Review, error)
}

type PaymentRepository interface {
	InsertPayment(ctx context.Context, payment Payment) error
	Payments(ctx context.Context, orderID uuid.UUID) ([]Payment, error)
	LockPayment(ctx context.Context, paymentID uuid.UUID) (Payment, error)
	ReviewPayment(ctx context.Context, paymentID uuid.UUID, status string, at time.Time) error
}

type Organization struct {
	ID   uuid.UUID
	Type string
	Name string
	Zone *time.Location
}

type Standing struct {
	Tier     int
	FrozenAt *time.Time
}

type Session struct {
	ID              uuid.UUID
	JastiperID      uuid.UUID
	JastiperName    string
	JastiperSlug    string
	Code            string
	Title           string
	Description     string
	Zone            *time.Location
	OrderDeadline   time.Time
	ShopStart       time.Time
	ShopEnd         time.Time
	ArriveFrom      time.Time
	ArriveTo        time.Time
	Handover        string
	Schemes         []string
	Terms           domain.Terms
	ApprovalMinutes int
	OrderQuota      int
	UnitQuota       int
	Status          string
	CreatedAt       time.Time
}

type Item struct {
	ID            uuid.UUID
	SessionID     uuid.UUID
	Name          string
	Place         string
	Estimate      int64
	PerBuyerLimit int
	CreatedAt     time.Time
}

type Order struct {
	ID                  uuid.UUID
	Session             Session
	BuyerID             uuid.UUID
	BuyerName           string
	Number              string
	Status              string
	Scheme              string
	Address             string
	Estimate            domain.Estimate
	UpfrontDueAt        *time.Time
	AgreedAt            time.Time
	BillNumber          string
	Bill                *domain.Bill
	BillIssuedAt        *time.Time
	BillApproved        *time.Time
	Courier             string
	Tracking            string
	ShippedAt           *time.Time
	ReceivedAt          *time.Time
	RefundDueAt         *time.Time
	RefundOverdue       *time.Time
	EndedAt             *time.Time
	CancelCode          string
	CancelNote          string
	DefaultFee          int64
	DefaultCompensation int64
	Lines               []Line
}

type Line struct {
	ID            uuid.UUID
	OrderID       uuid.UUID
	ItemID        *uuid.UUID
	Position      int
	Name          string
	Qty           int64
	Estimate      int64
	Cap           int64
	Status        string
	BoughtQty     int64
	LineTotal     int64
	ApprovalTotal *int64
	ApprovalDueAt *time.Time
	ReceiptFileID *uuid.UUID
	Note          string
}

func (l Line) Domain() domain.Line {
	return domain.Line{Qty: l.Qty, Estimate: l.Estimate, Cap: l.Cap, Bought: l.BoughtQty, LineTotal: l.LineTotal, IsBought: l.Status == domain.LineBought}
}

type OrderSummary struct {
	ID        uuid.UUID
	Number    string
	Status    string
	Estimate  int64
	BillTotal *int64
	Name      string
	CreatedAt time.Time
}

type Payment struct {
	ID           uuid.UUID
	OrderID      uuid.UUID
	Kind         string
	Amount       int64
	Method       string
	ProofFileID  *uuid.UUID
	Status       string
	RejectReason string
	RecordedBy   uuid.UUID
	CreatedAt    time.Time
	ReviewedAt   *time.Time
}

type Review struct {
	Rating    int
	Comment   string
	CreatedAt time.Time
	Reply     string
	RepliedAt *time.Time
}

type Notice struct {
	UserID    *uuid.UUID
	OrgID     *uuid.UUID
	Type      string
	Title     string
	Link      string
	IsUrgent  bool
	CreatedAt time.Time
}
