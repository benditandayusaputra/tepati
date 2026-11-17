//go:build testhooks

package testhooks

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesstore "github.com/benditandayusaputra/tepati/api/internal/files/adapter/store"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	filesusecase "github.com/benditandayusaputra/tepati/api/internal/files/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testhooks/testhooksdb"
)

const (
	sideStore          = "STORE"
	evidenceKeyPattern = "uji/%s.jpg"
	evidenceType       = "image/jpeg"
)

type parties struct {
	storeOwner     uuid.UUID
	consignorOwner uuid.UUID
}

func (r routes) partiesOf(ctx context.Context, partnershipID uuid.UUID) (parties, error) {
	queries := testhooksdb.New(r.deps.Pool)
	row, err := queries.PartnershipParties(ctx, partnershipID)
	if err != nil {
		return parties{}, fmt.Errorf("partnership parties: %w", err)
	}
	store, err := queries.OrganizationOwner(ctx, row.StoreOrgID)
	if err != nil {
		return parties{}, fmt.Errorf("store owner: %w", err)
	}
	consignor, err := queries.OrganizationOwner(ctx, row.ConsignorOrgID)
	if err != nil {
		return parties{}, fmt.Errorf("consignor owner: %w", err)
	}
	return parties{storeOwner: store, consignorOwner: consignor}, nil
}

func (r routes) evidenceFile(ctx context.Context, ownerID uuid.UUID) (uuid.UUID, error) {
	id := r.deps.IDs.NewID()
	err := filesstore.Insert(ctx, r.deps.Pool, filesusecase.Record{
		ID: id, OwnerUserID: ownerID, Purpose: filesdomain.PurposeEvidence, Visibility: filesdomain.VisibilityPrivate,
		ContentType: evidenceType, StorageKey: fmt.Sprintf(evidenceKeyPattern, id), SHA256: id[:], Source: filesdomain.SourceCamera,
		Size: 1, Width: 1, Height: 1, CreatedAt: r.clock.Now(),
	})
	return id, err
}

type stockRequest struct {
	PartnershipID uuid.UUID `json:"partnership_id"`
	ProductID     uuid.UUID `json:"product_id"`
	Qty           int       `json:"qty"`
}

func (r routes) createStock(c fiber.Ctx) error {
	var request stockRequest
	if err := decodeBody(c, &request); err != nil {
		return badRequest(c, err)
	}
	people, err := r.partiesOf(c.Context(), request.PartnershipID)
	if err != nil {
		return err
	}
	photo, err := r.evidenceFile(c.Context(), people.storeOwner)
	if err != nil {
		return err
	}
	id, err := r.deps.Drops.RecordByStore(c.Context(), dropusecase.Actor{UserID: people.storeOwner}, dropusecase.StoreRecordInput{
		PartnershipID: request.PartnershipID, Lines: []dropusecase.LineInput{{ProductID: request.ProductID, Qty: request.Qty}},
		PhotoFileIDs: []uuid.UUID{photo}, IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		return badRequest(c, err)
	}
	if err := r.deps.Drops.ConfirmByConsignor(c.Context(), dropusecase.Actor{UserID: people.consignorOwner}, id); err != nil {
		return badRequest(c, err)
	}
	return c.JSON(fiber.Map{"id": id.String()})
}

type countRequest struct {
	PartnershipID uuid.UUID `json:"partnership_id"`
	ProductID     uuid.UUID `json:"product_id"`
	Side          string    `json:"side"`
	Expected      int       `json:"expected"`
	Remaining     int       `json:"remaining"`
	Returned      int       `json:"returned"`
}

func (r routes) createCount(c fiber.Ctx) error {
	var request countRequest
	if err := decodeBody(c, &request); err != nil {
		return badRequest(c, err)
	}
	people, err := r.partiesOf(c.Context(), request.PartnershipID)
	if err != nil {
		return err
	}
	recorder := people.consignorOwner
	if request.Side == sideStore {
		recorder = people.storeOwner
	}
	line := countusecase.LineInput{ProductID: request.ProductID, ExpectedQty: request.Expected, RemainingQty: request.Remaining, ReturnedQty: request.Returned}
	if request.Returned > 0 {
		line.ReturnReason = "UNSOLD"
	}
	id, err := r.deps.Counts.Record(c.Context(), countusecase.Actor{UserID: recorder}, countusecase.RecordInput{
		PartnershipID: request.PartnershipID, Lines: []countusecase.LineInput{line}, IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		return badRequest(c, err)
	}
	return c.JSON(fiber.Map{"id": id.String()})
}
