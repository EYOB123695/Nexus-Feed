// Package database connects to PostgreSQL and creates its tables.
// Only account data lives there. Market data stays in memory.
package database

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

// DB is a connection pool that may not be ready yet.
type DB struct {
	*pgxpool.Pool // Nil when no address was given.
	ready         atomic.Bool
}

// Open prepares a pool without connecting. Call Run to connect.
func Open(url string) (*DB, error) {
	if url == "" {
		return &DB{}, nil
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		// The original error can contain the address, which includes the password.
		return nil, errors.New("DATABASE_URL is not a valid PostgreSQL address")
	}
	return &DB{Pool: pool}, nil
}

// Ready reports whether the tables exist and queries can be made.
func (db *DB) Ready() bool { return db.ready.Load() }

// Run creates the tables, retrying until it works, then calls onReady and keeps the pool open
// until ctx is canceled. Market data does not depend on it, so an outage never stops the server.
func (db *DB) Run(ctx context.Context, onReady func(context.Context)) {
	if db.Pool == nil {
		log.Println("[Database] DATABASE_URL is not set. Accounts are switched off.")
		return
	}
	defer db.Close()

	for delay := time.Second; ; delay = min(delay*2, time.Minute) {
		err := db.migrate(ctx)
		if err == nil {
			break
		}
		log.Printf("[Database] Not ready: %v. Retrying in %v.", err, delay)
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
	db.ready.Store(true)
	defer db.ready.Store(false)
	log.Println("[Database] Ready. Accounts are switched on.")
	onReady(ctx)
	<-ctx.Done()
}

// migrate applies every migration that has not run yet, in file name order.
// Everything happens in one transaction, and a lock stops two servers migrating at once.
func (db *DB) migrate(ctx context.Context) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, db.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(7203941)`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
			name TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
			return err
		}
		for _, name := range files {
			tag, err := tx.Exec(ctx, `INSERT INTO schema_migrations (name) VALUES ($1) ON CONFLICT DO NOTHING`, name)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				continue
			}
			sql, err := migrations.ReadFile(name)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		return nil
	})
}
