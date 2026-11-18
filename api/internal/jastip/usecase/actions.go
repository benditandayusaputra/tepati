package usecase

import (
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
)

func (s *Service) actionsOf(view OrderView) OrderActions {
	now := s.Clock.Now()
	actions := OrderActions{CancelKind: domain.CancelKindOf(cancelFactsOf(view, now))}
	if view.IsBuyer {
		reviewActionsOf(view, now, &actions)
		return actions
	}
	defaultActionsOf(view, now, &actions)
	actions.CanReply = view.Review != nil && view.Review.RepliedAt == nil
	return actions
}

func cancelFactsOf(view OrderView, now time.Time) domain.CancelFacts {
	order := view.Order
	return domain.CancelFacts{
		IsBuyer: view.IsBuyer, Status: order.Status, HasBought: hasBought(order), IsShipped: order.ShippedAt != nil,
		ShopStart: order.Session.ShopStart, LateFrom: domain.LateFrom(order.Session.ArriveTo, order.Session.Zone), Now: now,
	}
}

func defaultActionsOf(view OrderView, now time.Time, actions *OrderActions) {
	order := view.Order
	if order.Status != domain.OrderFulfilling || view.Obligation <= 0 || order.BillApproved == nil {
		return
	}
	opensAt := domain.DefaultOpensAt(*order.BillApproved)
	actions.DefaultOpensAt = &opensAt
	actions.CanDefault = domain.CanDefault(defaultFactsOf(view, now))
	if actions.CanDefault {
		preview := defaultPreview(view)
		actions.DefaultPreview = &preview
	}
}

func reviewActionsOf(view OrderView, now time.Time, actions *OrderActions) {
	order := view.Order
	if isLateCandidate(order) {
		lateFrom := domain.LateFrom(order.Session.ArriveTo, order.Session.Zone)
		actions.LateFrom = &lateFrom
	}
	if view.Review != nil {
		actions.CanEditReview = domain.CanEditReview(view.Review.CreatedAt, now)
		return
	}
	actions.CanReview = domain.CanReview(order.Status, order.ReceivedAt, now)
	if actions.CanReview {
		until := order.ReceivedAt.Add(domain.ReviewWindow)
		actions.ReviewUntil = &until
	}
}

func isLateCandidate(order Order) bool {
	isRunning := order.Status == domain.OrderActive || order.Status == domain.OrderBilled || order.Status == domain.OrderFulfilling
	return isRunning && order.ShippedAt == nil
}
