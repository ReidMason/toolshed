package snippets

import (
	"context"
	"errors"
	"time"
)

// ErrSnippetNotFound is returned when no Snippet has the requested id.
var ErrSnippetNotFound = errors.New("snippet not found")

// Repository holds Snippets.
type Repository interface {
	Create(ctx context.Context, s Snippet) error
	// List returns every Snippet, newest first.
	List(ctx context.Context) ([]Snippet, error)
	// Get returns ErrSnippetNotFound when the id is unknown.
	Get(ctx context.Context, id string) (Snippet, error)
	// Delete returns ErrSnippetNotFound when the id is unknown.
	Delete(ctx context.Context, id string) error
	// Rename returns ErrSnippetNotFound when the id is unknown.
	Rename(ctx context.Context, id, name string) error
}

// Snippet is a named piece of plain text with fixed content.
type Snippet struct {
	ID        string
	Name      string
	Content   string
	CreatedAt time.Time
}
