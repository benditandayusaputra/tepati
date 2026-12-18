//go:build integration

package mail_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/mail"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

const deliveryTimeout = 10 * time.Second

type recordingSender chan string

func (s recordingSender) Send(_ context.Context, message mail.Message) error {
	s <- message.To
	return nil
}

func TestDemoAccountsNeverReceiveEmail(t *testing.T) {
	pool := dbtest.NewSchema(t)
	start := time.Date(2026, 12, 18, 2, 0, 0, 0, time.UTC)
	seeder := testkit.Seeder{T: t, Pool: pool, At: start}
	demoID, realID := seeder.User("Akun Contoh"), seeder.User("Anton Wijaya")
	if _, err := pool.Exec(t.Context(), "UPDATE users SET is_demo = true WHERE id = $1", demoID); err != nil {
		t.Fatal(err)
	}
	renderer, err := mail.NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	for index, email := range []mail.Outgoing{{UserID: demoID, To: "contoh@contoh.id"}, {UserID: realID, To: "anton@contoh.id"}} {
		email.ID, email.Template = uuid.New(), "new_device"
		email.At = start.Add(time.Duration(index) * time.Minute)
		email.Payload = map[string]string{"full_name": "Uji", "security_url": "https://contoh.id/app/pengaturan"}
		if err := mail.Enqueue(t.Context(), pool, email); err != nil {
			t.Fatal(err)
		}
	}

	sent := make(recordingSender, 2)
	worker := mail.NewWorker(pool, sent, renderer, testkit.NewClock(start), slog.New(slog.NewTextHandler(io.Discard, nil)))
	go worker.Run(t.Context())
	select {
	case to := <-sent:
		if to != "anton@contoh.id" {
			t.Fatalf("first email went to %s, want only the real account", to)
		}
	case <-time.After(deliveryTimeout):
		t.Fatal("the real account never received its email")
	}
}
