// Package cameraingester is the Camera Ingester backend tool: it imports Media from a card by browser upload.
package cameraingester

import (
	cryptorand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/ReidMason/toolshed/internal/httpx"
)

// Tool is the Camera Ingester backend tool.
type Tool struct {
	dir  MediaDirectory
	repo Repository
	now  func() time.Time
}

// Option customises a Tool.
type Option func(*Tool)

// WithClock overrides the time source used for Import timestamps.
func WithClock(now func() time.Time) Option { return func(t *Tool) { t.now = now } }

// New builds the Camera Ingester tool over the given Media directory and repository.
func New(dir MediaDirectory, repo Repository, opts ...Option) Tool {
	t := Tool{dir: dir, repo: repo, now: time.Now}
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
	mux.HandleFunc("PATCH /imports/{id}", t.relabelImport)
	mux.HandleFunc("PUT /imports/{id}/media", t.uploadMedia)
	mux.HandleFunc("POST /imports/{id}/complete", t.completeImport)
}

type importView struct {
	ID         string         `json:"id"`
	Status     Status         `json:"status"`
	Directory  string         `json:"directory"`
	CameraID   *string        `json:"cameraId"`
	CameraName *string        `json:"cameraName"`
	CreatedAt  time.Time      `json:"createdAt"`
	MediaCount int            `json:"mediaCount"`
	TotalSize  int64          `json:"totalSize"`
	ByType     map[string]int `json:"byType"`
	Ignored    map[string]int `json:"ignored"`
}

func viewOf(imp Import, cameras []Camera) importView {
	v := importView{
		ID: imp.ID, Status: imp.Status, Directory: imp.Directory, CreatedAt: imp.CreatedAt,
		MediaCount: len(imp.Media), ByType: map[string]int{}, Ignored: map[string]int{},
	}
	if i := slices.IndexFunc(cameras, func(c Camera) bool { return c.ID == imp.CameraID }); i >= 0 {
		v.CameraID, v.CameraName = &cameras[i].ID, &cameras[i].Name
	}
	for _, m := range imp.Media {
		v.TotalSize += m.Size
		v.ByType[m.Type]++
	}
	for _, f := range imp.Ignored {
		v.Ignored[f.Reason]++
	}
	return v
}

type startImportRequest struct {
	CameraID        string `json:"cameraId"`
	LayoutSignature string `json:"layoutSignature"`
}

func (t Tool) startImport(w http.ResponseWriter, r *http.Request) {
	var req startImportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		http.Error(w, "invalid body", http.StatusBadRequest)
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
	imp := Import{
		ID:        newID(),
		Directory: cameraDir + "/" + now.Format("20060102-150405"),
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
	if err := t.repo.Complete(r.Context(), id); err != nil {
		writeRepoError(w, r, "complete import", err)
		return
	}
	t.getImport(w, r)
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
	mediaType, reason := classify(cardPath, r.Header.Get("Content-Type"))
	if reason != "" {
		if err := t.repo.RecordIgnored(r.Context(), imp.ID, IgnoredFile{Path: cardPath, Reason: reason}); err != nil {
			writeRepoError(w, r, "record ignored file", err)
			return
		}
		httpx.WriteJSON(w, uploadResult{Outcome: "ignored", Reason: reason})
		return
	}
	body := io.Reader(r.Body)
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
	if err := t.repo.RecordMedia(r.Context(), imp.ID, Media{Path: cardPath, Type: mediaType, Size: size}); err != nil {
		writeRepoError(w, r, "record media", err)
		return
	}
	if head != nil {
		t.learnSerial(r, imp, head.buf.Bytes())
	}
	httpx.WriteJSON(w, uploadResult{Outcome: "stored"})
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
