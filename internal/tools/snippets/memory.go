package snippets

import (
	"context"
	"sync"
)

// MemoryRepository is an in-memory Repository for tests and local runs.
type MemoryRepository struct {
	mu       sync.Mutex
	snippets []Snippet
}

func NewMemoryRepository() *MemoryRepository { return &MemoryRepository{} }

func (r *MemoryRepository) Create(_ context.Context, s Snippet) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.snippets = append(r.snippets, s)
	return nil
}

func (r *MemoryRepository) Get(_ context.Context, id string) (Snippet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.snippets {
		if s.ID == id {
			return s, nil
		}
	}
	return Snippet{}, ErrSnippetNotFound
}
