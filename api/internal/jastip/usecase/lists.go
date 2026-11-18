package usecase

import (
	"cmp"
	"context"
	"slices"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
)

type ShoppingList struct {
	Session         Session
	IsRecordingOpen bool
	Lines           []ShoppingLine
}

type Money struct {
	RefundsOwed []OrderView
	Payments    []PaymentRow
	HeldOrders  []JastiperOrder
}

func (s *Service) JastiperOrders(ctx context.Context, actor Actor) ([]JastiperOrder, error) {
	repo := s.Store.Reader()
	org, err := s.ownJastiper(ctx, repo, actor)
	if err != nil {
		return nil, err
	}
	return repo.OrdersOfJastiper(ctx, org.ID)
}

func (s *Service) ShoppingList(ctx context.Context, actor Actor, sessionID uuid.UUID) (ShoppingList, error) {
	repo := s.Store.Reader()
	session, err := s.readSession(ctx, repo, actor, sessionID)
	if err != nil {
		return ShoppingList{}, err
	}
	lines, err := repo.ShoppingLines(ctx, sessionID)
	return ShoppingList{
		Session: session, IsRecordingOpen: domain.ShoppingWindowOpen(session.ShopStart, session.ShopEnd, s.Clock.Now()), Lines: lines,
	}, err
}

func (s *Service) Money(ctx context.Context, actor Actor) (Money, error) {
	repo := s.Store.Reader()
	org, err := s.ownJastiper(ctx, repo, actor)
	if err != nil {
		return Money{}, err
	}
	owed, err := s.refundsOwed(ctx, repo, org.ID)
	if err != nil {
		return Money{}, err
	}
	payments, err := repo.JastiperPayments(ctx, org.ID)
	if err != nil {
		return Money{}, err
	}
	orders, err := repo.OrdersOfJastiper(ctx, org.ID)
	return Money{RefundsOwed: owed, Payments: payments, HeldOrders: heldOrdersOf(orders)}, err
}

func heldOrdersOf(orders []JastiperOrder) []JastiperOrder {
	held := []JastiperOrder{}
	for _, order := range orders {
		if order.Held > 0 {
			held = append(held, order)
		}
	}
	slices.SortStableFunc(held, func(a, b JastiperOrder) int { return cmp.Compare(b.Held, a.Held) })
	return held
}

func (s *Service) BuyerOrders(ctx context.Context, actor Actor) ([]RunningOrder, error) {
	return s.Store.Reader().BuyerOrderHistory(ctx, actor.UserID)
}
