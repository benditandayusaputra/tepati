package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/drop/adapter/store/dropdb"
	"github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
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

func (r repository) InsertDrop(ctx context.Context, drop usecase.DropRecord) error {
	err := r.queries.InsertDrop(ctx, dropdb.InsertDropParams{
		ID: drop.ID, Number: drop.Number, PartnershipID: drop.PartnershipID, AgreementID: drop.AgreementID, StoreOrgID: drop.StoreID,
		RecorderSide: drop.RecorderSide, RecorderOrgID: drop.RecorderOrgID, Status: drop.Status, DeliveryMethod: optional(drop.DeliveryMethod),
		CourierName: drop.Courier.Name, CourierService: drop.Courier.Service, CourierRef: drop.Courier.Ref, DispatchedAt: drop.DispatchedAt,
		OccurredAt: drop.OccurredAt, ReceivedAt: drop.ReceivedAt, RecordedBy: drop.RecordedBy, IdempotencyKey: drop.IdempotencyKey,
	})
	if err != nil {
		return fmt.Errorf("insert drop: %w", err)
	}
	return nil
}

func (r repository) InsertItem(ctx context.Context, item usecase.ItemRecord) error {
	declared, err := database.Int32(item.QtyDeclared)
	if err != nil {
		return err
	}
	received, err := database.OptionalInt32(item.QtyReceived)
	if err != nil {
		return err
	}
	bps, err := database.OptionalInt32(item.Term.CommissionBPS)
	if err != nil {
		return err
	}
	err = r.queries.InsertDropItem(ctx, dropdb.InsertDropItemParams{
		ID: item.ID, DropID: item.DropID, ProductID: item.ProductID, AgreementItemID: item.Term.AgreementItemID, ExpiryDate: item.ExpiresOn,
		QtyDeclared: declared, QtyReceived: received, Condition: optional(item.Condition), PricingModel: item.Term.PricingModel,
		RetailPrice: item.Term.RetailPrice, DepositPrice: item.Term.DepositPrice, CommissionBps: bps, StockedAt: item.StockedAt,
	})
	if err != nil {
		return fmt.Errorf("insert drop item: %w", err)
	}
	return nil
}

func (r repository) LockDrop(ctx context.Context, dropID uuid.UUID) (usecase.DropRecord, error) {
	row, err := r.queries.LockDrop(ctx, dropID)
	if err != nil {
		return usecase.DropRecord{}, notFoundOr(err, "lock drop")
	}
	return dropOf(row), nil
}

func (r repository) DropOwners(ctx context.Context, dropID uuid.UUID) (uuid.UUID, uuid.UUID, error) {
	row, err := r.queries.GetDropPartnership(ctx, dropID)
	if err != nil {
		return uuid.Nil, uuid.Nil, notFoundOr(err, "get drop owners")
	}
	return row.PartnershipID, row.StoreOrgID, nil
}

func dropOf(row dropdb.Drop) usecase.DropRecord {
	return usecase.DropRecord{
		ID: row.ID, Number: row.Number, PartnershipID: row.PartnershipID, AgreementID: row.AgreementID, StoreID: row.StoreOrgID,
		RecorderSide: row.RecorderSide, RecorderOrgID: row.RecorderOrgID, Status: row.Status, DeliveryMethod: valueOf(row.DeliveryMethod),
		Courier:      usecase.Courier{Name: row.CourierName, Service: row.CourierService, Ref: row.CourierRef},
		DispatchedAt: row.DispatchedAt, ArrivedAt: row.ArrivedAt, ArrivalMethod: valueOf(row.ArrivalMethod),
		DistanceBucket: valueOf(row.ArrivalDistanceBucket), OccurredAt: row.OccurredAt, ReceivedAt: row.ReceivedAt,
		RecordedBy: row.RecordedBy, ConfirmedAt: row.ConfirmedAt, ConfirmMethod: valueOf(row.ConfirmMethod), IdempotencyKey: row.IdempotencyKey,
	}
}

func (r repository) UpdateStatus(ctx context.Context, change usecase.StatusChange) error {
	params := dropdb.UpdateDropStatusParams{Status: change.Status, UpdatedAt: change.At, ID: change.DropID, ConfirmedBy: change.ConfirmedBy}
	if change.ConfirmMethod != "" {
		params.ConfirmedAt, params.ConfirmMethod = &change.At, &change.ConfirmMethod
	}
	if change.CancelReason != "" {
		params.CancelledAt, params.CancelReason = &change.At, &change.CancelReason
	}
	if err := r.queries.UpdateDropStatus(ctx, params); err != nil {
		return fmt.Errorf("update drop status: %w", err)
	}
	return nil
}

func (r repository) MarkArrived(ctx context.Context, arrival usecase.Arrival) error {
	err := r.queries.MarkDropArrived(ctx, dropdb.MarkDropArrivedParams{
		ArrivedAt: &arrival.At, ArrivalMethod: &arrival.Method, ArrivalDistanceBucket: &arrival.DistanceBucket, ID: arrival.DropID,
	})
	if err != nil {
		return fmt.Errorf("mark drop arrived: %w", err)
	}
	return nil
}

func (r repository) SetReceived(ctx context.Context, item usecase.ItemRecord) error {
	received, err := database.OptionalInt32(item.QtyReceived)
	if err != nil {
		return err
	}
	err = r.queries.SetItemReceived(ctx, dropdb.SetItemReceivedParams{QtyReceived: received, Condition: optional(item.Condition), StockedAt: item.StockedAt, ID: item.ID})
	if err != nil {
		return fmt.Errorf("set item received: %w", err)
	}
	return nil
}

func (r repository) HasStockMovedOut(ctx context.Context, dropID uuid.UUID) (bool, error) {
	moved, err := r.queries.HasStockMovedOut(ctx, dropID)
	if err != nil {
		return false, fmt.Errorf("check stock moved: %w", err)
	}
	return moved, nil
}

func (r repository) Drop(ctx context.Context, dropID, orgID uuid.UUID) (usecase.DropRecord, error) {
	row, err := r.queries.GetDrop(ctx, dropdb.GetDropParams{ID: dropID, OrgID: orgID})
	if err != nil {
		return usecase.DropRecord{}, notFoundOr(err, "get drop")
	}
	zone, err := time.LoadLocation(row.StoreTimezone)
	if err != nil {
		return usecase.DropRecord{}, fmt.Errorf("load store zone: %w", err)
	}
	drop := dropOf(dropdb.Drop{
		ID: row.ID, Number: row.Number, PartnershipID: row.PartnershipID, AgreementID: row.AgreementID, StoreOrgID: row.StoreOrgID,
		RecorderSide: row.RecorderSide, RecorderOrgID: row.RecorderOrgID, Status: row.Status, DeliveryMethod: row.DeliveryMethod,
		CourierName: row.CourierName, CourierService: row.CourierService, CourierRef: row.CourierRef, DispatchedAt: row.DispatchedAt,
		ArrivedAt: row.ArrivedAt, ArrivalMethod: row.ArrivalMethod, ArrivalDistanceBucket: row.ArrivalDistanceBucket,
		OccurredAt: row.OccurredAt, ReceivedAt: row.ReceivedAt, RecordedBy: row.RecordedBy, ConfirmedAt: row.ConfirmedAt,
		ConfirmMethod: row.ConfirmMethod, IdempotencyKey: row.IdempotencyKey,
	})
	drop.ConsignorID, drop.ConsignorName, drop.StoreName, drop.StoreZone = row.ConsignorOrgID, row.ConsignorName, row.StoreName, zone
	drop.ConfirmedByName = row.ConfirmedByName
	return drop, nil
}

func (r repository) Items(ctx context.Context, dropID uuid.UUID) ([]usecase.ItemRecord, error) {
	rows, err := r.queries.ListDropItems(ctx, dropID)
	if err != nil {
		return nil, fmt.Errorf("list drop items: %w", err)
	}
	items := make([]usecase.ItemRecord, 0, len(rows))
	for _, row := range rows {
		items = append(items, usecase.ItemRecord{
			ID: row.ID, DropID: row.DropID, ProductID: row.ProductID, ProductName: row.ProductName, SKU: row.Sku, Unit: row.Unit,
			ExpiresOn: row.ExpiryDate, QtyDeclared: int(row.QtyDeclared), QtyReceived: database.OptionalInt(row.QtyReceived),
			Condition: valueOf(row.Condition), StockedAt: row.StockedAt,
			Term: usecase.Term{
				AgreementItemID: row.AgreementItemID, ProductID: row.ProductID, ProductName: row.ProductName, PricingModel: row.PricingModel,
				RetailPrice: row.RetailPrice, DepositPrice: row.DepositPrice, CommissionBPS: database.OptionalInt(row.CommissionBps),
			},
		})
	}
	return items, nil
}

func (r repository) Events(ctx context.Context, dropID uuid.UUID) ([]usecase.EventView, error) {
	rows, err := r.queries.ListDropEvents(ctx, dropID)
	if err != nil {
		return nil, fmt.Errorf("list drop events: %w", err)
	}
	events := make([]usecase.EventView, 0, len(rows))
	for _, row := range rows {
		payload := map[string]any{}
		if err := json.Unmarshal(row.Payload, &payload); err != nil {
			return nil, fmt.Errorf("decode drop event: %w", err)
		}
		events = append(events, usecase.EventView{Kind: row.Kind, At: row.At, Payload: payload, SealCode: row.SealCode})
	}
	return events, nil
}

func (r repository) EvidenceOf(ctx context.Context, dropID uuid.UUID) ([]usecase.Evidence, error) {
	rows, err := r.queries.ListDropEvidence(ctx, dropID)
	if err != nil {
		return nil, fmt.Errorf("list drop evidence: %w", err)
	}
	evidence := make([]usecase.Evidence, 0, len(rows))
	for _, row := range rows {
		evidence = append(evidence, usecase.Evidence{DropID: dropID, Stage: row.Stage, FileID: row.FileID, At: row.ReceivedAt, DistanceBucket: valueOf(row.DistanceBucket)})
	}
	return evidence, nil
}

func (r repository) Drops(ctx context.Context, query usecase.DropQuery) ([]usecase.DropRecord, error) {
	afterAt, afterID := database.AfterOf(query.After)
	rows, err := r.queries.ListDrops(ctx, dropdb.ListDropsParams{
		OrgID: query.OrgID, PartnershipID: query.PartnershipID, Status: query.Status, Query: query.Text,
		FromDate: query.FromDate, ToDate: query.ToDate, AfterAt: afterAt, AfterID: afterID, RowLimit: kernel.ListFetchLimit,
	})
	if err != nil {
		return nil, fmt.Errorf("list drops: %w", err)
	}
	drops := make([]usecase.DropRecord, 0, len(rows))
	for _, row := range rows {
		zone, err := time.LoadLocation(row.StoreTimezone)
		if err != nil {
			return nil, fmt.Errorf("load store zone: %w", err)
		}
		drops = append(drops, usecase.DropRecord{
			ID: row.ID, Number: row.Number, Status: row.Status, RecorderSide: row.RecorderSide, OccurredAt: row.OccurredAt,
			PartnershipID: row.PartnershipID, DeliveryMethod: valueOf(row.DeliveryMethod), ConsignorName: row.ConsignorName,
			StoreName: row.StoreName, ConsignorID: row.ConsignorOrgID, QtyDeclared: int(row.QtyDeclared), StoreZone: zone,
		})
	}
	return drops, nil
}
