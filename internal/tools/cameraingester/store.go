package cameraingester

import (
	"context"
	"errors"
	"io"
	"time"
)

// ErrImportNotFound is returned when no Import has the requested id.
var ErrImportNotFound = errors.New("import not found")

// MediaDirectory holds Media bytes under slash-separated relative paths.
type MediaDirectory interface {
	Put(ctx context.Context, path string, r io.Reader) (size int64, err error)
	// RemoveAll deletes every stored path under dir; a missing dir is not an error.
	RemoveAll(ctx context.Context, dir string) error
	// FreeSpace returns the bytes available for new Media.
	FreeSpace(ctx context.Context) (int64, error)
}

// Repository holds Import metadata.
type Repository interface {
	Create(ctx context.Context, imp Import) error
	// List returns Imports newest first.
	List(ctx context.Context) ([]Import, error)
	// Get returns ErrImportNotFound when the id is unknown.
	Get(ctx context.Context, id string) (Import, error)
	// RecordMedia stores or replaces the Media at m.Path; it returns ErrImportNotFound when the id is unknown.
	RecordMedia(ctx context.Context, id string, m Media) error
	// RecordIgnored stores or replaces the ignored file at f.Path; it returns ErrImportNotFound when the id is unknown.
	RecordIgnored(ctx context.Context, id string, f IgnoredFile) error
	// RecordSkipped stores or replaces the skipped file at f.Path; it returns ErrImportNotFound when the id is unknown.
	RecordSkipped(ctx context.Context, id string, f SkippedFile) error
	// Complete marks the Import complete; it returns ErrImportNotFound when the id is unknown.
	Complete(ctx context.Context, id string) error
	// Rename sets the Import's name; it returns ErrImportNotFound when the id is unknown.
	Rename(ctx context.Context, id, name string) error
	// Delete removes the Import and its records; it returns ErrImportNotFound when the id is unknown.
	Delete(ctx context.Context, id string) error
}

// Status is the lifecycle state of an Import.
type Status string

const (
	StatusImporting Status = "importing"
	StatusComplete  Status = "complete"
)

// Import is one pass of pulling Media off a card into Directory.
type Import struct {
	ID        string
	Name      string
	Directory string
	Status    Status
	CreatedAt time.Time
	Media     []Media
	Ignored   []IgnoredFile
	Skipped   []SkippedFile
}

// MediaStatus is the verification state of a Media.
type MediaStatus string

const (
	MediaVerified MediaStatus = "verified"
	MediaFailed   MediaStatus = "failed"
)

// Media is a stored photo or video, at Path relative to the card root.
// It is verified when the browser's hash matches the server's, otherwise failed with a Reason.
type Media struct {
	Path   string
	Type   string
	Size   int64
	Status MediaStatus
	Reason string
	// ModifiedAt is the card file's modified time in Unix milliseconds, 0 if unknown.
	ModifiedAt int64
	// Hash is the hex SHA-256 the server computed for the stored bytes.
	Hash string
}

// IgnoredFile is a card file that was not stored, and why.
type IgnoredFile struct {
	Path   string
	Reason string
}

// SkippedFile is a card file that was not imported because an identical file is already stored.
type SkippedFile struct {
	Path string
	Size int64
}
