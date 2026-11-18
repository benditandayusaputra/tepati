package httpx

import (
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	queryParam        = "q"
	fromParam         = "from"
	toParam           = "to"
	cursorParam       = "cursor"
	maxQueryRunes     = 100
	cursorSeparator   = "_"
	codeTextTooLong   = "TEXT_TOO_LONG"
	codeDateInvalid   = "DATE_INVALID"
	codeCursorInvalid = "CURSOR_INVALID"
)

var errCursorInvalid = kernel.Invalid(cursorParam, codeCursorInvalid)

func ListFilterOf(c fiber.Ctx) (kernel.ListFilter, error) {
	text, err := textParam(c)
	if err != nil {
		return kernel.ListFilter{}, err
	}
	from, to, err := rangeOf(c)
	if err != nil {
		return kernel.ListFilter{}, err
	}
	after, err := cursorOf(c)
	if err != nil {
		return kernel.ListFilter{}, err
	}
	return kernel.ListFilter{Text: text, From: from, To: to, After: after}, nil
}

func textParam(c fiber.Ctx) (string, error) {
	text := strings.TrimSpace(c.Query(queryParam))
	if utf8.RuneCountInString(text) > maxQueryRunes {
		return "", kernel.Invalid(queryParam, codeTextTooLong)
	}
	return text, nil
}

func rangeOf(c fiber.Ctx) (*time.Time, *time.Time, error) {
	from, err := dateParam(c, fromParam)
	if err != nil {
		return nil, nil, err
	}
	to, err := dateParam(c, toParam)
	if err != nil {
		return nil, nil, err
	}
	if from != nil && to != nil && to.Before(*from) {
		return nil, nil, kernel.Invalid(toParam, codeDateInvalid)
	}
	return from, to, nil
}

func dateParam(c fiber.Ctx, name string) (*time.Time, error) {
	value := c.Query(name)
	if value == "" {
		return nil, nil
	}
	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return nil, kernel.Invalid(name, codeDateInvalid)
	}
	return &date, nil
}

func cursorOf(c fiber.Ctx) (*kernel.Cursor, error) {
	value := c.Query(cursorParam)
	if value == "" {
		return nil, nil
	}
	cursor, err := DecodeCursor(value)
	if err != nil {
		return nil, err
	}
	return &cursor, nil
}

func OptionalID(value string) *uuid.UUID {
	id, err := uuid.Parse(value)
	if err != nil {
		return nil
	}
	return &id
}

func EncodeCursor(cursor kernel.Cursor) string {
	plain := strconv.FormatInt(cursor.At.UnixMicro(), 10) + cursorSeparator + hex.EncodeToString(cursor.ID[:])
	return base64.RawURLEncoding.EncodeToString([]byte(plain))
}

func DecodeCursor(value string) (kernel.Cursor, error) {
	plain, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return kernel.Cursor{}, errCursorInvalid
	}
	micros, hexID, found := strings.Cut(string(plain), cursorSeparator)
	if !found {
		return kernel.Cursor{}, errCursorInvalid
	}
	at, err := strconv.ParseInt(micros, 10, 64)
	if err != nil {
		return kernel.Cursor{}, errCursorInvalid
	}
	raw, err := hex.DecodeString(hexID)
	if err != nil {
		return kernel.Cursor{}, errCursorInvalid
	}
	id, err := uuid.FromBytes(raw)
	if err != nil {
		return kernel.Cursor{}, errCursorInvalid
	}
	return kernel.Cursor{At: time.UnixMicro(at).UTC(), ID: id}, nil
}

func (r Responder) Page(c fiber.Ctx, data any, next *kernel.Cursor) error {
	hasMore := next != nil
	envelope := Envelope{Code: CodeOK, Message: Message(CodeOK, nil), Data: data, Meta: Meta{HasMore: &hasMore}}
	if hasMore {
		encoded := EncodeCursor(*next)
		envelope.Meta.NextCursor = &encoded
	}
	return r.write(c, http.StatusOK, envelope)
}

func ZoneName(zone *time.Location) string {
	if zone == nil {
		return ""
	}
	return zone.String()
}
