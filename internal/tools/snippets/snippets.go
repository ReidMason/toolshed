package snippets

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/hex"
	"errors"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/ReidMason/toolshed/internal/lib/randname"
)

// MaxContentBytes is the largest Snippet content accepted.
const MaxContentBytes = 1 << 20

var (
	ErrContentTooLarge = errors.New("snippet content too large")
	ErrContentRequired = errors.New("snippet content is required")
	ErrNameRequired    = errors.New("snippet name is required")
)

// Service is the Snippets domain logic over a Repository.
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService builds the Snippets service over the given repository.
func NewService(repo Repository) Service { return Service{repo: repo, now: time.Now} }

// Create saves a Snippet, naming it randomly when name is blank.
func (s Service) Create(ctx context.Context, name, content string) (Snippet, error) {
	if len(content) > MaxContentBytes {
		return Snippet{}, ErrContentTooLarge
	}
	if strings.TrimSpace(content) == "" {
		return Snippet{}, ErrContentRequired
	}
	sn := Snippet{ID: newID(), Name: strings.TrimSpace(name), Content: content, CreatedAt: s.now()}
	if sn.Name == "" {
		sn.Name = randname.Name(rand.IntN)
	}
	if err := s.repo.Create(ctx, sn); err != nil {
		return Snippet{}, err
	}
	return sn, nil
}

// List returns every Snippet, newest first.
func (s Service) List(ctx context.Context) ([]Snippet, error) { return s.repo.List(ctx) }

// Get returns ErrSnippetNotFound when the id is unknown.
func (s Service) Get(ctx context.Context, id string) (Snippet, error) { return s.repo.Get(ctx, id) }

// Delete returns ErrSnippetNotFound when the id is unknown.
func (s Service) Delete(ctx context.Context, id string) error { return s.repo.Delete(ctx, id) }

// Rename renames a Snippet and returns it; ErrSnippetNotFound when the id is unknown.
func (s Service) Rename(ctx context.Context, id, name string) (Snippet, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Snippet{}, ErrNameRequired
	}
	if err := s.repo.Rename(ctx, id, name); err != nil {
		return Snippet{}, err
	}
	return s.repo.Get(ctx, id)
}

func newID() string {
	var b [12]byte
	_, _ = cryptorand.Read(b[:])
	return hex.EncodeToString(b[:])
}
