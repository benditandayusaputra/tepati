package mail

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/platform/mail/maildb"
)

type Outgoing struct {
	ID       uuid.UUID
	UserID   uuid.UUID
	To       string
	Template string
	Payload  map[string]string
	At       time.Time
}

func Enqueue(ctx context.Context, db maildb.DBTX, email Outgoing) error {
	payload, err := json.Marshal(email.Payload)
	if err != nil {
		return fmt.Errorf("encode email payload: %w", err)
	}
	err = maildb.New(db).EnqueueOutgoingEmail(ctx, maildb.EnqueueOutgoingEmailParams{
		ID: email.ID, UserID: &email.UserID, ToEmail: email.To, Template: email.Template,
		Payload: payload, CreatedAt: email.At,
	})
	if err != nil {
		return fmt.Errorf("enqueue %s email: %w", email.Template, err)
	}
	return nil
}
