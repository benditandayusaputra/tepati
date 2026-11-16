package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/files/domain"
)

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	NewID() uuid.UUID
}

type ProcessedImage struct {
	Bytes       []byte
	ContentType string
	Width       int
	Height      int
	SHA256      []byte
	DHash       uint64
}

type ImageProcessor interface {
	Process(data []byte) (ProcessedImage, error)
}

type Storage interface {
	Put(key string, data []byte) error
	Get(key string) ([]byte, error)
}

type Record struct {
	ID          uuid.UUID
	OwnerUserID uuid.UUID
	Purpose     domain.Purpose
	Visibility  domain.Visibility
	ContentType string
	StorageKey  string
	SHA256      []byte
	DHash       uint64
	Source      domain.Source
	Size        int
	Width       int
	Height      int
	CreatedAt   time.Time
}

type Repository interface {
	Insert(ctx context.Context, record Record) error
	Find(ctx context.Context, id uuid.UUID) (Record, error)
	IsSharedWith(ctx context.Context, fileID, userID uuid.UUID) (bool, error)
}

type Service struct {
	Repository Repository
	Storage    Storage
	Processor  ImageProcessor
	Clock      Clock
	IDs        IDGenerator
}

type UploadInput struct {
	OwnerUserID uuid.UUID
	Purpose     domain.Purpose
	Source      domain.Source
	Data        []byte
}

func (s Service) Upload(ctx context.Context, input UploadInput) (Record, error) {
	visibility, err := domain.UploadVisibility(input.Purpose)
	if err != nil {
		return Record{}, err
	}
	if err := domain.ValidateUploadSource(input.Source); err != nil {
		return Record{}, err
	}
	processed, err := s.Processor.Process(input.Data)
	if err != nil {
		return Record{}, err
	}
	record := s.newRecord(input, visibility, processed)
	if err := s.Storage.Put(record.StorageKey, processed.Bytes); err != nil {
		return Record{}, fmt.Errorf("store upload: %w", err)
	}
	if err := s.Repository.Insert(ctx, record); err != nil {
		return Record{}, fmt.Errorf("insert file: %w", err)
	}
	return record, nil
}

func (s Service) newRecord(input UploadInput, visibility domain.Visibility, processed ProcessedImage) Record {
	id := s.IDs.NewID()
	now := s.Clock.Now()
	return Record{
		ID: id, OwnerUserID: input.OwnerUserID, Purpose: input.Purpose, Visibility: visibility,
		ContentType: processed.ContentType, SHA256: processed.SHA256, DHash: processed.DHash,
		StorageKey: StorageKey(now, id, processed.ContentType), Source: input.Source,
		Size: len(processed.Bytes), Width: processed.Width, Height: processed.Height, CreatedAt: now,
	}
}

func StorageKey(at time.Time, id uuid.UUID, contentType string) string {
	return fmt.Sprintf("%s/%s.%s", at.UTC().Format("2006/01"), id, domain.Extension(contentType))
}

type Content struct {
	Bytes       []byte
	ContentType string
	IsPublic    bool
}

func (s Service) Open(ctx context.Context, viewer *uuid.UUID, id uuid.UUID) (Content, error) {
	record, err := s.Repository.Find(ctx, id)
	if err != nil {
		return Content{}, err
	}
	canView, err := s.canView(ctx, viewer, record)
	if err != nil {
		return Content{}, err
	}
	if !canView {
		return Content{}, domain.ErrNotFound
	}
	data, err := s.Storage.Get(record.StorageKey)
	if err != nil {
		return Content{}, fmt.Errorf("read stored file: %w", err)
	}
	return Content{Bytes: data, ContentType: record.ContentType, IsPublic: record.Visibility == domain.VisibilityPublic}, nil
}

func (s Service) canView(ctx context.Context, viewer *uuid.UUID, record Record) (bool, error) {
	isOwner := viewer != nil && *viewer == record.OwnerUserID
	if domain.CanView(record.Visibility, isOwner) {
		return true, nil
	}
	if viewer == nil {
		return false, nil
	}
	return s.Repository.IsSharedWith(ctx, record.ID, *viewer)
}
