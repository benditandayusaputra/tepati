package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/task/adapter/store/taskdb"
	"github.com/benditandayusaputra/tepati/api/internal/task/usecase"
)

type Repository struct {
	queries *taskdb.Queries
}

func New(pool *pgxpool.Pool) Repository {
	return Repository{queries: taskdb.New(pool)}
}

func (r Repository) OwnedOrganization(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	row, err := r.queries.GetOwnedOrganization(ctx, userID)
	if database.IsNoRows(err) {
		return uuid.Nil, kernel.ErrNotFound
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("get owned organization: %w", err)
	}
	return row.ID, nil
}

func (r Repository) Rows(ctx context.Context, orgID uuid.UUID, transitTaskBefore time.Time) ([]usecase.Row, error) {
	rows, err := r.queries.ListTasks(ctx, taskdb.ListTasksParams{OrgID: orgID, TransitTaskBefore: transitTaskBefore})
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	tasks := make([]usecase.Row, 0, len(rows))
	for _, row := range rows {
		tasks = append(tasks, usecase.Row(row))
	}
	return tasks, nil
}

func (r Repository) JastipRows(ctx context.Context, orgID, userID uuid.UUID) ([]usecase.Row, error) {
	rows, err := r.queries.ListJastipTasks(ctx, taskdb.ListJastipTasksParams{OrgID: orgID, UserID: userID})
	if err != nil {
		return nil, fmt.Errorf("list jastip tasks: %w", err)
	}
	tasks := make([]usecase.Row, 0, len(rows))
	for _, row := range rows {
		tasks = append(tasks, usecase.Row(row))
	}
	return tasks, nil
}
