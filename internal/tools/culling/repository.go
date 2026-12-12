package culling

import (
	"cmp"
	"context"
	"slices"
	"sync"
)

// Repository holds the Photos currently in Incoming.
type Repository interface {
	List(ctx context.Context) ([]Photo, error)
	Get(ctx context.Context, path string) (Photo, bool, error)
	Save(ctx context.Context, p Photo) error
	Delete(ctx context.Context, paths []string) error
}

// MemoryRepository is an in-memory Repository for tests and local runs.
type MemoryRepository struct {
	mu     sync.Mutex
	photos map[string]Photo
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{photos: map[string]Photo{}}
}

func (r *MemoryRepository) List(context.Context) ([]Photo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Photo, 0, len(r.photos))
	for _, p := range r.photos {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b Photo) int { return cmp.Compare(a.Path, b.Path) })
	return out, nil
}

func (r *MemoryRepository) Get(_ context.Context, path string) (Photo, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.photos[path]
	return p, ok, nil
}

func (r *MemoryRepository) Save(_ context.Context, p Photo) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.photos[p.Path] = p
	return nil
}

func (r *MemoryRepository) Delete(_ context.Context, paths []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range paths {
		delete(r.photos, p)
	}
	return nil
}
