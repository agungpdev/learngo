// Package database
package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PgAdapter struct {
	pool *pgxpool.Pool
}

func NewPgx(pool *pgxpool.Pool) *PgAdapter {
	return &PgAdapter{pool: pool}
}

func (p *PgAdapter) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return p.pool.Query(ctx, sql, args...)
}

func (p *PgAdapter) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return p.pool.QueryRow(ctx, sql, args...)
}

func (p *PgAdapter) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return p.pool.Exec(ctx, sql, args...)
}
func (p *PgAdapter) Begin(ctx context.Context) (Tx, error) {
	return p.pool.Begin(ctx)
}

func (p *PgAdapter) Close() {
	p.pool.Close()
}
