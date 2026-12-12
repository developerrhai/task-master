// Package database is the only place that opens connections and transactions.
package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/principal"
)

type DB struct{ Pool *pgxpool.Pool }

type TxFunc = func(tx pgx.Tx) error

func New(ctx context.Context, url string) (*DB, error) {
	pc, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("database: parse config: %w", err)
	}
	pc.MaxConns = 10
	pc.MaxConnIdleTime = 5 * time.Minute
	pc.ConnConfig.RuntimeParams["application_name"] = "taskmanager"
	pc.ConnConfig.RuntimeParams["timezone"] = "UTC"
	pool, err := pgxpool.NewWithConfig(ctx, pc)
	if err != nil {
		return nil, fmt.Errorf("database: connect: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("database: ping: %w", err)
	}
	return &DB{Pool: pool}, nil
}

func (d *DB) Close()                         { d.Pool.Close() }
func (d *DB) Ping(ctx context.Context) error { return d.Pool.Ping(ctx) }

// NewID returns a time-ordered UUIDv7.
func NewID() uuid.UUID { return uuid.Must(uuid.NewV7()) }

// WithTenantTx runs fn in a transaction where RLS sees the caller's company.
// EVERY company-scoped read or write goes through this.
func (d *DB) WithTenantTx(ctx context.Context, fn TxFunc) error {
	p, ok := principal.From(ctx)
	if !ok || p.CompanyID == uuid.Nil {
		return apperror.Internal("database: tenant transaction without company", nil)
	}
	return d.WithTx(ctx, func(tx pgx.Tx) error {
		if err := SetTenant(ctx, tx, p.CompanyID); err != nil {
			return err
		}
		return fn(tx)
	})
}

// WithTx is for global tables (companies, platform admins) or before the company is known.
func (d *DB) WithTx(ctx context.Context, fn TxFunc) error {
	return MapError(pgx.BeginFunc(ctx, d.Pool, fn))
}

// SetTenant points the current transaction at a company.
func SetTenant(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) error {
	if _, err := tx.Exec(ctx, "SELECT set_config('app.company_id', $1, true)", companyID.String()); err != nil {
		return fmt.Errorf("database: set tenant: %w", err)
	}
	return nil
}

// MapError turns constraint violations into errors the client may see.
func MapError(err error) error {
	var pg *pgconn.PgError
	if err == nil || !errors.As(err, &pg) {
		return err
	}
	switch pg.Code {
	case "23505":
		return apperror.Conflict(apperror.CodeDuplicate, "A record with the same code or name already exists.")
	case "23503":
		return apperror.Business(apperror.CodeInvalidReference, "This record is linked to other records, or the selected record no longer exists.")
	case "23514", "22P02", "22001", "22007", "22008":
		return apperror.Business(apperror.CodeRule, "One of the values is not allowed.")
	}
	return err
}
