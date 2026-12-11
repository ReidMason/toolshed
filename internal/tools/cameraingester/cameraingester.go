// Package cameraingester is the Camera Ingester backend tool: it imports Media from a card by browser upload.
package cameraingester

import (
	cryptorand "crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ReidMason/toolshed/internal/httpx"
)

// Tool is the Camera Ingester backend tool.
type Tool struct {
	dir  MediaDirectory
	repo Repository
	now  func() time.Time
	// startMu serialises the active-Import check with Import creation.
	startMu *sync.Mutex
}

// Option customises a Tool.
type Option func(*Tool)

// WithClock overrides the time source used for Import timestamps.
func WithClock(now func() time.Time) Option { return func(t *Tool) { t.now = now } }

// New builds the Camera Ingester tool over the given Media directory and repository.
func New(dir MediaDirectory, repo Repository, opts ...Option) Tool {
	t := Tool{dir: dir, repo: repo, now: time.Now, startMu: &sync.Mutex{}}
	for _, o := range opts {
		o(&t)
	}
	return t
}

// ID is the URL segment the tool is mounted under.
func (Tool) ID() string { return "camera-ingester" }

// Register adds the tool's routes to its own mux.
func (t Tool) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /cameras", t.listCameras)
	mux.HandleFunc("POST /cameras", t.createCamera)
	mux.HandleFunc("PATCH /cameras/{id}", t.renameCamera)
	mux.HandleFunc("POST /cameras/identify", t.identifyCamera)
	mux.HandleFunc("POST /imports", t.startImport)
	mux.HandleFunc("GET /imports", t.listImports)
	mux.HandleFunc("GET /imports/{id}", t.getImport)
	mux.HandleFunc("PATCH /imports/{id}", t.renameImport)
	mux.HandleFunc("PUT /imports/{id}/camera", t.relabelImport)
	mux.HandleFunc("DELETE /imports/{id}", t.deleteImport)
	mux.HandleFunc("PUT /imports/{id}/media", t.uploadMedia)
	mux.HandleFunc("POST /imports/{id}/complete", t.completeImport)
}

type importView struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Status      Status         `json:"status"`
	Directory   string         `json:"directory"`
	CameraID    *string        `json:"cameraId"`
	CameraName  *string        `json:"cameraName"`
	CreatedAt   time.Time      `json:"createdAt"`
	MediaCount  int            `json:"mediaCount"`
	TotalSize   int64          `json:"totalSize"`
	ByType      map[string]int `json:"byType"`
	Ignored     map[string]int `json:"ignored"`
	FailedCount int            `json:"failedCount"`
	Failed      []failedView   `json:"failed"`
}

type failedView struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

func viewOf(imp Import, cameras []Camera) importView {
	v := importView{
		ID: imp.ID, Name: imp.Name, Status: imp.Status, Directory: imp.Directory, CreatedAt: imp.CreatedAt,
		ByType: map[string]int{}, Ignored: map[string]int{}, Failed: []failedView{},
	}
	if i := slices.IndexFunc(cameras, func(c Camera) bool { return c.ID == imp.CameraID }); i >= 0 {
		v.CameraID, v.CameraName = &cameras[i].ID, &cameras[i].Name
	}
	for _, m := range imp.Media {
		if m.Status == MediaFailed {
			v.Failed = append(v.Failed, failedView{Path: m.Path, Reason: m.Reason})
			continue
		}
		v.MediaCount++
		v.TotalSize += m.Size
		v.ByType[m.Type]++
	}
	v.FailedCount = len(v.Failed)
	for _, f := range imp.Ignored {
		v.Ignored[f.Reason]++
	}
	return v
}

type startRequest struct {
	CardSize        int64  `json:"cardSize"`
	CameraID        string `json:"cameraId"`
	LayoutSignature string `json:"layoutSignature"`
}

func (t Tool) startImport(w http.ResponseWriter, r *http.Request) {
	var req startRequest
	if r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
	}
	t.startMu.Lock()
	defer t.startMu.Unlock()

	existing, err := t.repo.List(r.Context())
	if err != nil {
		serverError(w, r, "list imports", err)
		return
	}
	if slices.ContainsFunc(existing, func(imp Import) bool { return imp.Status == StatusImporting }) {
		http.Error(w, "An Import is already in progress. Finish it before starting another.", http.StatusConflict)
		return
	}
	free, err := t.dir.FreeSpace(r.Context())
	if err != nil {
		serverError(w, r, "check free space", err)
		return
	}
	if req.CardSize > free {
		http.Error(w, "Not enough free space for this card. Free up space on the server and try again.", http.StatusInsufficientStorage)
		return
	}
	cameraDir, ok := t.cameraDirectory(w, r, req.CameraID)
	if !ok {
		return
	}
	if req.CameraID != "" && req.LayoutSignature != "" {
		if err := t.repo.AddCameraLayout(r.Context(), req.CameraID, req.LayoutSignature); err != nil {
			writeRepoError(w, r, "learn camera layout", err)
			return
		}
	}
	now := t.now().UTC()
	stamp := now.Format("20060102-150405")
	imp := Import{
		ID:        newID(),
		Name:      stamp,
		Directory: cameraDir + "/" + stamp,
		CameraID:  req.CameraID,
		Status:    StatusImporting,
		CreatedAt: now,
	}
	if err := t.repo.Create(r.Context(), imp); err != nil {
		serverError(w, r, "create import", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	t.writeView(w, r, imp)
}

func (t Tool) writeView(w http.ResponseWriter, r *http.Request, imp Import) {
	cameras, err := t.repo.ListCameras(r.Context())
	if err != nil {
		serverError(w, r, "list cameras", err)
		return
	}
	httpx.WriteJSON(w, viewOf(imp, cameras))
}

func (t Tool) listImports(w http.ResponseWriter, r *http.Request) {
	imports, err := t.repo.List(r.Context())
	if err != nil {
		serverError(w, r, "list imports", err)
		return
	}
	cameras, err := t.repo.ListCameras(r.Context())
	if err != nil {
		serverError(w, r, "list cameras", err)
		return
	}
	views := make([]importView, 0, len(imports))
	for _, imp := range imports {
		views = append(views, viewOf(imp, cameras))
	}
	httpx.WriteJSON(w, views)
}

func (t Tool) getImport(w http.ResponseWriter, r *http.Request) {
	imp, err := t.repo.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeRepoError(w, r, "get import", err)
		return
	}
	t.writeView(w, r, imp)
}

func (t Tool) completeImport(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	imp, err := t.repo.Get(r.Context(), id)
	if err != nil {
		writeRepoError(w, r, "get import", err)
		return
	}
	if slices.ContainsFunc(imp.Media, func(m Media) bool { return m.Status != MediaVerified }) {
		http.Error(w, "import has unverified media", http.StatusConflict)
		return
	}
	if err := t.repo.Complete(r.Context(), id); err != nil {
		writeRepoError(w, r, "complete import", err)
		return
	}
	t.getImport(w, r)
}

const hashHeader = "X-Content-SHA256"

func validHash(h string) bool {
	b, err := hex.DecodeString(h)
	return err == nil && len(b) == sha256.Size
}

func (t Tool) renameImport(w http.ResponseWriter, r *http.Request) {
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
	if err := t.repo.Rename(r.Context(), r.PathValue("id"), name); err != nil {
		writeRepoError(w, r, "rename import", err)
		return
	}
	t.getImport(w, r)
}

func (t Tool) deleteImport(w http.ResponseWriter, r *http.Request) {
	imp, err := t.repo.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeRepoError(w, r, "get import", err)
		return
	}
	if imp.Status != StatusComplete {
		http.Error(w, "import is still active", http.StatusConflict)
		return
	}
	if err := t.dir.RemoveAll(r.Context(), imp.Directory); err != nil {
		serverError(w, r, "remove media", err, "directory", imp.Directory)
		return
	}
	if err := t.repo.Delete(r.Context(), imp.ID); err != nil {
		writeRepoError(w, r, "delete import", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type uploadResult struct {
	Outcome string `json:"outcome"`
	Reason  string `json:"reason,omitempty"`
}

func (t Tool) uploadMedia(w http.ResponseWriter, r *http.Request) {
	imp, err := t.repo.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeRepoError(w, r, "get import", err)
		return
	}
	cardPath, ok := cleanMediaPath(r.URL.Query().Get("path"))
	if !ok {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	browserHash := r.Header.Get(hashHeader)
	if !validHash(browserHash) {
		http.Error(w, "missing or invalid "+hashHeader, http.StatusBadRequest)
		return
	}
	mediaType, reason := classify(cardPath, r.Header.Get("Content-Type"))
	if reason != "" {
		if err := t.repo.RecordIgnored(r.Context(), imp.ID, IgnoredFile{Path: cardPath, Reason: reason}); err != nil {
			writeRepoError(w, r, "record ignored file", err)
			return
		}
		httpx.WriteJSON(w, uploadResult{Outcome: "ignored", Reason: reason})
		return
	}
	hasher := sha256.New()
	body := io.Reader(io.TeeReader(r.Body, hasher))
	var head *headCapture
	if t.wantsSerial(r, imp, mediaType) {
		head = &headCapture{}
		body = io.TeeReader(body, head)
	}
	size, err := t.dir.Put(r.Context(), imp.Directory+"/"+cardPath, body)
	if err != nil {
		serverError(w, r, "store media", err, "path", cardPath)
		return
	}
	media := Media{Path: cardPath, Type: mediaType, Size: size, Status: MediaVerified}
	if !strings.EqualFold(hex.EncodeToString(hasher.Sum(nil)), browserHash) {
		media.Status, media.Reason = MediaFailed, "hash mismatch"
	}
	if err := t.repo.RecordMedia(r.Context(), imp.ID, media); err != nil {
		writeRepoError(w, r, "record media", err)
		return
	}
	if head != nil {
		t.learnSerial(r, imp, head.buf.Bytes())
	}
	httpx.WriteJSON(w, uploadResult{Outcome: string(media.Status), Reason: media.Reason})
}

func serverError(w http.ResponseWriter, r *http.Request, op string, err error, args ...any) {
	slog.ErrorContext(r.Context(), op, append([]any{"error", err}, args...)...)
	http.Error(w, "internal error", http.StatusInternalServerError)
}

func writeRepoError(w http.ResponseWriter, r *http.Request, op string, err error) {
	if errors.Is(err, ErrImportNotFound) || errors.Is(err, ErrCameraNotFound) {
		http.NotFound(w, r)
		return
	}
	serverError(w, r, op, err)
}

func newID() string {
	var b [12]byte
	_, _ = cryptorand.Read(b[:])
	return hex.EncodeToString(b[:])
}
