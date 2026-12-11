package cameraingester

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"math"
	"slices"
	"strings"
	"sync"
)

// MemoryDirectory is an in-memory MediaDirectory for tests and local runs.
type MemoryDirectory struct {
	mu    sync.Mutex
	files map[string][]byte
	parts map[string][]byte
	free  int64
}

func NewMemoryDirectory() *MemoryDirectory {
	return &MemoryDirectory{files: map[string][]byte{}, parts: map[string][]byte{}, free: math.MaxInt64}
}

func (d *MemoryDirectory) WritePart(_ context.Context, path string, offset int64, r io.Reader) (int64, error) {
	data, err := io.ReadAll(r)
	d.mu.Lock()
	defer d.mu.Unlock()
	if offset == 0 {
		delete(d.parts, path)
	} else if int64(len(d.parts[path])) != offset {
		return 0, ErrOffsetMismatch
	}
	if err != nil {
		return int64(len(d.parts[path])), err
	}
	part := append(d.parts[path], data...)
	d.parts[path] = part
	return int64(len(part)), nil
}

func (d *MemoryDirectory) PartSize(_ context.Context, path string) (int64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return int64(len(d.parts[path])), nil
}

func (d *MemoryDirectory) Commit(_ context.Context, path string) (int64, string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	data := d.parts[path]
	delete(d.parts, path)
	d.files[path] = data
	sum := sha256.Sum256(data)
	return int64(len(data)), hex.EncodeToString(sum[:]), nil
}

func (d *MemoryDirectory) Move(_ context.Context, from, to string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for p, data := range d.files {
		if rest, ok := strings.CutPrefix(p, from+"/"); ok {
			delete(d.files, p)
			d.files[to+"/"+rest] = data
		}
	}
	return nil
}

func (d *MemoryDirectory) RemoveAll(_ context.Context, dir string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for p := range d.files {
		if p == dir || strings.HasPrefix(p, dir+"/") {
			delete(d.files, p)
		}
	}
	for p := range d.parts {
		if p == dir || strings.HasPrefix(p, dir+"/") {
			delete(d.parts, p)
		}
	}
	return nil
}

// SetFreeSpace sets the bytes FreeSpace reports; it is unlimited by default.
func (d *MemoryDirectory) SetFreeSpace(n int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.free = n
}

func (d *MemoryDirectory) FreeSpace(context.Context) (int64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.free, nil
}

// Content returns the bytes stored at path.
func (d *MemoryDirectory) Content(path string) ([]byte, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	data, ok := d.files[path]
	return data, ok
}

// Paths lists every stored path in sorted order.
func (d *MemoryDirectory) Paths() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]string, 0, len(d.files))
	for p := range d.files {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

// MemoryRepository is an in-memory Repository for tests and local runs.
type MemoryRepository struct {
	mu      sync.Mutex
	imports []Import
	cameras []Camera
}

func NewMemoryRepository() *MemoryRepository { return &MemoryRepository{} }

func (r *MemoryRepository) Create(_ context.Context, imp Import) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.imports = append(r.imports, imp)
	return nil
}

func (r *MemoryRepository) List(context.Context) ([]Import, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Import, len(r.imports))
	for i, imp := range r.imports {
		out[i] = clone(imp)
	}
	slices.Reverse(out)
	slices.SortStableFunc(out, func(a, b Import) int { return b.CreatedAt.Compare(a.CreatedAt) })
	return out, nil
}

func (r *MemoryRepository) Get(_ context.Context, id string) (Import, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	imp, err := r.find(id)
	if err != nil {
		return Import{}, err
	}
	return clone(*imp), nil
}

func (r *MemoryRepository) RecordMedia(_ context.Context, id string, m Media) error {
	return r.update(id, func(imp *Import) {
		if i := slices.IndexFunc(imp.Media, func(e Media) bool { return e.Path == m.Path }); i >= 0 {
			imp.Media[i] = m
			return
		}
		imp.Media = append(imp.Media, m)
	})
}

func (r *MemoryRepository) RecordIgnored(_ context.Context, id string, f IgnoredFile) error {
	return r.update(id, func(imp *Import) {
		if i := slices.IndexFunc(imp.Ignored, func(e IgnoredFile) bool { return e.Path == f.Path }); i >= 0 {
			imp.Ignored[i] = f
			return
		}
		imp.Ignored = append(imp.Ignored, f)
	})
}

func (r *MemoryRepository) RecordSkipped(_ context.Context, id string, f SkippedFile) error {
	return r.update(id, func(imp *Import) {
		if i := slices.IndexFunc(imp.Skipped, func(e SkippedFile) bool { return e.Path == f.Path }); i >= 0 {
			imp.Skipped[i] = f
			return
		}
		imp.Skipped = append(imp.Skipped, f)
	})
}

func (r *MemoryRepository) Complete(_ context.Context, id string) error {
	return r.update(id, func(imp *Import) { imp.Status = StatusComplete })
}

func (r *MemoryRepository) Rename(_ context.Context, id, name string) error {
	return r.update(id, func(imp *Import) { imp.Name = name })
}

func (r *MemoryRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.IndexFunc(r.imports, func(imp Import) bool { return imp.ID == id })
	if i < 0 {
		return ErrImportNotFound
	}
	r.imports = slices.Delete(r.imports, i, i+1)
	return nil
}

func (r *MemoryRepository) SetImportCamera(_ context.Context, id, cameraID, directory string) error {
	return r.update(id, func(imp *Import) {
		imp.CameraID = cameraID
		imp.Directory = directory
	})
}

func (r *MemoryRepository) CreateCamera(_ context.Context, c Camera) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cameras = append(r.cameras, c)
	return nil
}

func (r *MemoryRepository) ListCameras(context.Context) ([]Camera, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Camera, len(r.cameras))
	for i, c := range r.cameras {
		out[i] = cloneCamera(c)
	}
	return out, nil
}

func (r *MemoryRepository) GetCamera(_ context.Context, id string) (Camera, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, err := r.findCamera(id)
	if err != nil {
		return Camera{}, err
	}
	return cloneCamera(*c), nil
}

func (r *MemoryRepository) RenameCamera(_ context.Context, id, name string) error {
	return r.updateCamera(id, func(c *Camera) { c.Name = name })
}

func (r *MemoryRepository) AddCameraSerial(_ context.Context, id, serial string) error {
	return r.updateCamera(id, func(c *Camera) {
		if !slices.Contains(c.Serials, serial) {
			c.Serials = append(c.Serials, serial)
		}
	})
}

func (r *MemoryRepository) AddCameraLayout(_ context.Context, id, signature string) error {
	return r.updateCamera(id, func(c *Camera) {
		if !slices.Contains(c.Layouts, signature) {
			c.Layouts = append(c.Layouts, signature)
		}
	})
}

func (r *MemoryRepository) updateCamera(id string, fn func(*Camera)) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, err := r.findCamera(id)
	if err != nil {
		return err
	}
	fn(c)
	return nil
}

func (r *MemoryRepository) findCamera(id string) (*Camera, error) {
	for i := range r.cameras {
		if r.cameras[i].ID == id {
			return &r.cameras[i], nil
		}
	}
	return nil, ErrCameraNotFound
}

func cloneCamera(c Camera) Camera {
	c.Serials = slices.Clone(c.Serials)
	c.Layouts = slices.Clone(c.Layouts)
	return c
}

func (r *MemoryRepository) update(id string, fn func(*Import)) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	imp, err := r.find(id)
	if err != nil {
		return err
	}
	fn(imp)
	return nil
}

func (r *MemoryRepository) find(id string) (*Import, error) {
	for i := range r.imports {
		if r.imports[i].ID == id {
			return &r.imports[i], nil
		}
	}
	return nil, ErrImportNotFound
}

func clone(imp Import) Import {
	imp.Media = slices.Clone(imp.Media)
	imp.Ignored = slices.Clone(imp.Ignored)
	imp.Skipped = slices.Clone(imp.Skipped)
	return imp
}
