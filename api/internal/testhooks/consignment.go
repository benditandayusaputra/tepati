//go:build testhooks

package testhooks

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/schedule/adapter/store/scheduledb"
	"github.com/benditandayusaputra/tepati/api/internal/testhooks/testhooksdb"
)

const (
	perishableShelfLife = 3
	hoursLookback       = 30
	defaultCategory     = "ROTI_KUE_BASAH"
)

type listingRequest struct {
	OrgID      uuid.UUID `json:"org_id"`
	Latitude   float64   `json:"latitude"`
	Longitude  float64   `json:"longitude"`
	StoreKind  string    `json:"store_kind"`
	Categories []string  `json:"categories"`
}

func (r routes) createListing(c fiber.Ctx) error {
	var request listingRequest
	if err := decodeBody(c, &request); err != nil {
		return badRequest(c, err)
	}
	err := pgx.BeginFunc(c.Context(), r.deps.Pool, func(tx pgx.Tx) error {
		queries := testhooksdb.New(tx)
		if request.StoreKind != "" {
			profile := testhooksdb.InsertStoreProfileParams{OrganizationID: request.OrgID, StoreKind: &request.StoreKind, UpdatedAt: r.clock.Now()}
			if err := queries.InsertStoreProfile(c.Context(), profile); err != nil {
				return err
			}
		}
		for _, category := range request.Categories {
			params := testhooksdb.InsertStoreCategoryParams{OrganizationID: request.OrgID, CategoryCode: category}
			if err := queries.InsertStoreCategory(c.Context(), params); err != nil {
				return err
			}
		}
		return queries.SetOrganizationLocation(c.Context(), testhooksdb.SetOrganizationLocationParams{
			Longitude: request.Longitude, Latitude: request.Latitude, IsListed: true, ID: request.OrgID,
		})
	})
	if err != nil {
		return fmt.Errorf("factory listing: %w", err)
	}
	return c.JSON(fiber.Map{"id": request.OrgID.String()})
}

type productRequest struct {
	ConsignorOrgID uuid.UUID `json:"consignor_org_id"`
	Name           string    `json:"name"`
	SKU            string    `json:"sku"`
	Category       string    `json:"category"`
	ShelfLifeDays  int32     `json:"shelf_life_days"`
}

func (r routes) createProduct(c fiber.Ctx) error {
	request := productRequest{Category: defaultCategory, ShelfLifeDays: 2}
	if err := decodeBody(c, &request); err != nil {
		return badRequest(c, err)
	}
	id := r.deps.IDs.NewID()
	err := testhooksdb.New(r.deps.Pool).InsertProduct(c.Context(), testhooksdb.InsertProductParams{
		ID: id, ConsignorOrgID: request.ConsignorOrgID, Sku: request.SKU, Name: request.Name, CategoryCode: request.Category,
		Unit: "bungkus", ShelfLifeDays: &request.ShelfLifeDays, IsPerishable: request.ShelfLifeDays <= perishableShelfLife, CreatedAt: r.clock.Now(),
	})
	if err != nil {
		return fmt.Errorf("factory product: %w", err)
	}
	return c.JSON(fiber.Map{"id": id.String()})
}

type termItem struct {
	ProductID     uuid.UUID `json:"product_id"`
	Model         string    `json:"model"`
	RetailPrice   int64     `json:"retail_price"`
	DepositPrice  *int64    `json:"deposit_price"`
	CommissionBPS *int32    `json:"commission_bps"`
}

type termsRequest struct {
	PartnershipID uuid.UUID  `json:"partnership_id"`
	Schedule      string     `json:"schedule"`
	Items         []termItem `json:"items"`
}

func (r routes) createTerms(c fiber.Ctx) error {
	request := termsRequest{Schedule: "ON_COUNT"}
	if err := decodeBody(c, &request); err != nil {
		return badRequest(c, err)
	}
	err := pgx.BeginFunc(c.Context(), r.deps.Pool, func(tx pgx.Tx) error {
		queries := testhooksdb.New(tx)
		agreementID, err := queries.ActiveAgreementID(c.Context(), request.PartnershipID)
		if err != nil {
			return err
		}
		schedule := testhooksdb.SetAgreementScheduleParams{SettlementSchedule: request.Schedule, PartnershipID: request.PartnershipID}
		if err := queries.SetAgreementSchedule(c.Context(), schedule); err != nil {
			return err
		}
		for _, item := range request.Items {
			err := queries.InsertAgreementItem(c.Context(), testhooksdb.InsertAgreementItemParams{
				ID: r.deps.IDs.NewID(), AgreementID: agreementID, ProductID: item.ProductID, PricingModel: item.Model,
				RetailPrice: item.RetailPrice, DepositPrice: item.DepositPrice, CommissionBps: item.CommissionBPS,
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("factory terms: %w", err)
	}
	return c.JSON(fiber.Map{"id": request.PartnershipID.String()})
}

type hoursRequest struct {
	OrgID          uuid.UUID `json:"org_id"`
	ClosedWeekdays []int     `json:"closed_weekdays"`
	OpenFrom       int       `json:"open_from"`
	OpenUntil      int       `json:"open_until"`
	ReceiveFrom    int       `json:"receive_from"`
	ReceiveUntil   int       `json:"receive_until"`
}

type minuteRange struct {
	Start int
	End   int
}

func (r routes) createStoreHours(c fiber.Ctx) error {
	request := hoursRequest{OpenFrom: 0, OpenUntil: 1440, ReceiveFrom: 0, ReceiveUntil: 1440}
	if err := decodeBody(c, &request); err != nil {
		return badRequest(c, err)
	}
	effectiveFrom := r.clock.Now().AddDate(0, 0, -hoursLookback)
	err := pgx.BeginFunc(c.Context(), r.deps.Pool, func(tx pgx.Tx) error {
		for weekday := range 7 {
			if err := insertDay(c.Context(), scheduledb.New(tx), request, dayDraft{weekday: weekday, from: effectiveFrom, at: r.clock.Now()}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("factory store hours: %w", err)
	}
	return c.JSON(fiber.Map{"id": request.OrgID.String()})
}

type dayDraft struct {
	weekday int
	from    time.Time
	at      time.Time
}

func insertDay(ctx context.Context, queries *scheduledb.Queries, request hoursRequest, draft dayDraft) error {
	open, receiving := []minuteRange{{request.OpenFrom, request.OpenUntil}}, []minuteRange{{request.ReceiveFrom, request.ReceiveUntil}}
	if slices.Contains(request.ClosedWeekdays, draft.weekday) {
		open, receiving = []minuteRange{}, []minuteRange{}
	}
	openJSON, err := json.Marshal(open)
	if err != nil {
		return err
	}
	receivingJSON, err := json.Marshal(receiving)
	if err != nil {
		return err
	}
	weekday, err := database.Int32(draft.weekday)
	if err != nil {
		return err
	}
	return queries.InsertStoreHours(ctx, scheduledb.InsertStoreHoursParams{
		OrganizationID: request.OrgID, Version: 1, EffectiveFrom: draft.from, Weekday: weekday,
		OpenRanges: openJSON, ReceivingRanges: receivingJSON, CreatedAt: draft.at,
	})
}
