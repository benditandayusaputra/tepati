package httpx_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

type fixedClock struct{ at time.Time }

func (c fixedClock) Now() time.Time { return c.at }

func localDate(day int) *time.Time {
	date := time.Date(2026, time.November, day, 0, 0, 0, 0, time.UTC)
	return &date
}

func parseFilter(t *testing.T, query string) (kernel.ListFilter, error) {
	t.Helper()
	var filter kernel.ListFilter
	var parseErr error
	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		filter, parseErr = httpx.ListFilterOf(c)
		return c.SendStatus(http.StatusNoContent)
	})
	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/?"+query, nil))
	if err != nil {
		t.Fatal(err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatal(err)
	}
	return filter, parseErr
}

func fieldOf(err error) kernel.FieldError {
	var validation kernel.ValidationError
	if !errors.As(err, &validation) || len(validation.Fields) != 1 {
		return kernel.FieldError{}
	}
	return validation.Fields[0]
}

func TestSpec26_10_ListFilterParsesAndValidatesQuery(t *testing.T) {
	cases := []struct {
		name      string
		query     string
		want      kernel.ListFilter
		wantField kernel.FieldError
	}{
		{name: "kueri kosong memberi saringan nol", query: ""},
		{name: "teks dipangkas", query: "q=%20roti%20", want: kernel.ListFilter{Text: "roti"}},
		{
			name: "rentang dua tanggal", query: "from=2026-11-01&to=2026-11-17",
			want: kernel.ListFilter{From: localDate(1), To: localDate(17)},
		},
		{name: "hanya dari", query: "from=2026-11-01", want: kernel.ListFilter{From: localDate(1)}},
		{name: "hanya sampai", query: "to=2026-11-17", want: kernel.ListFilter{To: localDate(17)}},
		{name: "sampai sebelum dari", query: "from=2026-11-17&to=2026-11-01", wantField: kernel.FieldError{Field: "to", Code: "DATE_INVALID"}},
		{name: "tanggal salah bentuk", query: "from=17-11-2026", wantField: kernel.FieldError{Field: "from", Code: "DATE_INVALID"}},
		{name: "sampai salah bentuk", query: "to=besok", wantField: kernel.FieldError{Field: "to", Code: "DATE_INVALID"}},
		{name: "teks 101 huruf", query: "q=" + strings.Repeat("a", 101), wantField: kernel.FieldError{Field: "q", Code: "TEXT_TOO_LONG"}},
		{name: "kursor rusak", query: "cursor=xyz", wantField: kernel.FieldError{Field: "cursor", Code: "CURSOR_INVALID"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			filter, err := parseFilter(t, tc.query)
			if got := fieldOf(err); got != tc.wantField {
				t.Fatalf("error = %v, want %+v", err, tc.wantField)
			}
			if !sameFilter(filter, tc.want) {
				t.Fatalf("filter = %+v, want %+v", filter, tc.want)
			}
		})
	}
}

func sameFilter(got, want kernel.ListFilter) bool {
	return got.Text == want.Text && sameDate(got.From, want.From) && sameDate(got.To, want.To) && got.After == nil
}

func sameDate(got, want *time.Time) bool {
	if got == nil || want == nil {
		return got == want
	}
	return got.Equal(*want)
}

func TestSpec26_10_ListFilterReadsEncodedCursor(t *testing.T) {
	cursor := kernel.Cursor{At: time.Date(2026, 11, 17, 3, 4, 5, 0, time.UTC), ID: uuid.New()}
	filter, err := parseFilter(t, "cursor="+httpx.EncodeCursor(cursor))
	if err != nil || filter.After == nil || *filter.After != cursor {
		t.Fatalf("filter = %+v, err %v", filter, err)
	}
}

func TestSpec26_10_CursorRoundTripsMicroseconds(t *testing.T) {
	cursor := kernel.Cursor{At: time.Date(2026, 11, 17, 3, 4, 5, 123456000, time.UTC), ID: uuid.New()}
	encoded := httpx.EncodeCursor(cursor)
	if strings.ContainsAny(encoded, "=+/") {
		t.Fatalf("cursor %q is not base64url without padding", encoded)
	}
	decoded, err := httpx.DecodeCursor(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !decoded.At.Equal(cursor.At) || decoded.ID != cursor.ID {
		t.Fatalf("decoded = %+v, want %+v", decoded, cursor)
	}
	for _, broken := range []string{"", "xyz", "MTIz", httpx.EncodeCursor(cursor) + "!"} {
		if _, err := httpx.DecodeCursor(broken); fieldOf(err).Code != "CURSOR_INVALID" {
			t.Fatalf("cursor %q gives %v, want CURSOR_INVALID", broken, err)
		}
	}
}

func pageMeta(t *testing.T, next *kernel.Cursor) map[string]any {
	t.Helper()
	responder := httpx.Responder{Clock: fixedClock{at: time.Date(2026, 11, 17, 3, 0, 0, 0, time.UTC)}}
	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error { return responder.Page(c, []string{"a"}, next) })
	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	body, readErr := io.ReadAll(response.Body)
	if err := errors.Join(readErr, response.Body.Close()); err != nil {
		t.Fatal(err)
	}
	var envelope struct {
		Data []string       `json:"data"`
		Meta map[string]any `json:"meta"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || len(envelope.Data) != 1 || envelope.Meta["server_time"] == nil {
		t.Fatalf("status %d body %s", response.StatusCode, body)
	}
	return envelope.Meta
}

func TestSpec26_10_PageMetaCarriesHasMoreAndNextCursor(t *testing.T) {
	last := pageMeta(t, nil)
	if last["has_more"] != false {
		t.Fatalf("meta = %v, want has_more false", last)
	}
	if _, found := last["next_cursor"]; found {
		t.Fatalf("meta = %v, want no next_cursor", last)
	}
	cursor := kernel.Cursor{At: time.Date(2026, 11, 17, 3, 4, 5, 0, time.UTC), ID: uuid.New()}
	more := pageMeta(t, &cursor)
	if more["has_more"] != true || more["next_cursor"] != httpx.EncodeCursor(cursor) {
		t.Fatalf("meta = %v, want has_more and next_cursor", more)
	}
}
