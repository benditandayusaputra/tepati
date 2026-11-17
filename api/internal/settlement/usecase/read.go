package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
)

const countRecorded = "RECORDED"

type Summary struct {
	SettlementRecord
	MySide    string
	IsOverdue bool
}

func (s *Service) List(ctx context.Context, actor Actor, partnershipID *uuid.UUID) ([]Summary, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	settlements, err := repo.Settlements(ctx, own.ID, partnershipID)
	if err != nil {
		return nil, err
	}
	summaries := make([]Summary, 0, len(settlements))
	for _, settlement := range settlements {
		summaries = append(summaries, s.summaryOf(settlement, own.ID))
	}
	return summaries, nil
}

func (s *Service) summaryOf(settlement SettlementRecord, orgID uuid.UUID) Summary {
	side := sideConsignor
	if orgID == settlement.StoreID {
		side = sideStore
	}
	return Summary{
		SettlementRecord: settlement, MySide: side,
		IsOverdue: domain.IsOverdue(settlement.Status, settlement.DueDate, s.Clock.Now(), settlement.StoreZone),
	}
}

type Detail struct {
	Summary
	Lines          []Line
	Adjustments    []Adjustment
	Charges        []ChargeLine
	Related        []Related
	Counts         []CountRef
	CanDispute     bool
	Payments       []PaymentRecord
	Methods        []PaymentMethod
	PendingTotal   int64
	CanRecordPay   bool
	CanReceiveCash bool
	CanWriteOff    bool
}

func (s *Service) Get(ctx context.Context, actor Actor, settlementID uuid.UUID) (Detail, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return Detail{}, err
	}
	settlement, err := repo.Settlement(ctx, settlementID, own.ID)
	if err != nil {
		return Detail{}, err
	}
	detail := Detail{Summary: s.summaryOf(settlement, own.ID)}
	if detail.Lines, err = repo.Lines(ctx, settlementID); err != nil {
		return Detail{}, err
	}
	if detail.Counts, err = repo.Counts(ctx, settlementID); err != nil {
		return Detail{}, err
	}
	if detail.Payments, err = repo.Payments(ctx, settlementID); err != nil {
		return Detail{}, err
	}
	if detail.Adjustments, err = repo.Adjustments(ctx, settlementID); err != nil {
		return Detail{}, err
	}
	if detail.Related, err = repo.Related(ctx, settlementID); err != nil {
		return Detail{}, err
	}
	if detail.Charges, err = repo.Charges(ctx, settlementID); err != nil {
		return Detail{}, err
	}
	if detail.Methods, err = repo.PaymentMethods(ctx, settlement.ConsignorID); err != nil {
		return Detail{}, err
	}
	s.fillActions(&detail)
	return detail, nil
}

func (s *Service) fillActions(detail *Detail) {
	for _, payment := range detail.Payments {
		if payment.Status == domain.PaymentPending {
			detail.PendingTotal += payment.Amount
		}
	}
	hasConfirmed := false
	for _, payment := range detail.Payments {
		hasConfirmed = hasConfirmed || payment.Status == domain.PaymentConfirmed
	}
	detail.CanDispute = detail.Status == domain.StatusIssued && !hasConfirmed
	for index, count := range detail.Counts {
		detail.Counts[index].CanReject = count.Status == countRecorded && count.RecorderSide != detail.MySide && !hasConfirmed
	}
	isPayable := domain.IsPayable(detail.Status)
	remaining := detail.Remaining() - detail.PendingTotal
	detail.CanRecordPay = isPayable && detail.MySide == sideStore && remaining > 0
	detail.CanReceiveCash = isPayable && detail.MySide == sideConsignor && remaining > 0
	detail.CanWriteOff = isPayable && detail.MySide == sideConsignor && detail.PendingTotal == 0 && domain.CanWriteOff(detail.Remaining())
}
