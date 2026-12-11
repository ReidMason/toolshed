// Package postgres is the pgx-backed Import repository of the Camera Ingester tool.
package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ReidMason/toolshed/internal/tools/cameraingester"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

const migrationLockID = 7_402_003

const foreignKeyViolation = "23503"

// Repository stores Imports in Postgres.
type Repository struct {
	pool *pgxpool.Pool
}

var _ cameraingester.Repository = (*Repository)(nil)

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

	if _, err := conn.Exec(ctx, "CREATE TABLE IF NOT EXISTS camera_ingester_schema_migrations (name TEXT PRIMARY KEY)"); err != nil {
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
		if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM camera_ingester_schema_migrations WHERE name = $1)", name).Scan(&applied); err != nil {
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
		if _, err := tx.Exec(ctx, "INSERT INTO camera_ingester_schema_migrations (name) VALUES ($1)", name); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Create stores the Import.
func (r *Repository) Create(ctx context.Context, imp cameraingester.Import) error {
	_, err := r.pool.Exec(ctx,
		"INSERT INTO camera_ingester_imports (id, name, directory, status, created_at, camera_id) VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''))",
		imp.ID, imp.Name, imp.Directory, string(imp.Status), imp.CreatedAt, imp.CameraID)
	return err
}

// Get returns the Import with its Media and ignored files, or cameraingester.ErrImportNotFound.
func (r *Repository) Get(ctx context.Context, id string) (cameraingester.Import, error) {
	imports, err := r.load(ctx, "WHERE id = $1", id)
	if err != nil {
		return cameraingester.Import{}, err
	}
	if len(imports) == 0 {
		return cameraingester.Import{}, cameraingester.ErrImportNotFound
	}
	return imports[0], nil
}

// List returns every Import with its Media and ignored files, newest first.
func (r *Repository) List(ctx context.Context) ([]cameraingester.Import, error) {
	return r.load(ctx, "")
}

func (r *Repository) load(ctx context.Context, where string, args ...any) ([]cameraingester.Import, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT id, name, directory, status, created_at, COALESCE(camera_id, '') FROM camera_ingester_imports "+where+" ORDER BY created_at DESC, seq DESC", args...)
	if err != nil {
		return nil, err
	}
	imports := []cameraingester.Import{}
	index := map[string]int{}
	for rows.Next() {
		var imp cameraingester.Import
		var status string
		if err := rows.Scan(&imp.ID, &imp.Name, &imp.Directory, &status, &imp.CreatedAt, &imp.CameraID); err != nil {
			rows.Close()
			return nil, err
		}
		imp.Status = cameraingester.Status(status)
		index[imp.ID] = len(imports)
		imports = append(imports, imp)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(imports) == 0 {
		return imports, nil
	}
	ids := make([]string, 0, len(imports))
	for _, imp := range imports {
		ids = append(ids, imp.ID)
	}

	mediaRows, err := r.pool.Query(ctx,
		"SELECT import_id, path, type, size, status, reason, modified_at, hash FROM camera_ingester_media WHERE import_id = ANY($1) ORDER BY path", ids)
	if err != nil {
		return nil, err
	}
	defer mediaRows.Close()
	for mediaRows.Next() {
		var id string
		var m cameraingester.Media
		var status string
		if err := mediaRows.Scan(&id, &m.Path, &m.Type, &m.Size, &status, &m.Reason, &m.ModifiedAt, &m.Hash); err != nil {
			return nil, err
		}
		m.Status = cameraingester.MediaStatus(status)
		imports[index[id]].Media = append(imports[index[id]].Media, m)
	}
	if err := mediaRows.Err(); err != nil {
		return nil, err
	}

	ignoredRows, err := r.pool.Query(ctx,
		"SELECT import_id, path, reason FROM camera_ingester_ignored WHERE import_id = ANY($1) ORDER BY path", ids)
	if err != nil {
		return nil, err
	}
	defer ignoredRows.Close()
	for ignoredRows.Next() {
		var id string
		var f cameraingester.IgnoredFile
		if err := ignoredRows.Scan(&id, &f.Path, &f.Reason); err != nil {
			return nil, err
		}
		imports[index[id]].Ignored = append(imports[index[id]].Ignored, f)
	}
	if err := ignoredRows.Err(); err != nil {
		return nil, err
	}

	skippedRows, err := r.pool.Query(ctx,
		"SELECT import_id, path, size FROM camera_ingester_skipped WHERE import_id = ANY($1) ORDER BY path", ids)
	if err != nil {
		return nil, err
	}
	defer skippedRows.Close()
	for skippedRows.Next() {
		var id string
		var f cameraingester.SkippedFile
		if err := skippedRows.Scan(&id, &f.Path, &f.Size); err != nil {
			return nil, err
		}
		imports[index[id]].Skipped = append(imports[index[id]].Skipped, f)
	}
	return imports, skippedRows.Err()
}

// RecordMedia stores or replaces the Media at m.Path.
func (r *Repository) RecordMedia(ctx context.Context, id string, m cameraingester.Media) error {
	return r.record(ctx, id,
		"INSERT INTO camera_ingester_media (import_id, path, type, size, status, reason, modified_at, hash) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) "+
			"ON CONFLICT (import_id, path) DO UPDATE SET type = EXCLUDED.type, size = EXCLUDED.size, status = EXCLUDED.status, reason = EXCLUDED.reason, "+
			"modified_at = EXCLUDED.modified_at, hash = EXCLUDED.hash",
		id, m.Path, m.Type, m.Size, string(m.Status), m.Reason, m.ModifiedAt, m.Hash)
}

// RecordIgnored stores or replaces the ignored file at f.Path.
func (r *Repository) RecordIgnored(ctx context.Context, id string, f cameraingester.IgnoredFile) error {
	return r.record(ctx, id,
		"INSERT INTO camera_ingester_ignored (import_id, path, reason) VALUES ($1, $2, $3) "+
			"ON CONFLICT (import_id, path) DO UPDATE SET reason = EXCLUDED.reason",
		id, f.Path, f.Reason)
}

// RecordSkipped stores or replaces the skipped file at f.Path.
func (r *Repository) RecordSkipped(ctx context.Context, id string, f cameraingester.SkippedFile) error {
	return r.record(ctx, id,
		"INSERT INTO camera_ingester_skipped (import_id, path, size) VALUES ($1, $2, $3) "+
			"ON CONFLICT (import_id, path) DO UPDATE SET size = EXCLUDED.size",
		id, f.Path, f.Size)
}

func (r *Repository) record(ctx context.Context, id, query string, args ...any) error {
	if _, err := r.pool.Exec(ctx, query, args...); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
			return cameraingester.ErrImportNotFound
		}
		return err
	}
	return nil
}

// Complete marks the Import complete, or returns cameraingester.ErrImportNotFound.
func (r *Repository) Complete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, "UPDATE camera_ingester_imports SET status = $2 WHERE id = $1", id, string(cameraingester.StatusComplete))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return cameraingester.ErrImportNotFound
	}
	return nil
}

// Rename sets the Import's name, or returns cameraingester.ErrImportNotFound.
func (r *Repository) Rename(ctx context.Context, id, name string) error {
	return r.affectOne(ctx, "UPDATE camera_ingester_imports SET name = $2 WHERE id = $1", id, name)
}

// Delete removes the Import with its Media and ignored files, or returns cameraingester.ErrImportNotFound.
func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.affectOne(ctx, "DELETE FROM camera_ingester_imports WHERE id = $1", id)
}

func (r *Repository) affectOne(ctx context.Context, query string, args ...any) error {
	tag, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return cameraingester.ErrImportNotFound
	}
	return nil
}

// SetImportCamera relabels the Import and records its new directory, or returns cameraingester.ErrImportNotFound.
func (r *Repository) SetImportCamera(ctx context.Context, id, cameraID, directory string) error {
	err := r.affectOne(ctx, "UPDATE camera_ingester_imports SET camera_id = NULLIF($2, ''), directory = $3 WHERE id = $1", id, cameraID, directory)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
		return cameraingester.ErrCameraNotFound
	}
	return err
}

// CreateCamera stores the Camera.
func (r *Repository) CreateCamera(ctx context.Context, c cameraingester.Camera) error {
	_, err := r.pool.Exec(ctx,
		"INSERT INTO camera_ingester_cameras (id, name, directory, serials, layouts) VALUES ($1, $2, $3, $4, $5)",
		c.ID, c.Name, c.Directory, nonNil(c.Serials), nonNil(c.Layouts))
	return err
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

const cameraColumns = "SELECT id, name, directory, serials, layouts FROM camera_ingester_cameras"

// ListCameras returns every Camera in creation order.
func (r *Repository) ListCameras(ctx context.Context) ([]cameraingester.Camera, error) {
	rows, err := r.pool.Query(ctx, cameraColumns+" ORDER BY seq")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cameras := []cameraingester.Camera{}
	for rows.Next() {
		var c cameraingester.Camera
		if err := rows.Scan(&c.ID, &c.Name, &c.Directory, &c.Serials, &c.Layouts); err != nil {
			return nil, err
		}
		cameras = append(cameras, c)
	}
	return cameras, rows.Err()
}

// GetCamera returns the Camera, or cameraingester.ErrCameraNotFound.
func (r *Repository) GetCamera(ctx context.Context, id string) (cameraingester.Camera, error) {
	var c cameraingester.Camera
	err := r.pool.QueryRow(ctx, cameraColumns+" WHERE id = $1", id).Scan(&c.ID, &c.Name, &c.Directory, &c.Serials, &c.Layouts)
	if errors.Is(err, pgx.ErrNoRows) {
		return cameraingester.Camera{}, cameraingester.ErrCameraNotFound
	}
	return c, err
}

// RenameCamera sets the Camera's name, or returns cameraingester.ErrCameraNotFound.
func (r *Repository) RenameCamera(ctx context.Context, id, name string) error {
	return r.updateCamera(ctx, "UPDATE camera_ingester_cameras SET name = $2 WHERE id = $1", id, name)
}

// AddCameraSerial attaches a body serial unless already present.
func (r *Repository) AddCameraSerial(ctx context.Context, id, serial string) error {
	return r.updateCamera(ctx, "UPDATE camera_ingester_cameras SET serials = CASE WHEN $2 = ANY(serials) THEN serials ELSE array_append(serials, $2) END WHERE id = $1", id, serial)
}

// AddCameraLayout attaches a layout signature unless already present.
func (r *Repository) AddCameraLayout(ctx context.Context, id, signature string) error {
	return r.updateCamera(ctx, "UPDATE camera_ingester_cameras SET layouts = CASE WHEN $2 = ANY(layouts) THEN layouts ELSE array_append(layouts, $2) END WHERE id = $1", id, signature)
}

func (r *Repository) updateCamera(ctx context.Context, query string, args ...any) error {
	tag, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return cameraingester.ErrCameraNotFound
	}
	return nil
}
