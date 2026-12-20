// Package postgres is the pgx-backed Photo repository of the Culling tool.
package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ReidMason/toolshed/internal/tools/culling"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

const migrationLockID = 7_402_004

// Repository stores Photos in Postgres.
type Repository struct {
	pool *pgxpool.Pool
}

var _ culling.Repository = (*Repository)(nil)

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

	if _, err := conn.Exec(ctx, "CREATE TABLE IF NOT EXISTS culling_schema_migrations (name TEXT PRIMARY KEY)"); err != nil {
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
		if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM culling_schema_migrations WHERE name = $1)", name).Scan(&applied); err != nil {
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
		if _, err := tx.Exec(ctx, "INSERT INTO culling_schema_migrations (name) VALUES ($1)", name); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

const columns = "path, companion, size, mod_time, companion_mod_time, companion_size, captured_at, picks, picked, reviewed"

// List returns every stored Photo ordered by path.
func (r *Repository) List(ctx context.Context) ([]culling.Photo, error) {
	rows, err := r.pool.Query(ctx, "SELECT "+columns+" FROM culling_photos ORDER BY path")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []culling.Photo{}
	for rows.Next() {
		p, err := scanPhoto(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Get returns the Photo at path, and false when there is none.
func (r *Repository) Get(ctx context.Context, path string) (culling.Photo, bool, error) {
	p, err := scanPhoto(r.pool.QueryRow(ctx, "SELECT "+columns+" FROM culling_photos WHERE path = $1", path))
	if errors.Is(err, pgx.ErrNoRows) {
		return culling.Photo{}, false, nil
	}
	return p, err == nil, err
}

func scanPhoto(row pgx.Row) (culling.Photo, error) {
	var p culling.Photo
	var companionModTime, capturedAt *time.Time
	if err := row.Scan(&p.Path, &p.Companion, &p.Size, &p.ModTime, &companionModTime, &p.CompanionSize, &capturedAt, &p.Picks, &p.Picked, &p.Reviewed); err != nil {
		return culling.Photo{}, err
	}
	p.CompanionModTime = fromNullable(companionModTime)
	p.CapturedAt = fromNullable(capturedAt)
	return p, nil
}

// Save inserts the Photo or replaces the one at its path.
func (r *Repository) Save(ctx context.Context, p culling.Photo) error {
	picks := p.Picks
	if picks == nil {
		picks = []string{}
	}
	_, err := r.pool.Exec(ctx, `INSERT INTO culling_photos (`+columns+`)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (path) DO UPDATE SET
companion = EXCLUDED.companion, size = EXCLUDED.size, mod_time = EXCLUDED.mod_time,
companion_mod_time = EXCLUDED.companion_mod_time, companion_size = EXCLUDED.companion_size, captured_at = EXCLUDED.captured_at,
picks = EXCLUDED.picks, picked = EXCLUDED.picked, reviewed = EXCLUDED.reviewed`,
		p.Path, p.Companion, p.Size, p.ModTime, nullable(p.CompanionModTime), p.CompanionSize, nullable(p.CapturedAt), picks, p.Picked, p.Reviewed)
	return err
}

// Delete removes the Photos at paths; unknown paths are ignored.
func (r *Repository) Delete(ctx context.Context, paths []string) error {
	_, err := r.pool.Exec(ctx, "DELETE FROM culling_photos WHERE path = ANY($1)", paths)
	return err
}

// nullable stores the zero time as NULL, which Postgres cannot round-trip faithfully.
func nullable(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func fromNullable(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}
