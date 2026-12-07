package files

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"sync"
)

// MemoryStore is an in-memory ObjectStore for tests and local runs.
type MemoryStore struct {
	mu      sync.Mutex
	objects map[string][]byte
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{objects: map[string][]byte{}} }

func (s *MemoryStore) Put(_ context.Context, key string, r io.Reader) (int64, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = data
	return int64(len(data)), nil
}

func (s *MemoryStore) Get(_ context.Context, key string) (io.ReadCloser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.objects[key]
	if !ok {
		return nil, errors.New("object not found")
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (s *MemoryStore) Delete(_ context.Context, keys ...string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, k := range keys {
		delete(s.objects, k)
	}
	return nil
}

// Count is the number of stored objects.
func (s *MemoryStore) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.objects)
}

// TotalBytes is the combined size of stored objects.
func (s *MemoryStore) TotalBytes() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	var n int64
	for _, d := range s.objects {
		n += int64(len(d))
	}
	return n
}

// MemoryRepository is an in-memory Repository for tests and local runs.
type MemoryRepository struct {
	mu      sync.Mutex
	bundles []Bundle
}

func NewMemoryRepository() *MemoryRepository { return &MemoryRepository{} }

func (r *MemoryRepository) Create(_ context.Context, b Bundle) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bundles = append(r.bundles, b)
	return nil
}

func (r *MemoryRepository) List(context.Context) ([]Bundle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := slices.Clone(r.bundles)
	slices.Reverse(out)
	slices.SortStableFunc(out, func(a, b Bundle) int { return b.CreatedAt.Compare(a.CreatedAt) })
	return out, nil
}

func (r *MemoryRepository) Get(_ context.Context, id string) (Bundle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, b := range r.bundles {
		if b.ID == id {
			return b, nil
		}
	}
	return Bundle{}, ErrBundleNotFound
}

func (r *MemoryRepository) Rename(_ context.Context, id, name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.bundles {
		if r.bundles[i].ID == id {
			r.bundles[i].Name = name
			return nil
		}
	}
	return ErrBundleNotFound
}

func (r *MemoryRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, b := range r.bundles {
		if b.ID == id {
			r.bundles = slices.Delete(r.bundles, i, i+1)
			return nil
		}
	}
	return ErrBundleNotFound
}
