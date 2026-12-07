package snippets

import (
	"context"
	"slices"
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

func (r *MemoryRepository) List(_ context.Context) ([]Snippet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := slices.Clone(r.snippets)
	slices.Reverse(out)
	return out, nil
}

func (r *MemoryRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, s := range r.snippets {
		if s.ID == id {
			r.snippets = slices.Delete(r.snippets, i, i+1)
			return nil
		}
	}
	return ErrSnippetNotFound
}

func (r *MemoryRepository) Rename(_ context.Context, id, name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.snippets {
		if r.snippets[i].ID == id {
			r.snippets[i].Name = name
			return nil
		}
	}
	return ErrSnippetNotFound
}
