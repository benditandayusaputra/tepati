package usecase

import (
	"context"
	"sort"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/task/domain"
)

const transitTaskAfter = 24 * time.Hour

type Clock interface {
	Now() time.Time
}

type Repository interface {
	OwnedOrganization(ctx context.Context, userID uuid.UUID) (uuid.UUID, error)
	Rows(ctx context.Context, orgID uuid.UUID, transitTaskBefore time.Time) ([]Row, error)
	JastipRows(ctx context.Context, orgID, userID uuid.UUID) ([]Row, error)
}

type Row struct {
	Kind        string
	SubjectID   uuid.UUID
	Number      string
	PartnerName string
	Amount      int64
	DueAt       time.Time
}

type Task struct {
	Kind        string
	Group       string
	Title       string
	PartnerName string
	Amount      int64
	DueAt       time.Time
	Consequence string
	Link        string
	IsWaiting   bool
}

type Inbox struct {
	Tasks      []Task
	OpenCount  int
	ServerTime time.Time
}

type Service struct {
	Repository Repository
	Clock      Clock
}

func (s *Service) Inbox(ctx context.Context, userID uuid.UUID) (Inbox, error) {
	now := s.Clock.Now()
	inbox := Inbox{Tasks: []Task{}, ServerTime: now}
	rows, err := s.rows(ctx, userID, now)
	if err != nil {
		return Inbox{}, err
	}
	for _, row := range rows {
		kind, found := domain.KindOf(row.Kind)
		if !found {
			continue
		}
		inbox.Tasks = append(inbox.Tasks, Task{
			Kind: row.Kind, Group: kind.Group, Title: kind.TitleFor(row.Number), PartnerName: row.PartnerName, Amount: row.Amount,
			DueAt: row.DueAt, Consequence: kind.Consequence, Link: kind.LinkFor(row.SubjectID.String()), IsWaiting: kind.IsWaiting,
		})
		if !kind.IsWaiting {
			inbox.OpenCount++
		}
	}
	return inbox, nil
}

func (s *Service) rows(ctx context.Context, userID uuid.UUID, now time.Time) ([]Row, error) {
	rows := []Row{}
	orgID, err := s.Repository.OwnedOrganization(ctx, userID)
	if err == nil {
		if rows, err = s.Repository.Rows(ctx, orgID, now.Add(-transitTaskAfter)); err != nil {
			return nil, err
		}
	}
	jastip, err := s.Repository.JastipRows(ctx, orgID, userID)
	if err != nil {
		return nil, err
	}
	rows = append(rows, jastip...)
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].DueAt.Before(rows[j].DueAt) })
	return rows, nil
}
