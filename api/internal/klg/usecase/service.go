package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type Clock interface {
	Now() time.Time
}

type Repository interface {
	KeyVersion(ctx context.Context, userID uuid.UUID) (int, error)
	RotateKey(ctx context.Context, userID uuid.UUID, at time.Time) error
	Members(ctx context.Context, orgID uuid.UUID) ([]Member, error)
}

type Member struct {
	UserID     uuid.UUID
	Name       string
	KeyVersion int
}

type Key struct {
	Bytes   []byte
	Version int
}

type Service struct {
	Repository Repository
	Master     []byte
	Clock      Clock
}

func (s *Service) KeyOf(ctx context.Context, userID uuid.UUID) (Key, error) {
	version, err := s.Repository.KeyVersion(ctx, userID)
	if err != nil {
		return Key{}, err
	}
	return Key{Bytes: kernel.InPersonKey(s.Master, userID.String(), version), Version: version}, nil
}

func (s *Service) Revoke(ctx context.Context, userID uuid.UUID) error {
	return s.Repository.RotateKey(ctx, userID, s.Clock.Now())
}

type Check struct {
	OrgID       uuid.UUID
	PayloadHash []byte
	Code        string
	RecordedAt  time.Time
}

func (s *Service) ApproverOf(ctx context.Context, check Check) (*Member, error) {
	members, err := s.Repository.Members(ctx, check.OrgID)
	if err != nil {
		return nil, err
	}
	for _, member := range members {
		key := kernel.InPersonKey(s.Master, member.UserID.String(), member.KeyVersion)
		if kernel.IsInPersonCodeValid(key, check.PayloadHash, check.Code, check.RecordedAt) {
			return &member, nil
		}
	}
	return nil, nil
}
