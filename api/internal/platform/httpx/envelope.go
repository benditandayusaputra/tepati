package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const requestIDKey = "request_id"

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	NewID() uuid.UUID
}

type Envelope struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Data    any          `json:"data,omitempty"`
	Errors  []FieldError `json:"errors,omitempty"`
	Meta    Meta         `json:"meta"`
}

type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Meta struct {
	RequestID  string    `json:"request_id"`
	ServerTime time.Time `json:"server_time"`
	NextCursor *string   `json:"next_cursor,omitempty"`
	HasMore    *bool     `json:"has_more,omitempty"`
}

type Failure struct {
	Status int
	Code   string
	Params map[string]string
	Fields []FieldError
}

type Responder struct {
	Clock Clock
}

func (r Responder) OK(c fiber.Ctx, data any) error {
	return r.write(c, http.StatusOK, Envelope{Code: CodeOK, Message: Message(CodeOK, nil), Data: data})
}

func (r Responder) Fail(c fiber.Ctx, failure Failure) error {
	params := failure.Params
	if failure.Code == CodeInternal {
		params = map[string]string{"request_id": RequestID(c)}
	}
	envelope := Envelope{Code: failure.Code, Message: Message(failure.Code, params), Errors: failure.Fields}
	return r.write(c, failure.Status, envelope)
}

func (r Responder) write(c fiber.Ctx, status int, envelope Envelope) error {
	envelope.Meta.RequestID = RequestID(c)
	envelope.Meta.ServerTime = r.Clock.Now()
	if err := c.Status(status).JSON(envelope); err != nil {
		return fmt.Errorf("write response: %w", err)
	}
	return nil
}

func RequestIDMiddleware(ids IDGenerator) fiber.Handler {
	return func(c fiber.Ctx) error {
		requestID := ids.NewID().String()
		c.Locals(requestIDKey, requestID)
		c.Set("X-Request-ID", requestID)
		return c.Next()
	}
}

func RequestID(c fiber.Ctx) string {
	requestID, _ := c.Locals(requestIDKey).(string)
	return requestID
}

var ErrMalformedBody = errors.New("malformed request body")

func DecodeStrict(c fiber.Ctx, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(c.Body()))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("%w: %w", ErrMalformedBody, err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%w: trailing data", ErrMalformedBody)
	}
	return nil
}
