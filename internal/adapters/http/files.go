package server

import (
	"archive/zip"
	"context"
	cryptorand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"mime"
	"mime/multipart"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ReidMason/toolshed/internal/adapters/http/httpx"
	"github.com/ReidMason/toolshed/internal/lib/randname"
	"github.com/ReidMason/toolshed/internal/tools/files"
)

// FilesTool is the Files backend tool.
type FilesTool struct {
	store files.ObjectStore
	repo  files.Repository
	now   func() time.Time
}

// Option customises a Tool.
type FilesOption func(*FilesTool)

// WithFilesClock overrides the time source used for Bundle creation times.
func WithFilesClock(now func() time.Time) FilesOption { return func(t *FilesTool) { t.now = now } }

// NewFilesTool builds the Files tool over the given storage and repository.
func NewFilesTool(store files.ObjectStore, repo files.Repository, opts ...FilesOption) FilesTool {
	t := FilesTool{store: store, repo: repo, now: time.Now}
	for _, o := range opts {
		o(&t)
	}
	return t
}

// ID is the URL segment the tool is mounted under.
func (FilesTool) ID() string { return "files" }

// Register adds the tool's routes to its own mux.
func (t FilesTool) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /bundles", t.createBundle)
	mux.HandleFunc("GET /bundles", t.listBundles)
	mux.HandleFunc("GET /bundles/{id}", t.getBundle)
	mux.HandleFunc("GET /bundles/{id}/zip", t.downloadZip)
	mux.HandleFunc("PATCH /bundles/{id}", t.renameBundle)
	mux.HandleFunc("DELETE /bundles/{id}", t.deleteBundle)
	mux.HandleFunc("GET /bundles/{id}/files/{path...}", t.downloadFile)
}

type bundleView struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	FileCount int       `json:"fileCount"`
	TotalSize int64     `json:"totalSize"`
	CreatedAt time.Time `json:"createdAt"`
}

func bundleViewOf(b files.Bundle) bundleView {
	return bundleView{ID: b.ID, Name: b.Name, FileCount: len(b.Files), TotalSize: b.TotalSize(), CreatedAt: b.CreatedAt}
}

type fileView struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

type bundleDetailView struct {
	bundleView
	Files []fileView `json:"files"`
}

func (t FilesTool) getBundle(w http.ResponseWriter, r *http.Request) {
	b, ok := t.findBundle(w, r)
	if !ok {
		return
	}
	detail := bundleDetailView{bundleView: bundleViewOf(b), Files: make([]fileView, 0, len(b.Files))}
	for _, f := range b.Files {
		detail.Files = append(detail.Files, fileView{Path: f.Path, Size: f.Size})
	}
	httpx.WriteJSON(w, detail)
}

func (t FilesTool) downloadFile(w http.ResponseWriter, r *http.Request) {
	b, ok := t.findBundle(w, r)
	if !ok {
		return
	}
	idx := slices.IndexFunc(b.Files, func(f files.File) bool { return f.Path == r.PathValue("path") })
	if idx < 0 {
		http.NotFound(w, r)
		return
	}
	f := b.Files[idx]
	body, err := t.store.Get(r.Context(), f.Key)
	if err != nil {
		filesServerError(w, r, "read file", err)
		return
	}
	defer body.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(f.Size, 10))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": path.Base(f.Path)}))
	_, _ = io.Copy(w, body)
}

func (t FilesTool) downloadZip(w http.ResponseWriter, r *http.Request) {
	b, ok := t.findBundle(w, r)
	if !ok {
		return
	}
	first, err := t.store.Get(r.Context(), b.Files[0].Key)
	if err != nil {
		filesServerError(w, r, "open file for zip", err, "path", b.Files[0].Path)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": b.Name + ".zip"}))
	zw := zip.NewWriter(w)
	for i, f := range b.Files {
		body := first
		if i > 0 {
			body, err = t.store.Get(r.Context(), f.Key)
		}
		if err == nil {
			err = addToZip(zw, f, body)
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "zip file", "error", err, "path", f.Path)
			// headers are already sent, so abort the connection rather than end a truncated zip cleanly
			panic(http.ErrAbortHandler)
		}
	}
	if err := zw.Close(); err != nil {
		slog.ErrorContext(r.Context(), "close zip", "error", err)
		panic(http.ErrAbortHandler)
	}
}

func addToZip(zw *zip.Writer, f files.File, body io.ReadCloser) error {
	defer body.Close()
	dst, err := zw.CreateHeader(&zip.FileHeader{Name: f.Path, Method: zip.Deflate})
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, body)
	return err
}

func (t FilesTool) renameBundle(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil {
		http.Error(w, "expected JSON body", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}
	id := r.PathValue("id")
	if err := t.repo.Rename(r.Context(), id, name); err != nil {
		t.writeRepoError(w, r, "rename bundle", err)
		return
	}
	b, ok := t.findBundle(w, r)
	if !ok {
		return
	}
	httpx.WriteJSON(w, bundleViewOf(b))
}

func (t FilesTool) deleteBundle(w http.ResponseWriter, r *http.Request) {
	b, ok := t.findBundle(w, r)
	if !ok {
		return
	}
	keys := make([]string, 0, len(b.Files))
	for _, f := range b.Files {
		keys = append(keys, f.Key)
	}
	// objects go first: if metadata were deleted first, a store failure would orphan them unreachably
	if err := t.store.Delete(r.Context(), keys...); err != nil {
		filesServerError(w, r, "delete objects", err, "bundle", b.ID)
		return
	}
	if err := t.repo.Delete(r.Context(), b.ID); err != nil {
		t.writeRepoError(w, r, "delete bundle", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func filesServerError(w http.ResponseWriter, r *http.Request, op string, err error, args ...any) {
	slog.ErrorContext(r.Context(), op, append([]any{"error", err}, args...)...)
	http.Error(w, "internal error", http.StatusInternalServerError)
}

func (FilesTool) writeRepoError(w http.ResponseWriter, r *http.Request, op string, err error) {
	if errors.Is(err, files.ErrBundleNotFound) {
		http.NotFound(w, r)
		return
	}
	filesServerError(w, r, op, err)
}

func (t FilesTool) findBundle(w http.ResponseWriter, r *http.Request) (files.Bundle, bool) {
	b, err := t.repo.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, files.ErrBundleNotFound) {
		http.NotFound(w, r)
		return files.Bundle{}, false
	}
	if err != nil {
		filesServerError(w, r, "get bundle", err)
		return files.Bundle{}, false
	}
	return b, true
}

func (t FilesTool) listBundles(w http.ResponseWriter, r *http.Request) {
	bundles, err := t.repo.List(r.Context())
	if err != nil {
		filesServerError(w, r, "list bundles", err)
		return
	}
	views := make([]bundleView, 0, len(bundles))
	for _, b := range bundles {
		views = append(views, bundleViewOf(b))
	}
	httpx.WriteJSON(w, views)
}

func (t FilesTool) createBundle(w http.ResponseWriter, r *http.Request) {
	mr, err := r.MultipartReader()
	if err != nil {
		http.Error(w, "expected multipart form", http.StatusBadRequest)
		return
	}
	id := newBundleID()
	bundle := files.Bundle{ID: id}
	committed := false
	inFlightKey := ""
	defer func() {
		if committed {
			return
		}
		keys := make([]string, 0, len(bundle.Files)+1)
		for _, f := range bundle.Files {
			keys = append(keys, f.Key)
		}
		// the object being written when the upload failed is not yet in bundle.Files
		if inFlightKey != "" {
			keys = append(keys, inFlightKey)
		}
		if err := t.store.Delete(context.WithoutCancel(r.Context()), keys...); err != nil {
			slog.ErrorContext(r.Context(), "clean up objects", "error", err)
		}
	}()
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			http.Error(w, "malformed upload", http.StatusBadRequest)
			return
		}
		switch part.FormName() {
		case "name":
			name, _ := io.ReadAll(io.LimitReader(part, 1024))
			bundle.Name = strings.TrimSpace(string(name))
		case "file":
			filePath, ok := cleanFilePath(rawFilename(part))
			if !ok {
				http.Error(w, "invalid file path", http.StatusBadRequest)
				return
			}
			inFlightKey = objectKey(id, len(bundle.Files))
			size, err := t.store.Put(r.Context(), inFlightKey, part)
			if err != nil {
				slog.ErrorContext(r.Context(), "store file", "error", err)
				http.Error(w, "upload failed", http.StatusInternalServerError)
				return
			}
			bundle.Files = append(bundle.Files, files.File{Path: filePath, Size: size, Key: inFlightKey})
			inFlightKey = ""
		}
	}
	if len(bundle.Files) == 0 {
		http.Error(w, "no files", http.StatusBadRequest)
		return
	}
	if dupes := duplicatePaths(bundle.Files); len(dupes) > 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		httpx.WriteJSON(w, duplicatePathsView{Error: "duplicate paths", Paths: dupes})
		return
	}
	if bundle.Name == "" {
		bundle.Name = randname.Name(rand.IntN)
	}
	bundle.CreatedAt = t.now()
	if err := t.repo.Create(r.Context(), bundle); err != nil {
		filesServerError(w, r, "create bundle", err)
		return
	}
	committed = true
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	httpx.WriteJSON(w, bundleViewOf(bundle))
}

type duplicatePathsView struct {
	Error string   `json:"error"`
	Paths []string `json:"paths"`
}

func duplicatePaths(fs []files.File) []string {
	seen := map[string]bool{}
	var dupes []string
	for _, f := range fs {
		if seen[f.Path] && !slices.Contains(dupes, f.Path) {
			dupes = append(dupes, f.Path)
		}
		seen[f.Path] = true
	}
	return dupes
}

// rawFilename returns the unmodified filename, since Part.FileName drops directories.
func rawFilename(p *multipart.Part) string {
	_, params, err := mime.ParseMediaType(p.Header.Get("Content-Disposition"))
	if err != nil {
		return ""
	}
	return params["filename"]
}

func objectKey(bundleID string, index int) string { return fmt.Sprintf("%s/%d", bundleID, index) }

// cleanFilePath returns the normalised relative path, dropping "." segments,
// or false if the path is empty, absolute, escapes upward or has empty segments.
func cleanFilePath(p string) (string, bool) {
	if p == "" || strings.ContainsAny(p, "\\\x00") {
		return "", false
	}
	var kept []string
	for _, seg := range strings.Split(p, "/") {
		switch seg {
		case "", "..":
			return "", false
		case ".":
		default:
			kept = append(kept, seg)
		}
	}
	if len(kept) == 0 {
		return "", false
	}
	return strings.Join(kept, "/"), true
}

func newBundleID() string {
	var b [12]byte
	_, _ = cryptorand.Read(b[:])
	return hex.EncodeToString(b[:])
}
