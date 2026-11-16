package main

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/proxysign"
)

type fixedClock struct{ at time.Time }

func (c fixedClock) Now() time.Time { return c.at }

func TestSignedMultipartUploadKeepsBodyBytes(t *testing.T) {
	secret := []byte("rahasia-proxy-uji-paling-sedikit-32-karakter")
	clock := fixedClock{at: time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)}
	responder := httpx.Responder{Clock: clock}
	app := newApp(responder, slog.New(slog.NewTextHandler(io.Discard, nil)))
	app.Use(proxysign.Middleware(proxysign.NewVerifier(secret, clock), responder))
	app.Post("/files", func(c fiber.Ctx) error { return c.SendString(c.FormValue("purpose")) })

	boundary := "----batasuji"
	body := []byte("--" + boundary + "\r\ncontent-disposition: form-data; name=\"purpose\"\r\n\r\nEVIDENCE\r\n--" + boundary + "--\r\n")
	timestamp := strconv.FormatInt(clock.at.Unix(), 10)
	request := httptest.NewRequest(http.MethodPost, "/files", bytes.NewReader(body))
	request.Header.Set("Content-Type", "multipart/form-data; boundary="+boundary)
	request.Header.Set(proxysign.HeaderTimestamp, timestamp)
	request.Header.Set(proxysign.HeaderNonce, "nonce-uji-1")
	request.Header.Set(proxysign.HeaderClientIP, "127.0.0.1")
	request.Header.Set(proxysign.HeaderSignature, proxysign.Sign(secret, proxysign.Request{
		Method: http.MethodPost, PathWithQuery: "/files", Timestamp: timestamp, Nonce: "nonce-uji-1", ClientIP: "127.0.0.1", Body: body,
	}))
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	answer, readErr := io.ReadAll(response.Body)
	if err := errors.Join(readErr, response.Body.Close()); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || string(answer) != "EVIDENCE" {
		t.Fatalf("status %d body %q, want signed multipart accepted", response.StatusCode, answer)
	}
}
