package main

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/proxysign"
)

var (
	proxySecret = []byte("rahasia-proxy-uji-paling-sedikit-32-karakter")
	testClock   = fixedClock{at: time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)}
)

type fixedClock struct{ at time.Time }

func (c fixedClock) Now() time.Time { return c.at }

func signedApp() *fiber.App {
	responder := httpx.Responder{Clock: testClock}
	app := newApp(responder, slog.New(slog.NewTextHandler(io.Discard, nil)))
	app.Use(proxysign.Middleware(proxysign.NewVerifier(proxySecret, testClock), responder))
	return app
}

func signRequest(request *http.Request, nonce, clientIP string, body []byte) {
	timestamp := strconv.FormatInt(testClock.at.Unix(), 10)
	request.Header.Set(proxysign.HeaderTimestamp, timestamp)
	request.Header.Set(proxysign.HeaderNonce, nonce)
	request.Header.Set(proxysign.HeaderClientIP, clientIP)
	request.Header.Set(proxysign.HeaderSignature, proxysign.Sign(proxySecret, proxysign.Request{
		Method: request.Method, PathWithQuery: request.URL.RequestURI(), Timestamp: timestamp, Nonce: nonce, ClientIP: clientIP, Body: body,
	}))
}

func serve(t *testing.T, app *fiber.App) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	stopped := make(chan error, 1)
	go func() { stopped <- app.Listener(listener, fiber.ListenConfig{DisableStartupMessage: true}) }()
	t.Cleanup(func() {
		if err := errors.Join(app.Shutdown(), <-stopped); err != nil {
			t.Error(err)
		}
	})
	return "http://" + listener.Addr().String()
}

func getSigned(t *testing.T, url, nonce, clientIP string) int {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	signRequest(request, nonce, clientIP, nil)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_, readErr := io.Copy(io.Discard, response.Body)
	if err := errors.Join(readErr, response.Body.Close()); err != nil {
		t.Fatal(err)
	}
	return response.StatusCode
}

func TestSignedMultipartUploadKeepsBodyBytes(t *testing.T) {
	app := signedApp()
	app.Post("/files", func(c fiber.Ctx) error { return c.SendString(c.FormValue("purpose")) })

	boundary := "----batasuji"
	body := []byte("--" + boundary + "\r\ncontent-disposition: form-data; name=\"purpose\"\r\n\r\nEVIDENCE\r\n--" + boundary + "--\r\n")
	request := httptest.NewRequest(http.MethodPost, "/files", bytes.NewReader(body))
	request.Header.Set("Content-Type", "multipart/form-data; boundary="+boundary)
	signRequest(request, "nonce-uji-1", "127.0.0.1", body)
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

func TestNFR_07_NonceAndClientIPSurviveTheNextRequest(t *testing.T) {
	app := signedApp()
	kept := []string{}
	app.Get("/", func(c fiber.Ctx) error {
		kept = append(kept, c.Get(proxysign.HeaderNonce), proxysign.ClientIP(c))
		return c.SendStatus(http.StatusNoContent)
	})
	url := serve(t, app) + "/"
	want := []string{"nonce-uji-1", "203.0.113.1", "nonce-uji-2", "203.0.113.2"}
	for visitor := range slices.Chunk(want, 2) {
		if status := getSigned(t, url, visitor[0], visitor[1]); status != http.StatusNoContent {
			t.Fatalf("status %d for %v", status, visitor)
		}
	}
	if !slices.Equal(kept, want) {
		t.Fatalf("values kept from earlier requests changed: got %v, want %v", kept, want)
	}
}
