package audit

import (
	"context"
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
	IP         string
	At         time.Time
}

func Record(ctx context.Context, db auditdb.DBTX, entry Entry) error {
	err := auditdb.New(db).RecordAudit(ctx, auditdb.RecordAuditParams{
		ID: entry.ID, ActorID: &entry.ActorID, OrgID: entry.OrgID, Action: entry.Action,
		EntityType: entry.EntityType, EntityID: &entry.EntityID, Ip: entry.IP, CreatedAt: entry.At,
	})
	if err != nil {
		return fmt.Errorf("record audit %s: %w", entry.Action, err)
	}
	return nil
}
