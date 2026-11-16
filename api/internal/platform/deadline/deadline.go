package deadline

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/platform/deadline/deadlinedb"
)

type Deadline struct {
	ID          uuid.UUID
	SubjectType string
	SubjectID   uuid.UUID
	Kind        string
	DueAt       time.Time
	CreatedAt   time.Time
}

type Due struct {
	SubjectType string
	SubjectID   uuid.UUID
	Kind        string
	DueAt       time.Time
	Attempts    int
}

func Schedule(ctx context.Context, db deadlinedb.DBTX, deadline Deadline) error {
	queries := deadlinedb.New(db)
	err := queries.ScheduleDeadline(ctx, deadlinedb.ScheduleDeadlineParams{
		ID: deadline.ID, SubjectType: deadline.SubjectType, SubjectID: deadline.SubjectID, Kind: deadline.Kind,
		DueAt: deadline.DueAt, CreatedAt: deadline.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("schedule deadline %s: %w", deadline.Kind, err)
	}
	if err := queries.SignalDeadlines(ctx); err != nil {
		return fmt.Errorf("signal deadlines: %w", err)
	}
	return nil
}

type Subject struct {
	Type string
	ID   uuid.UUID
}

func CancelAll(ctx context.Context, db deadlinedb.DBTX, subject Subject, at time.Time) error {
	err := deadlinedb.New(db).CancelDeadlines(ctx, deadlinedb.CancelDeadlinesParams{At: &at, SubjectType: subject.Type, SubjectID: subject.ID})
	if err != nil {
		return fmt.Errorf("cancel deadlines of %s: %w", subject.Type, err)
	}
	return nil
}

func Cancel(ctx context.Context, db deadlinedb.DBTX, subject Subject, kind string, at time.Time) error {
	err := deadlinedb.New(db).CancelDeadline(ctx, deadlinedb.CancelDeadlineParams{
		At: &at, SubjectType: subject.Type, SubjectID: subject.ID, Kind: kind,
	})
	if err != nil {
		return fmt.Errorf("cancel deadline %s: %w", kind, err)
	}
	return nil
}
