package idgen

import "github.com/google/uuid"

type UUIDv7 struct{}

func (UUIDv7) NewID() uuid.UUID {
	return uuid.Must(uuid.NewV7())
}
