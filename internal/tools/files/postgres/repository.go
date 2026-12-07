// Package postgres is the pgx-backed Bundle repository of the Files tool.
package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ReidMason/toolshed/internal/tools/files"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

const migrationLockID = 7_402_001

// Repository stores Bundle metadata in Postgres.
type Repository struct {
	pool *pgxpool.Pool
}

var _ files.Repository = (*Repository)(nil)

// Open connects to url and applies any pending migrations.
func Open(ctx context.Context, url string) (*Repository, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}
	if err := migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	return &Repository{pool: pool}, nil
}

// Close releases the connection pool.
func (r *Repository) Close() { r.pool.Close() }

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", migrationLockID); err != nil {
		return err
	}
	defer func() { _, _ = conn.Exec(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock($1)", migrationLockID) }()

	if _, err := conn.Exec(ctx, "CREATE TABLE IF NOT EXISTS files_schema_migrations (name TEXT PRIMARY KEY)"); err != nil {
		return err
	}
	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)

	for _, name := range names {
		var applied bool
		if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM files_schema_migrations WHERE name = $1)", name).Scan(&applied); err != nil {
			return err
		}
		if applied {
			continue
		}
		sql, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		tx, err := conn.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("migration %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, "INSERT INTO files_schema_migrations (name) VALUES ($1)", name); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Create stores the Bundle and its Files atomically.
func (r *Repository) Create(ctx context.Context, b files.Bundle) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			"INSERT INTO files_bundles (id, name, created_at) VALUES ($1, $2, $3)",
			b.ID, b.Name, b.CreatedAt); err != nil {
			return err
		}
		batch := &pgx.Batch{}
		for i, f := range b.Files {
			batch.Queue("INSERT INTO files_bundle_files (bundle_id, position, path, size, key) VALUES ($1, $2, $3, $4, $5)",
				b.ID, i, f.Path, f.Size, f.Key)
		}
		return tx.SendBatch(ctx, batch).Close()
	})
}

// List returns Bundles newest first, each with its Files in saved order.
func (r *Repository) List(ctx context.Context) ([]files.Bundle, error) {
	rows, err := r.pool.Query(ctx, "SELECT id, name, created_at FROM files_bundles ORDER BY created_at DESC, seq DESC")
	if err != nil {
		return nil, err
	}
	bundles, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (files.Bundle, error) {
		var b files.Bundle
		err := row.Scan(&b.ID, &b.Name, &b.CreatedAt)
		return b, err
	})
	if err != nil {
		return nil, err
	}

	byID := make(map[string]int, len(bundles))
	for i, b := range bundles {
		byID[b.ID] = i
	}
	frows, err := r.pool.Query(ctx, "SELECT bundle_id, path, size, key FROM files_bundle_files ORDER BY bundle_id, position")
	if err != nil {
		return nil, err
	}
	defer frows.Close()
	for frows.Next() {
		var id string
		var f files.File
		if err := frows.Scan(&id, &f.Path, &f.Size, &f.Key); err != nil {
			return nil, err
		}
		if i, ok := byID[id]; ok {
			bundles[i].Files = append(bundles[i].Files, f)
		}
	}
	return bundles, frows.Err()
}

// Get returns the Bundle with its Files in saved order, or files.ErrBundleNotFound.
func (r *Repository) Get(ctx context.Context, id string) (files.Bundle, error) {
	var b files.Bundle
	err := r.pool.QueryRow(ctx, "SELECT id, name, created_at FROM files_bundles WHERE id = $1", id).
		Scan(&b.ID, &b.Name, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return files.Bundle{}, files.ErrBundleNotFound
	}
	if err != nil {
		return files.Bundle{}, err
	}
	rows, err := r.pool.Query(ctx, "SELECT path, size, key FROM files_bundle_files WHERE bundle_id = $1 ORDER BY position", id)
	if err != nil {
		return files.Bundle{}, err
	}
	b.Files, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (files.File, error) {
		var f files.File
		err := row.Scan(&f.Path, &f.Size, &f.Key)
		return f, err
	})
	return b, err
}

// Rename changes the Bundle's name, or returns files.ErrBundleNotFound.
func (r *Repository) Rename(ctx context.Context, id, name string) error {
	tag, err := r.pool.Exec(ctx, "UPDATE files_bundles SET name = $2 WHERE id = $1", id, name)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return files.ErrBundleNotFound
	}
	return nil
}

// Delete removes the Bundle and its Files, or returns files.ErrBundleNotFound.
func (r *Repository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM files_bundles WHERE id = $1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return files.ErrBundleNotFound
	}
	return nil
}
