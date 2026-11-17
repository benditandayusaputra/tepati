package usecase

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	orderPrefix  = "JP"
	orderLink    = "/app/jastip/pesanan/"
	upfrontHours = 12
)

type OrderLineInput struct {
	ItemID uuid.UUID
	Qty    int64
	Cap    int64
}

type OrderInput struct {
	Code    string
	Scheme  string
	Address string
	Lines   []OrderLineInput
}

func (s *Service) PlaceOrder(ctx context.Context, signer Signer, input OrderInput) (uuid.UUID, error) {
	if !signer.IsVerified {
		return uuid.Nil, ErrEmailNotVerified
	}
	if !signer.HasFreshStepUp {
		return uuid.Nil, ErrStepUpRequired
	}
	orderID := s.IDs.NewID()
	return orderID, s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		found, err := repo.SessionByCode(ctx, input.Code)
		if err != nil {
			return err
		}
		session, err := repo.LockSession(ctx, found.ID)
		if err != nil {
			return err
		}
		if err := s.ensureAccepting(ctx, repo, session, input.Scheme); err != nil {
			return err
		}
		order, err := s.draftOrder(ctx, repo, session, signer.UserID, input)
		if err != nil {
			return err
		}
		order.ID = orderID
		return s.persistOrder(ctx, repo, order)
	})
}

func (s *Service) ensureAccepting(ctx context.Context, repo Repository, session Session, scheme string) error {
	standing, err := repo.Standing(ctx, session.JastiperID)
	if err != nil {
		return err
	}
	if standing.FrozenAt != nil {
		return domain.ErrSessionFrozen
	}
	if session.Status != domain.SessionOpen || !s.Clock.Now().Before(session.OrderDeadline) {
		return domain.ErrSessionNotOpen
	}
	if !slices.Contains(session.Schemes, scheme) {
		return kernel.Invalid("scheme", "SCHEME_INVALID")
	}
	return nil
}

func (s *Service) draftOrder(ctx context.Context, repo Repository, session Session, buyerID uuid.UUID, input OrderInput) (Order, error) {
	lines, err := s.linesFor(ctx, repo, session, input.Lines)
	if err != nil {
		return Order{}, err
	}
	if err := s.checkCapacity(ctx, repo, session, buyerID, lines); err != nil {
		return Order{}, err
	}
	domainLines := make([]domain.Line, 0, len(lines))
	for _, line := range lines {
		domainLines = append(domainLines, line.Domain())
	}
	estimate := domain.EstimateOf(domainLines, session.Terms, session.Handover, input.Scheme)
	if err := s.checkTrust(ctx, repo, session, estimate.Upfront); err != nil {
		return Order{}, err
	}
	return Order{Session: session, BuyerID: buyerID, Scheme: input.Scheme, Address: strings.TrimSpace(input.Address), Estimate: estimate, Lines: lines}, nil
}

func (s *Service) linesFor(ctx context.Context, repo Repository, session Session, inputs []OrderLineInput) ([]Line, error) {
	items, err := repo.Items(ctx, session.ID)
	if err != nil {
		return nil, err
	}
	byID := map[uuid.UUID]Item{}
	for _, item := range items {
		byID[item.ID] = item
	}
	lines := make([]Line, 0, len(inputs))
	for index, input := range inputs {
		item, found := byID[input.ItemID]
		if !found || input.Qty > int64(item.PerBuyerLimit) {
			return nil, kernel.Invalid("lines", "LINE_INVALID")
		}
		priceCap := input.Cap
		if priceCap == 0 {
			priceCap = domain.DefaultCap(item.Estimate)
		}
		itemID := item.ID
		lines = append(lines, Line{ID: s.IDs.NewID(), ItemID: &itemID, Position: index + 1, Name: item.Name, Qty: input.Qty, Estimate: item.Estimate, Cap: priceCap, Status: domain.LinePending})
	}
	domainLines := make([]domain.Line, 0, len(lines))
	for _, line := range lines {
		domainLines = append(domainLines, line.Domain())
	}
	return lines, domain.ValidateLines(domainLines)
}

func (s *Service) checkCapacity(ctx context.Context, repo Repository, session Session, buyerID uuid.UUID, lines []Line) error {
	open, err := repo.BuyerOpenOrders(ctx, session.ID, buyerID)
	if err != nil {
		return err
	}
	if open >= domain.MaxOpenOrders {
		return kernel.Rule("ORDER_LIMIT_REACHED")
	}
	orders, units, err := repo.QuotaUsage(ctx, session.ID)
	if err != nil {
		return err
	}
	var requested int
	for _, line := range lines {
		requested += int(line.Qty)
	}
	if orders+1 > session.OrderQuota || units+requested > session.UnitQuota {
		return domain.ErrQuotaFull
	}
	return nil
}

func (s *Service) checkTrust(ctx context.Context, repo Repository, session Session, upfront int64) error {
	standing, err := repo.Standing(ctx, session.JastiperID)
	if err != nil {
		return err
	}
	held, err := repo.HeldFunds(ctx, session.JastiperID)
	if err != nil {
		return err
	}
	return domain.CheckTrust(held, upfront, domain.TrustLimit(standing.Tier))
}

func (s *Service) persistOrder(ctx context.Context, repo Repository, order Order) error {
	now := s.Clock.Now()
	number, err := repo.NextNumber(ctx, orderPrefix, order.Session, now)
	if err != nil {
		return err
	}
	order.Number, order.AgreedAt, order.Status = number, now, domain.OrderAgreed
	if order.Estimate.Upfront == 0 {
		order.Status = domain.OrderActive
	} else {
		due := now.Add(upfrontHours * time.Hour)
		if order.Session.ShopStart.Before(due) {
			due = order.Session.ShopStart
		}
		order.UpfrontDueAt = &due
	}
	if err := repo.InsertOrder(ctx, order); err != nil {
		return err
	}
	if order.UpfrontDueAt != nil {
		if err := repo.ScheduleDeadline(ctx, DeadlineUpfront, order.ID, *order.UpfrontDueAt); err != nil {
			return err
		}
	}
	return repo.Notify(ctx, Notice{OrgID: &order.Session.JastiperID, Type: "JASTIP_ORDER_AGREED", Title: "Pesanan baru " + order.Number + " di " + order.Session.Title, Link: orderLink + order.ID.String(), CreatedAt: now})
}

type OrderView struct {
	Order      Order
	Payments   []Payment
	PaidNet    int64
	Pending    int64
	Obligation int64
	RefundOwed int64
	Review     *Review
	IsBuyer    bool
}

func (s *Service) OrderFor(ctx context.Context, actor Actor, orderID uuid.UUID) (OrderView, error) {
	repo := s.Store.Reader()
	order, err := repo.Order(ctx, orderID)
	if err != nil {
		return OrderView{}, err
	}
	isBuyer := order.BuyerID == actor.UserID
	if !isBuyer {
		if _, err := s.ownSessionRead(ctx, repo, actor, order.Session); err != nil {
			return OrderView{}, err
		}
	}
	view, err := s.viewOf(ctx, repo, order)
	view.IsBuyer = isBuyer
	return view, err
}

func (s *Service) ownSessionRead(ctx context.Context, repo Repository, actor Actor, session Session) (Organization, error) {
	org, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil || org.ID != session.JastiperID {
		return Organization{}, firstError(err, kernel.ErrNotFound)
	}
	return org, nil
}

func (s *Service) BuyerOrders(ctx context.Context, actor Actor) ([]OrderSummary, error) {
	return s.Store.Reader().OrdersOfBuyer(ctx, actor.UserID)
}

func itoa(value int) string {
	return strconv.Itoa(value)
}

func feeLabel(terms domain.Terms) string {
	switch terms.FeeModel {
	case domain.FeePercent:
		return kernel.PercentLabel(int(terms.FeeBPS)) + " dari harga barang"
	case domain.FeePerUnit:
		return kernel.FormatRupiah(terms.FeePerUnit) + " per unit"
	}
	return "termasuk harga pas"
}

func (s *Service) Quote(ctx context.Context, input OrderInput) (domain.Estimate, error) {
	repo := s.Store.Reader()
	session, err := repo.SessionByCode(ctx, input.Code)
	if err != nil {
		return domain.Estimate{}, err
	}
	lines, err := s.linesFor(ctx, repo, session, input.Lines)
	if err != nil {
		return domain.Estimate{}, err
	}
	domainLines := make([]domain.Line, 0, len(lines))
	for _, line := range lines {
		domainLines = append(domainLines, line.Domain())
	}
	return domain.EstimateOf(domainLines, session.Terms, session.Handover, input.Scheme), nil
}
