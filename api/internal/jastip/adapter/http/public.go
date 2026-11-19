package http

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	directory "github.com/benditandayusaputra/tepati/api/internal/directory/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	depositOnlyValue = "1"
	minTierFilter    = 2
	maxTierFilter    = 3
)

type ratingView struct {
	AverageTenths int `json:"average_tenths"`
	Count         int `json:"count"`
}

type sessionCardView struct {
	sessionView
	Tier          int          `json:"tier"`
	OrdersLeft    int          `json:"orders_left"`
	TrustLeft     int64        `json:"trust_left"`
	Rating        *ratingView  `json:"rating"`
	CityName      string       `json:"city_name"`
	Location      locationView `json:"location"`
	PhotoFileIDs  []uuid.UUID  `json:"photo_file_ids"`
	DistanceKm    *float64     `json:"distance_km"`
	DistanceLabel string       `json:"distance_label"`
}

type locationView struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type publicReviewView struct {
	Rating    int        `json:"rating"`
	Comment   string     `json:"comment"`
	Reply     string     `json:"reply"`
	CreatedAt time.Time  `json:"created_at"`
	RepliedAt *time.Time `json:"replied_at"`
}

type jastiperView struct {
	Name         string             `json:"name"`
	Slug         string             `json:"slug"`
	CityName     string             `json:"city_name"`
	Bio          string             `json:"bio"`
	Tier         int                `json:"tier"`
	Limit        int64              `json:"trust_limit"`
	Held         int64              `json:"trust_held"`
	IsFrozen     bool               `json:"is_frozen"`
	Rating       *ratingView        `json:"rating"`
	Reviews      []publicReviewView `json:"reviews"`
	Sessions     []sessionCardView  `json:"sessions"`
	WhatsApp     string             `json:"whatsapp"`
	LogoFileID   *uuid.UUID         `json:"logo_file_id"`
	PhotoFileIDs []uuid.UUID        `json:"photo_file_ids"`
	JoinedAt     time.Time          `json:"joined_at"`
	Location     locationView       `json:"location"`
}

func knownHandovers() map[string]bool {
	return map[string]bool{domain.HandMeetup: true, domain.HandCourier: true, domain.HandExpedit: true}
}

func knownSorts() map[string]bool {
	return map[string]bool{"deadline": true, "arrival": true, "tier": true, "distance": true}
}

func filterOf(c fiber.Ctx) usecase.SessionFilter {
	filter := usecase.SessionFilter{DepositOnly: c.Query("deposit") == depositOnlyValue, Text: c.Query("q")}
	if tier, err := strconv.Atoi(c.Query("min_tier")); err == nil && tier >= minTierFilter && tier <= maxTierFilter {
		filter.MinTier = tier
	}
	if handover := c.Query("handover"); knownHandovers()[handover] {
		filter.Handover = handover
	}
	if sort := c.Query("sort"); knownSorts()[sort] {
		filter.Sort = sort
	}
	latitude, latErr := strconv.ParseFloat(c.Query("lat"), 64)
	longitude, lngErr := strconv.ParseFloat(c.Query("lng"), 64)
	if latErr == nil && lngErr == nil {
		filter.Origin = &kernel.Point{Latitude: latitude, Longitude: longitude}
	}
	if arriveBy, err := time.Parse(dateLayout, c.Query("arrive_by")); err == nil {
		filter.ArriveBy = &arriveBy
	}
	return filter
}

func ratingViewOf(rating *usecase.Rating) *ratingView {
	if rating == nil {
		return nil
	}
	return &ratingView{AverageTenths: rating.AverageTenths, Count: rating.Count}
}

func sessionCardsOf(cards []usecase.SessionCard) []sessionCardView {
	views := make([]sessionCardView, 0, len(cards))
	for _, card := range cards {
		view := sessionCardView{
			sessionView: sessionViewOf(card.Session), Tier: card.Tier, OrdersLeft: card.OrdersLeft, TrustLeft: card.TrustLeft,
			Rating: ratingViewOf(card.Rating), CityName: card.Place.CityName,
			Location:     locationView{Latitude: card.Place.Latitude, Longitude: card.Place.Longitude},
			PhotoFileIDs: card.Place.PhotoFileIDs,
		}
		if meters := card.Place.DistanceMeters; meters != nil {
			km := directory.KmOf(*meters)
			view.DistanceKm, view.DistanceLabel = &km, directory.FormatKm(km)
		}
		views = append(views, view)
	}
	return views
}

func publicReviewsOf(reviews []usecase.PublicReview) []publicReviewView {
	views := make([]publicReviewView, 0, len(reviews))
	for _, review := range reviews {
		views = append(views, publicReviewView(review))
	}
	return views
}

func (h *Handler) openSessions(c fiber.Ctx) error {
	cards, err := h.service.OpenSessions(c.Context(), filterOf(c))
	return h.responder.Result(c, h.logger, sessionCardsOf(cards), err)
}

func (h *Handler) jastiper(c fiber.Ctx) error {
	view, err := h.service.Jastiper(c.Context(), c.Params("slug"))
	profile := view.Profile
	return h.responder.Result(c, h.logger, jastiperView{
		Name: profile.Name, Slug: profile.Slug, CityName: profile.CityName, Bio: profile.Bio, Tier: profile.Tier,
		Limit: view.Limit, Held: view.Held, IsFrozen: view.IsFrozen, Rating: ratingViewOf(view.Rating),
		Reviews: publicReviewsOf(view.Reviews), Sessions: sessionCardsOf(view.Sessions),
		WhatsApp: profile.WhatsApp, LogoFileID: profile.LogoFileID, PhotoFileIDs: profile.PhotoFileIDs,
		JoinedAt: profile.JoinedAt,
		Location: locationView{Latitude: profile.Location.Latitude, Longitude: profile.Location.Longitude},
	}, err)
}
