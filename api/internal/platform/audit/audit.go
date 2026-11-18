package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/platform/audit/auditdb"
)

type Entry struct {
	ID         uuid.UUID
	ActorID    uuid.UUID
	OrgID      *uuid.UUID
	Action     string
	EntityType string
	EntityID   uuid.UUID
	Metadata   map[string]string
	IP         string
	At         time.Time
}

func Record(ctx context.Context, db auditdb.DBTX, entry Entry) error {
	metadata, err := metadataOf(entry.Metadata)
	if err != nil {
		return err
	}
	err = auditdb.New(db).RecordAudit(ctx, auditdb.RecordAuditParams{
		ID: entry.ID, ActorID: &entry.ActorID, OrgID: entry.OrgID, Action: entry.Action,
		EntityType: entry.EntityType, EntityID: &entry.EntityID, Metadata: metadata, Ip: entry.IP, CreatedAt: entry.At,
	})
	if err != nil {
		return fmt.Errorf("record audit %s: %w", entry.Action, err)
	}
	return nil
}

func metadataOf(values map[string]string) (json.RawMessage, error) {
	if values == nil {
		values = map[string]string{}
	}
	encoded, err := json.Marshal(values)
	if err != nil {
		return nil, fmt.Errorf("encode audit metadata: %w", err)
	}
	return encoded, nil
}
