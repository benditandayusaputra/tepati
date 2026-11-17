package webpush_test

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/benditandayusaputra/tepati/api/internal/platform/webpush"
)

func TestDeriveKeysIsStableAndUsable(t *testing.T) {
	first, err := webpush.DeriveKeys([]byte("pepper-uji-tepati-paling-sedikit-32"))
	if err != nil {
		t.Fatal(err)
	}
	second, _ := webpush.DeriveKeys([]byte("pepper-uji-tepati-paling-sedikit-32"))
	if first != second {
		t.Fatal("keys must be deterministic for the same seed")
	}
	public, err := base64.RawURLEncoding.DecodeString(first.Public)
	if err != nil || len(public) != 65 {
		t.Fatalf("public key length = %d, %v", len(public), err)
	}
}

func TestSendEncryptsPayloadWithVapidHeaders(t *testing.T) {
	var gotEncoding, gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotEncoding, gotAuth = r.Header.Get("Content-Encoding"), r.Header.Get("Authorization")
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()
	keys, err := webpush.DeriveKeys([]byte("pepper-uji-tepati-paling-sedikit-32"))
	if err != nil {
		t.Fatal(err)
	}
	client, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	authSecret := make([]byte, 16)
	if _, err := rand.Read(authSecret); err != nil {
		t.Fatal(err)
	}
	sender := webpush.NewSender(keys, "mailto:tim@tepati.id")
	status, err := sender.Send(context.Background(), webpush.Subscription{
		Endpoint: server.URL, P256dh: base64.RawURLEncoding.EncodeToString(client.PublicKey().Bytes()),
		Auth: base64.RawURLEncoding.EncodeToString(authSecret),
	}, []byte(`{"title":"Uji"}`))
	if err != nil || status != http.StatusCreated {
		t.Fatalf("status = %d, %v", status, err)
	}
	if gotEncoding != "aes128gcm" || !strings.HasPrefix(gotAuth, "vapid ") {
		t.Fatalf("headers = %q %q", gotEncoding, gotAuth)
	}
}
