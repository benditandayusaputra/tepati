package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type txKey struct{}

type Executor interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func InTx(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context, tx pgx.Tx) error) error {
	if tx, found := ctx.Value(txKey{}).(pgx.Tx); found {
		return fn(ctx, tx)
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, txKey{}, tx), tx)
	})
}

func Nested(ctx context.Context, fn func(ctx context.Context) error) error {
	outer, found := ctx.Value(txKey{}).(pgx.Tx)
	if !found {
		return fn(ctx)
	}
	return pgx.BeginFunc(ctx, outer, func(savepoint pgx.Tx) error {
		return fn(context.WithValue(ctx, txKey{}, savepoint))
	})
}

func ExecutorOf(ctx context.Context, pool *pgxpool.Pool) Executor {
	if tx, found := ctx.Value(txKey{}).(pgx.Tx); found {
		return tx
	}
	return pool
}
