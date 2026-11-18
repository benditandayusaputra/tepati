package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type Filter struct {
	Status string
	List   kernel.ListFilter
}

type DocumentQuery struct {
	UserID uuid.UUID
	Status string
	Text   string
	After  *kernel.Cursor
}

func (s *Service) List(ctx context.Context, actor Actor, filter Filter) (kernel.Page[DocumentRecord], error) {
	documents, err := s.Store.Reader().DocumentsOfUser(ctx, DocumentQuery{
		UserID: actor.UserID, Status: filter.Status, Text: filter.List.Text, After: filter.List.After,
	})
	if err != nil {
		return kernel.Page[DocumentRecord]{}, err
	}
	return kernel.PageOf(documents, cursorOf), nil
}

func cursorOf(document DocumentRecord) kernel.Cursor {
	return kernel.Cursor{At: document.CreatedAt, ID: document.ID}
}
