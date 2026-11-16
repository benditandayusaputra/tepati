package captcha

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	SiteverifyURL  = "https://challenges.cloudflare.com/turnstile/v0/siteverify"
	requestTimeout = 5 * time.Second
)

var ErrRejected = errors.New("captcha rejected")

type Turnstile struct {
	secret   string
	endpoint string
	client   *http.Client
}

func NewTurnstile(secret, endpoint string) Turnstile {
	return Turnstile{secret: secret, endpoint: endpoint, client: &http.Client{Timeout: requestTimeout}}
}

type siteverifyResponse struct {
	Success bool `json:"success"`
}

func (t Turnstile) Verify(ctx context.Context, token, remoteIP string) error {
	if strings.TrimSpace(token) == "" {
		return ErrRejected
	}
	form := url.Values{"secret": {t.secret}, "response": {token}, "remoteip": {remoteIP}}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, t.endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("build siteverify request: %w", err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := t.client.Do(request)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRejected, err)
	}
	var result siteverifyResponse
	decodeErr := json.NewDecoder(response.Body).Decode(&result)
	if err := errors.Join(decodeErr, response.Body.Close()); err != nil || !result.Success {
		return ErrRejected
	}
	return nil
}
