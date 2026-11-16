//go:build testhooks

package testhooks

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/benditandayusaputra/tepati/api/internal/org/adapter/store/orgdb"
	"github.com/benditandayusaputra/tepati/api/internal/testhooks/testhooksdb"
)

const (
	defaultCityCode           = "33.74"
	defaultOrganizationType   = "STORE"
	defaultNoticeCutoffDays   = 1
	defaultNoticeCutoffMinute = 1020
	factoryWhatsApp           = "6281234567890"
)

type organizationRequest struct {
	OwnerUserID uuid.UUID `json:"owner_user_id"`
	Type        string    `json:"type"`
	Name        string    `json:"name"`
	CityCode    string    `json:"city_code"`
}

type organizationResponse struct {
	ID       string `json:"id"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Timezone string `json:"timezone"`
}

func decodeBody(c fiber.Ctx, target any) error {
	if len(c.Body()) == 0 {
		return nil
	}
	return json.Unmarshal(c.Body(), target)
}

func badRequest(c fiber.Ctx, err error) error {
	return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
}

func (r routes) createOrganization(c fiber.Ctx) error {
	request := organizationRequest{Type: defaultOrganizationType, CityCode: defaultCityCode}
	if err := decodeBody(c, &request); err != nil {
		return badRequest(c, err)
	}
	draft := organizationDraft{id: r.deps.IDs.NewID(), request: request, at: r.clock.Now()}
	if draft.request.Name == "" {
		draft.request.Name = "Usaha Uji " + draft.id.String()[:8]
	}
	var timezone string
	err := pgx.BeginFunc(c.Context(), r.deps.Pool, func(tx pgx.Tx) error {
		var err error
		timezone, err = insertOrganization(c.Context(), orgdb.New(tx), draft)
		return err
	})
	if err != nil {
		return fmt.Errorf("factory organization: %w", err)
	}
	return c.JSON(organizationResponse{ID: draft.id.String(), Slug: draft.slug(), Name: draft.request.Name, Timezone: timezone})
}

type organizationDraft struct {
	id      uuid.UUID
	request organizationRequest
	at      time.Time
}

func (d organizationDraft) slug() string {
	return "uji-" + d.id.String()
}

func insertOrganization(ctx context.Context, queries *orgdb.Queries, draft organizationDraft) (string, error) {
	city, err := queries.GetCity(ctx, draft.request.CityCode)
	if err != nil {
		return "", fmt.Errorf("get city: %w", err)
	}
	province, err := queries.GetProvince(ctx, city.ProvinceCode)
	if err != nil {
		return "", fmt.Errorf("get province: %w", err)
	}
	err = queries.CreateOrganization(ctx, orgdb.CreateOrganizationParams{
		ID: draft.id, Type: draft.request.Type, Name: draft.request.Name, Slug: draft.slug(),
		Description: "Usaha contoh untuk pengujian.", Whatsapp: factoryWhatsApp, Address: "Jl. Contoh No. 1",
		ProvinceCode: province.Code, CityCode: city.Code, District: "Kecamatan Contoh", Timezone: province.Timezone,
		CreatedAt: draft.at,
	})
	if err != nil {
		return "", fmt.Errorf("create organization: %w", err)
	}
	membership := orgdb.CreateMembershipParams{OrganizationID: draft.id, UserID: draft.request.OwnerUserID, CreatedAt: draft.at}
	return province.Timezone, queries.CreateMembership(ctx, membership)
}

type partnershipRequest struct {
	StoreOrgID         uuid.UUID `json:"store_org_id"`
	ConsignorOrgID     uuid.UUID `json:"consignor_org_id"`
	NoticeCutoffDays   int32     `json:"notice_cutoff_days"`
	NoticeCutoffMinute int32     `json:"notice_cutoff_minute"`
}

func (r routes) createPartnership(c fiber.Ctx) error {
	request := partnershipRequest{NoticeCutoffDays: defaultNoticeCutoffDays, NoticeCutoffMinute: defaultNoticeCutoffMinute}
	if err := decodeBody(c, &request); err != nil {
		return badRequest(c, err)
	}
	partnershipID, agreementID, now := r.deps.IDs.NewID(), r.deps.IDs.NewID(), r.clock.Now()
	err := pgx.BeginFunc(c.Context(), r.deps.Pool, func(tx pgx.Tx) error {
		queries := testhooksdb.New(tx)
		err := queries.InsertPartnership(c.Context(), testhooksdb.InsertPartnershipParams{
			ID: partnershipID, ConsignorOrgID: request.ConsignorOrgID, StoreOrgID: request.StoreOrgID, CreatedAt: now,
		})
		if err != nil {
			return err
		}
		return queries.InsertAgreement(c.Context(), testhooksdb.InsertAgreementParams{
			ID: agreementID, PartnershipID: partnershipID, NoticeCutoffDays: request.NoticeCutoffDays,
			NoticeCutoffTime: request.NoticeCutoffMinute, CreatedAt: now,
		})
	})
	if err != nil {
		return fmt.Errorf("factory partnership: %w", err)
	}
	return c.JSON(fiber.Map{"id": partnershipID.String()})
}
