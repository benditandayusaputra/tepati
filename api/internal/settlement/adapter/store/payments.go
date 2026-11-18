package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/adapter/store/settlementdb"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
)

func optional(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

func valueOf(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}

func (r repository) PaymentByIdempotency(ctx context.Context, settlementID uuid.UUID, key string) (*uuid.UUID, error) {
	id, err := r.queries.FindPaymentByIdempotency(ctx, settlementdb.FindPaymentByIdempotencyParams{SettlementID: settlementID, IdempotencyKey: key})
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find payment by idempotency: %w", err)
	}
	return &id, nil
}

func (r repository) InsertPayment(ctx context.Context, payment usecase.PaymentRecord) error {
	err := r.queries.InsertPayment(ctx, settlementdb.InsertPaymentParams{
		ID: payment.ID, SettlementID: payment.SettlementID, PartnershipID: payment.PartnershipID, Amount: payment.Amount,
		Method: payment.Method, PaidOn: payment.PaidOn, ProofFileID: payment.ProofFileID, Status: payment.Status,
		ConfirmMethod: optional(payment.ConfirmMethod), RecordedBy: payment.RecordedBy, RecorderSide: payment.RecorderSide,
		ReviewedBy: payment.ReviewedBy, ReviewedAt: payment.ReviewedAt, IdempotencyKey: payment.IdempotencyKey, CreatedAt: payment.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert payment: %w", err)
	}
	return nil
}

func (r repository) LockPayment(ctx context.Context, paymentID uuid.UUID) (usecase.PaymentRecord, error) {
	row, err := r.queries.LockPayment(ctx, paymentID)
	if err != nil {
		return usecase.PaymentRecord{}, notFoundOr(err, "lock payment")
	}
	return paymentOf(row), nil
}

func (r repository) PaymentSettlement(ctx context.Context, paymentID uuid.UUID) (uuid.UUID, error) {
	id, err := r.queries.GetPaymentSettlement(ctx, paymentID)
	if err != nil {
		return uuid.Nil, notFoundOr(err, "get payment settlement")
	}
	return id, nil
}

func (r repository) SettlementPartnership(ctx context.Context, settlementID uuid.UUID) (uuid.UUID, error) {
	id, err := r.queries.GetSettlementPartnership(ctx, settlementID)
	if err != nil {
		return uuid.Nil, notFoundOr(err, "get settlement partnership")
	}
	return id, nil
}

func paymentOf(row settlementdb.Payment) usecase.PaymentRecord {
	return usecase.PaymentRecord{
		ID: row.ID, SettlementID: row.SettlementID, PartnershipID: row.PartnershipID, Amount: row.Amount, Method: row.Method,
		PaidOn: row.PaidOn, ProofFileID: row.ProofFileID, Status: row.Status, ConfirmMethod: valueOf(row.ConfirmMethod),
		RejectReason: valueOf(row.RejectionReason), RejectNote: row.RejectionNote, RecordedBy: row.RecordedBy,
		RecorderSide: row.RecorderSide, ReviewedBy: row.ReviewedBy, ReviewedAt: row.ReviewedAt, IdempotencyKey: row.IdempotencyKey,
		CreatedAt: row.CreatedAt,
	}
}

func (r repository) ReviewPayment(ctx context.Context, payment usecase.PaymentRecord) error {
	err := r.queries.ReviewPayment(ctx, settlementdb.ReviewPaymentParams{
		Status: payment.Status, ConfirmMethod: optional(payment.ConfirmMethod), RejectionReason: optional(payment.RejectReason),
		RejectionNote: payment.RejectNote, ReviewedBy: payment.ReviewedBy, ReviewedAt: payment.ReviewedAt, ID: payment.ID,
	})
	if err != nil {
		return fmt.Errorf("review payment: %w", err)
	}
	return nil
}

func (r repository) WriteOff(ctx context.Context, writeOff usecase.WriteOffRecord) error {
	err := r.queries.InsertAdjustment(ctx, settlementdb.InsertAdjustmentParams{
		ID: r.ids.NewID(), SettlementID: writeOff.SettlementID, Kind: adjustWriteOff, Amount: writeOff.Amount, ByUser: writeOff.ByUser,
		CreatedAt: writeOff.At,
	})
	if err != nil {
		return fmt.Errorf("insert write off: %w", err)
	}
	return nil
}

func (r repository) IsPaymentProof(ctx context.Context, fileID, userID uuid.UUID) (bool, error) {
	isProof, err := r.queries.IsPaymentProof(ctx, settlementdb.IsPaymentProofParams{ID: fileID, OwnerUserID: userID})
	if err != nil {
		return false, fmt.Errorf("check payment proof: %w", err)
	}
	return isProof, nil
}

func (r repository) PaymentMethods(ctx context.Context, consignorID uuid.UUID) ([]usecase.PaymentMethod, error) {
	rows, err := r.queries.ListPaymentMethods(ctx, consignorID)
	if err != nil {
		return nil, fmt.Errorf("list payment methods: %w", err)
	}
	methods := make([]usecase.PaymentMethod, 0, len(rows))
	for _, row := range rows {
		methods = append(methods, usecase.PaymentMethod(row))
	}
	return methods, nil
}

func (r repository) Settlement(ctx context.Context, settlementID, orgID uuid.UUID) (usecase.SettlementRecord, error) {
	row, err := r.queries.GetSettlement(ctx, settlementdb.GetSettlementParams{ID: settlementID, OrgID: orgID})
	if err != nil {
		return usecase.SettlementRecord{}, notFoundOr(err, "get settlement")
	}
	zone, err := time.LoadLocation(row.StoreTimezone)
	if err != nil {
		return usecase.SettlementRecord{}, fmt.Errorf("load store zone: %w", err)
	}
	settlement := settlementOf(settlementdb.Settlement{
		ID: row.ID, Number: row.Number, PartnershipID: row.PartnershipID, ConsignorOrgID: row.ConsignorOrgID, Schedule: row.Schedule,
		Kind: row.Kind, ParentID: row.ParentID, DisputedSince: row.DisputedSince, ExtendedDays: row.ExtendedDays,
		PeriodStart: row.PeriodStart, PeriodEnd: row.PeriodEnd, Status: row.Status, GrossAmount: row.GrossAmount,
		StoreShareAmount: row.StoreShareAmount, ConsignorShareAmount: row.ConsignorShareAmount, CreditApplied: row.CreditApplied,
		ChargesTotal: row.ChargesTotal, AmountDue: row.AmountDue, PaidTotal: row.PaidTotal, DueDate: row.DueDate, IssuedAt: row.IssuedAt,
		PaidAt: row.PaidAt,
	})
	settlement.StoreID, settlement.ConsignorName, settlement.StoreName, settlement.StoreZone = row.StoreOrgID, row.ConsignorName, row.StoreName, zone
	return settlement, nil
}

func (r repository) Lines(ctx context.Context, settlementID uuid.UUID) ([]usecase.Line, error) {
	rows, err := r.queries.SettlementLines(ctx, &settlementID)
	if err != nil {
		return nil, fmt.Errorf("list settlement lines: %w", err)
	}
	lines := make([]usecase.Line, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, usecase.Line{
			ProductID: row.ProductID, ProductName: row.ProductName, PricingModel: row.PricingModel, RetailPrice: row.RetailPrice,
			DepositPrice: row.DepositPrice, CommissionBPS: database.OptionalInt(row.CommissionBps), Qty: int(row.Qty),
			Totals: domain.Totals{Gross: row.GrossAmount, Store: row.StoreAmount, Consignor: row.ConsignorAmount},
		})
	}
	return lines, nil
}

func (r repository) Counts(ctx context.Context, settlementID uuid.UUID) ([]usecase.CountRef, error) {
	rows, err := r.queries.SettlementCounts(ctx, &settlementID)
	if err != nil {
		return nil, fmt.Errorf("list settlement counts: %w", err)
	}
	counts := make([]usecase.CountRef, 0, len(rows))
	for _, row := range rows {
		counts = append(counts, usecase.CountRef{
			ID: row.ID, Number: row.Number, OccurredAt: row.OccurredAt, Status: row.Status, ReceivedAt: row.ReceivedAt, RecorderSide: row.RecorderSide,
		})
	}
	return counts, nil
}

func (r repository) Payments(ctx context.Context, settlementID uuid.UUID) ([]usecase.PaymentRecord, error) {
	rows, err := r.queries.ListPayments(ctx, settlementID)
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	payments := make([]usecase.PaymentRecord, 0, len(rows))
	for _, row := range rows {
		payments = append(payments, paymentOf(row))
	}
	return payments, nil
}

func (r repository) Settlements(ctx context.Context, query usecase.SettlementQuery) ([]usecase.SettlementRecord, error) {
	afterAt, afterID := database.AfterOf(query.After)
	rows, err := r.queries.ListSettlements(ctx, settlementdb.ListSettlementsParams{
		OrgID: query.OrgID, PartnershipID: query.PartnershipID, Status: query.Status, IsOpenOnly: query.IsOpenOnly, Query: query.Text,
		FromDate: query.FromDate, ToDate: query.ToDate, AfterAt: afterAt, AfterID: afterID, RowLimit: query.Limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list settlements: %w", err)
	}
	settlements := make([]usecase.SettlementRecord, 0, len(rows))
	for _, row := range rows {
		zone, err := time.LoadLocation(row.StoreTimezone)
		if err != nil {
			return nil, fmt.Errorf("load store zone: %w", err)
		}
		settlements = append(settlements, usecase.SettlementRecord{
			ID: row.ID, Number: row.Number, Kind: row.Kind, Status: row.Status, Bill: domain.Bill{AmountDue: row.AmountDue}, PaidTotal: row.PaidTotal,
			DueDate: row.DueDate, IssuedAt: row.IssuedAt, PartnershipID: row.PartnershipID, StoreID: row.StoreOrgID,
			ConsignorName: row.ConsignorName, StoreName: row.StoreName, StoreZone: zone,
		})
	}
	return settlements, nil
}
