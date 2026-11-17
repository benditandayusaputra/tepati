package database

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxIdleConnectionTime = 5 * time.Minute
	uniqueViolation       = "23505"
	checkViolation        = "23514"
	exclusionViolation    = "23P01"
)

func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	cfg.MaxConnIdleTime = maxIdleConnectionTime
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open database pool: %w", err)
	}
	return pool, nil
}

func IsNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func IsUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == constraint
}

func IsExclusionViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == exclusionViolation && pgErr.ConstraintName == constraint
}

func IsCheckViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == checkViolation
}

var ErrOutOfRange = errors.New("value out of int32 range")

func Int32(value int) (int32, error) {
	if value < math.MinInt32 || value > math.MaxInt32 {
		return 0, fmt.Errorf("%w: %d", ErrOutOfRange, value)
	}
	return int32(value), nil
}

func Int32s(values []int) ([]int32, error) {
	converted := make([]int32, 0, len(values))
	for _, value := range values {
		number, err := Int32(value)
		if err != nil {
			return nil, err
		}
		converted = append(converted, number)
	}
	return converted, nil
}

func OptionalInt32(value *int) (*int32, error) {
	if value == nil {
		return nil, nil
	}
	number, err := Int32(*value)
	return &number, err
}

func OptionalInt(value *int32) *int {
	if value == nil {
		return nil
	}
	number := int(*value)
	return &number
}

func Ints(values []int32) []int {
	converted := make([]int, 0, len(values))
	for _, value := range values {
		converted = append(converted, int(value))
	}
	return converted
}
