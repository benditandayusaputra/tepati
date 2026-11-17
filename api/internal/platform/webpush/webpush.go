package webpush

import (
	"context"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"time"

	library "github.com/SherClockHolmes/webpush-go"
)

const (
	vapidLabel     = "tepati-vapid"
	defaultTTL     = 24 * 60 * 60
	requestTimeout = 10 * time.Second
)

type Keys struct {
	Public  string
	Private string
}

func DeriveKeys(seed []byte) (Keys, error) {
	mac := hmac.New(sha256.New, seed)
	mac.Write([]byte(vapidLabel))
	private, err := ecdh.P256().NewPrivateKey(mac.Sum(nil))
	if err != nil {
		return Keys{}, fmt.Errorf("derive vapid key: %w", err)
	}
	return Keys{
		Public:  base64.RawURLEncoding.EncodeToString(private.PublicKey().Bytes()),
		Private: base64.RawURLEncoding.EncodeToString(private.Bytes()),
	}, nil
}

type Subscription struct {
	Endpoint string
	P256dh   string
	Auth     string
}

type Sender struct {
	keys       Keys
	subscriber string
	client     *http.Client
}

func NewSender(keys Keys, subscriber string) Sender {
	return Sender{keys: keys, subscriber: subscriber, client: &http.Client{Timeout: requestTimeout}}
}

func (s Sender) PublicKey() string {
	return s.keys.Public
}

func (s Sender) Send(ctx context.Context, subscription Subscription, payload []byte) (int, error) {
	response, err := library.SendNotificationWithContext(ctx, payload, &library.Subscription{
		Endpoint: subscription.Endpoint, Keys: library.Keys{P256dh: subscription.P256dh, Auth: subscription.Auth},
	}, &library.Options{
		Subscriber: s.subscriber, VAPIDPublicKey: s.keys.Public, VAPIDPrivateKey: s.keys.Private, TTL: defaultTTL,
		Urgency: library.UrgencyHigh, HTTPClient: s.client,
	})
	if err != nil {
		return 0, fmt.Errorf("send web push: %w", err)
	}
	_, drainErr := io.Copy(io.Discard, response.Body)
	closeErr := response.Body.Close()
	if drainErr != nil || closeErr != nil {
		return response.StatusCode, fmt.Errorf("read web push response: %w", firstOf(drainErr, closeErr))
	}
	return response.StatusCode, nil
}

func firstOf(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
