package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	billPrefix    = "TA"
	shoppingLead  = 24 * time.Hour
	undecidedNote = "Tidak diputuskan jastiper"
)

var ErrOutsideShopping = kernel.Rule("SHOPPING_WINDOW_CLOSED")

type ShoppingInput struct {
	LineID        uuid.UUID
	IsBought      bool
	Qty           int64
	Total         int64
	ReceiptFileID *uuid.UUID
	Note          string
}

func (s *Service) RecordShopping(ctx context.Context, actor Actor, input ShoppingInput) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		line, order, err := s.lineScope(ctx, repo, input.LineID)
		if err != nil {
			return err
		}
		if _, err := s.ownSessionRead(ctx, repo, actor, order.Session); err != nil {
			return err
		}
		if err := s.ensureShopping(order, line); err != nil {
			return err
		}
		if !input.IsBought {
			line.Status, line.Note = domain.LineUnavailable, input.Note
			return repo.SaveLine(ctx, line, s.Clock.Now())
		}
		return s.recordBought(ctx, repo, order, line, input)
	})
}

func (s *Service) lineScope(ctx context.Context, repo Repository, lineID uuid.UUID) (Line, Order, error) {
	line, err := repo.LockLine(ctx, lineID)
	if err != nil {
		return Line{}, Order{}, err
	}
	order, err := repo.LockOrder(ctx, line.OrderID)
	return line, order, err
}

func (s *Service) ensureShopping(order Order, line Line) error {
	now := s.Clock.Now()
	if order.Status != domain.OrderActive || line.Status != domain.LinePending {
		return domain.ErrNotAllowed
	}
	if now.Before(order.Session.ShopStart.Add(-shoppingLead)) || now.After(order.Session.ShopEnd.Add(domain.UndecidedAfter)) {
		return ErrOutsideShopping
	}
	return nil
}

func (s *Service) recordBought(ctx context.Context, repo Repository, order Order, line Line, input ShoppingInput) error {
	if input.Qty < 1 || input.Qty > line.Qty || input.Total <= 0 {
		return kernel.Invalid("qty", "SHOPPING_INVALID")
	}
	if order.Session.Terms.FeeModel != domain.FeeFixed && input.ReceiptFileID == nil {
		return kernel.Invalid("receipt_file_id", "PHOTO_REQUIRED")
	}
	now := s.Clock.Now()
	line.BoughtQty, line.ReceiptFileID, line.Note = input.Qty, input.ReceiptFileID, input.Note
	if !domain.IsAboveCap(line.Domain(), input.Total, input.Qty) {
		line.Status, line.LineTotal = domain.LineBought, input.Total
		if err := repo.SaveLine(ctx, line, now); err != nil {
			return err
		}
		return s.journal().JastipLineBought(ctx, line.ID)
	}
	due := now.Add(time.Duration(order.Session.ApprovalMinutes) * time.Minute)
	line.Status, line.ApprovalTotal, line.ApprovalDueAt = domain.LineAwaitingApproval, &input.Total, &due
	if err := repo.SaveLine(ctx, line, now); err != nil {
		return err
	}
	if err := repo.ScheduleDeadline(ctx, DeadlineApproval, line.ID, due); err != nil {
		return err
	}
	title := line.Name + " " + kernel.FormatRupiah(input.Total) + ", di atas batas. Setujui sebelum " + localLabel(due, order.Session.Zone)
	return repo.Notify(ctx, Notice{UserID: &order.BuyerID, Type: "JASTIP_APPROVAL_REQUESTED", Title: title, Link: orderLink + order.ID.String(), IsUrgent: true, CreatedAt: now})
}

func (s *Service) Approve(ctx context.Context, actor Actor, lineID uuid.UUID) error {
	return s.decideApproval(ctx, actor, lineID, true)
}

func (s *Service) Decline(ctx context.Context, actor Actor, lineID uuid.UUID) error {
	return s.decideApproval(ctx, actor, lineID, false)
}

func (s *Service) decideApproval(ctx context.Context, actor Actor, lineID uuid.UUID, isApproved bool) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		line, order, err := s.lineScope(ctx, repo, lineID)
		if err != nil {
			return err
		}
		if order.BuyerID != actor.UserID {
			return kernel.ErrNotFound
		}
		if line.Status != domain.LineAwaitingApproval {
			return domain.ErrNotAllowed
		}
		return s.applyApproval(ctx, repo, line, isApproved)
	})
}

func (s *Service) applyApproval(ctx context.Context, repo Repository, line Line, isApproved bool) error {
	if !isApproved {
		line.Status, line.ApprovalDueAt = domain.LineDeclinedByBuyer, nil
		return repo.SaveLine(ctx, line, s.Clock.Now())
	}
	total := *line.ApprovalTotal
	line.Status, line.LineTotal, line.ApprovalDueAt = domain.LineBought, total, nil
	line.Cap = max(line.Cap, (total+line.BoughtQty-1)/line.BoughtQty)
	if err := repo.SaveLine(ctx, line, s.Clock.Now()); err != nil {
		return err
	}
	return s.journal().JastipLineBought(ctx, line.ID)
}

func (s *Service) IssueBill(ctx context.Context, actor Actor, orderID uuid.UUID, shipping int64) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		order, err := repo.LockOrder(ctx, orderID)
		if err != nil {
			return err
		}
		if _, err := s.ownSessionRead(ctx, repo, actor, order.Session); err != nil {
			return err
		}
		if order.Status != domain.OrderActive {
			return domain.ErrNotAllowed
		}
		terms := order.Session.Terms
		if terms.ShippingModel == domain.ShipCapped && shipping > terms.ShippingCap {
			return kernel.Invalid("shipping", "SHIPPING_ABOVE_CAP")
		}
		return s.bill(ctx, repo, order, shipping)
	})
}

func (s *Service) bill(ctx context.Context, repo Repository, order Order, shipping int64) error {
	lines := make([]domain.Line, 0, len(order.Lines))
	for _, line := range order.Lines {
		if line.Status == domain.LinePending || line.Status == domain.LineAwaitingApproval {
			return domain.ErrUnresolvedItems
		}
		lines = append(lines, line.Domain())
	}
	now := s.Clock.Now()
	bill := domain.BillOf(lines, order.Session.Terms, order.Session.Handover, shipping)
	number, err := repo.NextNumber(ctx, billPrefix, order.Session, now)
	if err != nil {
		return err
	}
	if err := repo.IssueBill(ctx, order.ID, number, bill, now); err != nil {
		return err
	}
	if bill.Shipping > 0 {
		if err := s.journal().JastipShippingPaid(ctx, order.ID); err != nil {
			return err
		}
	}
	if err := repo.ScheduleDeadline(ctx, DeadlineBill, order.ID, now.Add(domain.BillReviewWindow)); err != nil {
		return err
	}
	return s.notifyBuyer(ctx, repo, order, "JASTIP_BILL_ISSUED", "Tagihan Akhir "+number+" "+kernel.FormatRupiah(bill.Total)+" terbit")
}

func (s *Service) ApproveBill(ctx context.Context, actor Actor, orderID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		view, err := s.lockedView(ctx, repo, orderID)
		if err != nil {
			return err
		}
		if view.Order.BuyerID != actor.UserID {
			return kernel.ErrNotFound
		}
		return s.approveBill(ctx, repo, view)
	})
}

func (s *Service) approveBill(ctx context.Context, repo Repository, view OrderView) error {
	if view.Order.Status != domain.OrderBilled {
		return domain.ErrNotAllowed
	}
	now := s.Clock.Now()
	var refundDue *time.Time
	if view.PaidNet+view.Pending > view.Order.Bill.Total {
		due := now.Add(domain.RefundWindow)
		refundDue = &due
	}
	if err := repo.ApproveBill(ctx, view.Order.ID, now, refundDue); err != nil {
		return err
	}
	if refundDue == nil {
		return nil
	}
	if err := repo.ScheduleDeadline(ctx, DeadlineRefund, view.Order.ID, *refundDue); err != nil {
		return err
	}
	return s.notifyJastiper(ctx, repo, view.Order, "JASTIP_REFUND_DUE", "Kembalikan dana untuk "+view.Order.Number+" sebelum "+localLabel(*refundDue, view.Order.Session.Zone))
}
