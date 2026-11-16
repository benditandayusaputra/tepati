package captcha

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func fakeSiteverify(t *testing.T, status int, body string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil || r.PostForm.Get("secret") != "rahasia" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestBR_AUTH_03_CaptchaVerification(t *testing.T) {
	cases := []struct {
		name       string
		token      string
		status     int
		body       string
		isAccepted bool
	}{
		{"berhasil", "token", http.StatusOK, `{"success":true}`, true},
		{"gagal", "token", http.StatusOK, `{"success":false}`, false},
		{"kosong", "", http.StatusOK, `{"success":true}`, false},
		{"layanan galat", "token", http.StatusInternalServerError, `oops`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			verifier := NewTurnstile("rahasia", fakeSiteverify(t, tc.status, tc.body))
			err := verifier.Verify(context.Background(), tc.token, "203.0.113.7")
			if isAccepted := err == nil; isAccepted != tc.isAccepted {
				t.Fatalf("want accepted=%v, got %v", tc.isAccepted, err)
			}
		})
	}
}

func TestBR_AUTH_03_UnreachableServiceIsRejected(t *testing.T) {
	err := NewTurnstile("rahasia", "http://127.0.0.1:1").Verify(context.Background(), "token", "")
	if !errors.Is(err, ErrRejected) {
		t.Fatalf("want ErrRejected, got %v", err)
	}
}
