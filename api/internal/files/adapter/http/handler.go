package http

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/files/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

const (
	publicCacheControl  = "public, max-age=31536000, immutable"
	privateCacheControl = "private, no-store"
)

type Handler struct {
	service   usecase.Service
	auth      *authhttp.Handler
	responder httpx.Responder
	logger    *slog.Logger
}

func NewHandler(service usecase.Service, auth *authhttp.Handler, responder httpx.Responder, logger *slog.Logger) *Handler {
	return &Handler{service: service, auth: auth, responder: responder, logger: logger}
}

func (h *Handler) Register(router fiber.Router) {
	router.Post("/files", h.auth.RequireSession, h.upload)
	router.Get("/files/:id", h.auth.OptionalSession, h.open)
}

type uploadResponse struct {
	ID          uuid.UUID `json:"id"`
	ContentType string    `json:"content_type"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
}

func (h *Handler) upload(c fiber.Ctx) error {
	principal, _ := authhttp.PrincipalOf(c)
	data, err := readUpload(c)
	if err != nil {
		return h.fail(c, domain.ErrUnsupportedType)
	}
	record, err := h.service.Upload(c.Context(), usecase.UploadInput{
		OwnerUserID: principal.UserID, Purpose: domain.Purpose(c.FormValue("purpose")),
		Source: domain.Source(c.FormValue("source")), Data: data,
	})
	if err != nil {
		return h.fail(c, err)
	}
	return h.responder.OK(c, uploadResponse{ID: record.ID, ContentType: record.ContentType, Width: record.Width, Height: record.Height})
}

func readUpload(c fiber.Ctx) ([]byte, error) {
	header, err := c.FormFile("file")
	if err != nil {
		return nil, fmt.Errorf("read form file: %w", err)
	}
	file, err := header.Open()
	if err != nil {
		return nil, fmt.Errorf("open form file: %w", err)
	}
	data, readErr := io.ReadAll(io.LimitReader(file, maxUploadRead))
	return data, errors.Join(readErr, file.Close())
}

const maxUploadRead = 1<<20 + 1

func (h *Handler) open(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.fail(c, domain.ErrNotFound)
	}
	var viewer *uuid.UUID
	if principal, found := authhttp.PrincipalOf(c); found {
		viewer = &principal.UserID
	}
	content, err := h.service.Open(c.Context(), viewer, id)
	if err != nil {
		return h.fail(c, err)
	}
	c.Set(fiber.HeaderContentType, content.ContentType)
	c.Set(fiber.HeaderCacheControl, cacheControl(content.IsPublic))
	c.Set("X-Content-Type-Options", "nosniff")
	return c.Send(content.Bytes)
}

func cacheControl(isPublic bool) string {
	if isPublic {
		return publicCacheControl
	}
	return privateCacheControl
}

func (h *Handler) fail(c fiber.Ctx, err error) error {
	fieldCodes := map[error]string{
		domain.ErrTooLarge: "FILE_TOO_LARGE", domain.ErrUnsupportedType: "FILE_TYPE",
		domain.ErrUnknownPurpose: "FILE_PURPOSE", domain.ErrUnknownSource: "FILE_SOURCE",
	}
	for target, code := range fieldCodes {
		if errors.Is(err, target) {
			fields := []httpx.FieldError{{Field: "file", Code: code, Message: httpx.FieldMessage(code)}}
			return h.responder.Fail(c, httpx.Failure{Status: http.StatusUnprocessableEntity, Code: httpx.CodeValidationFailed, Fields: fields})
		}
	}
	if errors.Is(err, domain.ErrNotFound) {
		return h.responder.Fail(c, httpx.Failure{Status: http.StatusNotFound, Code: httpx.CodeNotFound})
	}
	h.logger.Error("files request failed", slog.String("request_id", httpx.RequestID(c)), slog.String("error", err.Error()))
	return h.responder.Fail(c, httpx.Failure{Status: http.StatusInternalServerError, Code: httpx.CodeInternal})
}
