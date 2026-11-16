package store

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/files/adapter/store/filesdb"
	"github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/files/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/files"
)

type Repository struct {
	db filesdb.DBTX
}

func New(db filesdb.DBTX) Repository {
	return Repository{db: db}
}

func (r Repository) Insert(ctx context.Context, record usecase.Record) error {
	return Insert(ctx, r.db, record)
}

func Insert(ctx context.Context, db filesdb.DBTX, record usecase.Record) error {
	size, width, height := record.Size, record.Width, record.Height
	if size < 0 || size > math.MaxInt32 || width < 0 || width > math.MaxInt32 || height < 0 || height > math.MaxInt32 {
		return domain.ErrTooLarge
	}
	dhash := binary.BigEndian.AppendUint64(nil, record.DHash)
	return filesdb.New(db).InsertFile(ctx, filesdb.InsertFileParams{
		ID: record.ID, OwnerUserID: record.OwnerUserID, Purpose: string(record.Purpose),
		Visibility: string(record.Visibility), ContentType: record.ContentType, SizeBytes: int32(size),
		StorageKey: record.StorageKey, Sha256: record.SHA256, Dhash: dhash, Source: string(record.Source),
		Width: int32(width), Height: int32(height), CreatedAt: record.CreatedAt,
	})
}

func (r Repository) Find(ctx context.Context, id uuid.UUID) (usecase.Record, error) {
	row, err := filesdb.New(r.db).GetFile(ctx, id)
	if database.IsNoRows(err) {
		return usecase.Record{}, domain.ErrNotFound
	}
	if err != nil {
		return usecase.Record{}, fmt.Errorf("get file: %w", err)
	}
	return usecase.Record{
		ID: row.ID, OwnerUserID: row.OwnerUserID, Purpose: domain.Purpose(row.Purpose),
		Visibility: domain.Visibility(row.Visibility), ContentType: row.ContentType, StorageKey: row.StorageKey,
		SHA256: row.Sha256, DHash: dhashOf(row.Dhash), Source: domain.Source(row.Source), Size: int(row.SizeBytes),
		Width: int(row.Width), Height: int(row.Height), CreatedAt: row.CreatedAt,
	}, nil
}

func (r Repository) IsSharedWith(ctx context.Context, fileID, userID uuid.UUID) (bool, error) {
	isShared, err := filesdb.New(r.db).IsFileSharedWithUser(ctx, filesdb.IsFileSharedWithUserParams{FileID: fileID, UserID: userID})
	if err != nil {
		return false, fmt.Errorf("check shared file: %w", err)
	}
	return isShared, nil
}

func dhashOf(stored []byte) uint64 {
	if len(stored) != 8 {
		return 0
	}
	return binary.BigEndian.Uint64(stored)
}

type Processor struct{}

func (Processor) Process(data []byte) (usecase.ProcessedImage, error) {
	processed, err := files.ProcessImage(data)
	switch {
	case errors.Is(err, files.ErrTooLarge):
		return usecase.ProcessedImage{}, domain.ErrTooLarge
	case errors.Is(err, files.ErrUnsupportedType):
		return usecase.ProcessedImage{}, domain.ErrUnsupportedType
	case err != nil:
		return usecase.ProcessedImage{}, err
	}
	return usecase.ProcessedImage(processed), nil
}
