// Package postgres is the pgx-backed Snippet repository of the Snippets tool.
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

	"github.com/ReidMason/toolshed/internal/tools/snippets"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

const migrationLockID = 7_402_002

// Repository stores Snippets in Postgres.
type Repository struct {
	pool *pgxpool.Pool
}

var _ snippets.Repository = (*Repository)(nil)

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

	if _, err := conn.Exec(ctx, "CREATE TABLE IF NOT EXISTS snippets_schema_migrations (name TEXT PRIMARY KEY)"); err != nil {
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
		if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM snippets_schema_migrations WHERE name = $1)", name).Scan(&applied); err != nil {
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
		if _, err := tx.Exec(ctx, "INSERT INTO snippets_schema_migrations (name) VALUES ($1)", name); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Create stores the Snippet.
func (r *Repository) Create(ctx context.Context, s snippets.Snippet) error {
	_, err := r.pool.Exec(ctx,
		"INSERT INTO snippets_snippets (id, name, content, created_at) VALUES ($1, $2, $3, $4)",
		s.ID, s.Name, s.Content, s.CreatedAt)
	return err
}

// Get returns the Snippet, or snippets.ErrSnippetNotFound.
func (r *Repository) Get(ctx context.Context, id string) (snippets.Snippet, error) {
	var s snippets.Snippet
	err := r.pool.QueryRow(ctx, "SELECT id, name, content, created_at FROM snippets_snippets WHERE id = $1", id).
		Scan(&s.ID, &s.Name, &s.Content, &s.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return snippets.Snippet{}, snippets.ErrSnippetNotFound
	}
	return s, err
}

// List returns every Snippet, newest first.
func (r *Repository) List(ctx context.Context) ([]snippets.Snippet, error) {
	rows, err := r.pool.Query(ctx, "SELECT id, name, content, created_at FROM snippets_snippets ORDER BY created_at DESC, id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []snippets.Snippet{}
	for rows.Next() {
		var s snippets.Snippet
		if err := rows.Scan(&s.ID, &s.Name, &s.Content, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Delete removes the Snippet, or returns snippets.ErrSnippetNotFound.
func (r *Repository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM snippets_snippets WHERE id = $1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return snippets.ErrSnippetNotFound
	}
	return nil
}

// Rename changes the Snippet's name, or returns snippets.ErrSnippetNotFound.
func (r *Repository) Rename(ctx context.Context, id, name string) error {
	tag, err := r.pool.Exec(ctx, "UPDATE snippets_snippets SET name = $2 WHERE id = $1", id, name)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return snippets.ErrSnippetNotFound
	}
	return nil
}
