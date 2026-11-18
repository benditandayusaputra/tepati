package database

import (
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

func AfterOf(cursor *kernel.Cursor) (*time.Time, *uuid.UUID) {
	if cursor == nil {
		return nil, nil
	}
	at, id := cursor.At, uuid.UUID(cursor.ID)
	return &at, &id
}
