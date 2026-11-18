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

func storedShipping(session usecase.Session) string {
	if session.Handover == domain.HandMeetup {
		return shippingNone
	}
	return session.Terms.ShippingModel
}

func (r repository) UpdateDraftSession(ctx context.Context, session usecase.Session, at time.Time) error {
	terms := session.Terms
	err := r.queries.UpdateDraftSession(ctx, jastipdb.UpdateDraftSessionParams{
		ID: session.ID, Title: session.Title, Description: session.Description, OrderDeadline: session.OrderDeadline,
		ShopStart: session.ShopStart, ShopEnd: session.ShopEnd, ArriveFrom: session.ArriveFrom, ArriveTo: session.ArriveTo,
		Handover: session.Handover, ShippingModel: storedShipping(session), ShippingFlat: terms.ShippingFlat,
		ShippingEstimate: terms.ShippingEstimate, ShippingCap: terms.ShippingCap, FeeModel: terms.FeeModel,
		FeeBps: int32OrZero(terms.FeeBPS), FeePerUnit: terms.FeePerUnit, FeeMinimum: terms.FeeMinimum, Schemes: session.Schemes,
		DepositBps: int32OrZero(terms.DepositBPS), ApprovalMinutes: int32OrZero(int64(session.ApprovalMinutes)),
		CompensationBps: int32OrZero(terms.CompensationBPS), OrderQuota: int32OrZero(int64(session.OrderQuota)),
		UnitQuota: int32OrZero(int64(session.UnitQuota)), UpdatedAt: at,
	})
	if database.IsCheckViolation(err) {
		return kernel.Invalid("title", "SESSION_INVALID")
	}
	return wrap(err, "update draft session")
}

func (r repository) AdjustSession(ctx context.Context, sessionID uuid.UUID, change usecase.SessionChange) error {
	limits := change.Limits
	err := r.queries.AdjustSession(ctx, jastipdb.AdjustSessionParams{
		ID: sessionID, Description: limits.Description, OrderDeadline: limits.OrderDeadline,
		OrderQuota: int32OrZero(int64(limits.OrderQuota)), UnitQuota: int32OrZero(int64(limits.UnitQuota)),
		Status: change.Status, UpdatedAt: change.At,
	})
	if database.IsCheckViolation(err) {
		return kernel.Invalid("description", "DESCRIPTION_LENGTH")
	}
	return wrap(err, "adjust session")
}

func (r repository) SetSessionStatus(ctx context.Context, sessionID uuid.UUID, status string, at time.Time) error {
	return wrap(r.queries.SetSessionStatus(ctx, jastipdb.SetSessionStatusParams{ID: sessionID, Status: status, UpdatedAt: at}), "set session status")
}

func (r repository) SessionHasPurchases(ctx context.Context, sessionID uuid.UUID) (bool, error) {
	hasPurchases, err := r.queries.SessionHasPurchases(ctx, sessionID)
	return hasPurchases, wrap(err, "session has purchases")
}

func (r repository) LockItem(ctx context.Context, itemID uuid.UUID) (usecase.Item, error) {
	row, err := r.queries.LockCatalogItem(ctx, itemID)
	if err != nil {
		return usecase.Item{}, notFoundOr(err, "lock catalog item")
	}
	return usecase.Item{
		ID: row.ID, SessionID: row.SessionID, Name: row.Name, Place: row.Place, Estimate: row.Estimate,
		PerBuyerLimit: int(row.PerBuyerLimit), CreatedAt: row.CreatedAt,
	}, nil
}

func (r repository) UpdateItem(ctx context.Context, item usecase.Item) error {
	err := r.queries.UpdateCatalogItem(ctx, jastipdb.UpdateCatalogItemParams{
		ID: item.ID, Name: item.Name, Place: item.Place, Estimate: item.Estimate, PerBuyerLimit: int32OrZero(int64(item.PerBuyerLimit)),
	})
	if database.IsCheckViolation(err) {
		return kernel.Invalid("name", "ITEM_INVALID")
	}
	return wrap(err, "update catalog item")
}

func (r repository) DeleteItem(ctx context.Context, itemID uuid.UUID) error {
	return wrap(r.queries.DeleteCatalogItem(ctx, itemID), "delete catalog item")
}
