package cameraingester

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/ReidMason/toolshed/internal/httpx"
)

const unlabelledDirectory = "unlabelled"

type cameraView struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Serials          []string `json:"serials"`
	LayoutSignatures []string `json:"layoutSignatures"`
}

func cameraViewOf(c Camera) cameraView {
	v := cameraView{ID: c.ID, Name: c.Name, Serials: c.Serials, LayoutSignatures: c.Layouts}
	if v.Serials == nil {
		v.Serials = []string{}
	}
	if v.LayoutSignatures == nil {
		v.LayoutSignatures = []string{}
	}
	return v
}

type cameraRequest struct {
	Name string `json:"name"`
}

func decodeName(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req cameraRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return "", false
	}
	return strings.TrimSpace(req.Name), true
}

func (t Tool) listCameras(w http.ResponseWriter, r *http.Request) {
	cameras, err := t.repo.ListCameras(r.Context())
	if err != nil {
		serverError(w, r, "list cameras", err)
		return
	}
	views := make([]cameraView, 0, len(cameras))
	for _, c := range cameras {
		views = append(views, cameraViewOf(c))
	}
	httpx.WriteJSON(w, views)
}

func (t Tool) createCamera(w http.ResponseWriter, r *http.Request) {
	name, ok := decodeName(w, r)
	if !ok {
		return
	}
	existing, err := t.repo.ListCameras(r.Context())
	if err != nil {
		serverError(w, r, "list cameras", err)
		return
	}
	id := newID()
	c := Camera{ID: id, Name: name, Directory: uniqueDirectory(name, id, existing)}
	if err := t.repo.CreateCamera(r.Context(), c); err != nil {
		serverError(w, r, "create camera", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	httpx.WriteJSON(w, cameraViewOf(c))
}

func (t Tool) renameCamera(w http.ResponseWriter, r *http.Request) {
	name, ok := decodeName(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if err := t.repo.RenameCamera(r.Context(), id, name); err != nil {
		writeRepoError(w, r, "rename camera", err)
		return
	}
	c, err := t.repo.GetCamera(r.Context(), id)
	if err != nil {
		writeRepoError(w, r, "get camera", err)
		return
	}
	httpx.WriteJSON(w, cameraViewOf(c))
}

// uniqueDirectory slugs the name into a folder that no other Camera uses, so renaming never moves storage.
func uniqueDirectory(name, id string, existing []Camera) string {
	slug := slugify(name)
	for _, c := range existing {
		if c.Directory == slug {
			return slug + "-" + id[:6]
		}
	}
	return slug
}

func slugify(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		if r < 128 && (r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		} else {
			dash = true
		}
	}
	if b.Len() == 0 || b.String() == unlabelledDirectory {
		return "camera"
	}
	return b.String()
}

type identifyResult struct {
	Camera *cameraView `json:"camera"`
}

func (t Tool) identifyCamera(w http.ResponseWriter, r *http.Request) {
	head, err := io.ReadAll(io.LimitReader(r.Body, exifHeadMaxSize))
	if err != nil {
		http.Error(w, "unreadable body", http.StatusBadRequest)
		return
	}
	cameras, err := t.repo.ListCameras(r.Context())
	if err != nil {
		serverError(w, r, "list cameras", err)
		return
	}
	var match *Camera
	if serial, ok := bodySerial(head); ok {
		match = findCamera(cameras, func(c Camera) bool { return slices.Contains(c.Serials, serial) })
	}
	if signature := r.URL.Query().Get("layoutSignature"); match == nil && signature != "" {
		match = findCamera(cameras, func(c Camera) bool { return slices.Contains(c.Layouts, signature) })
	}
	result := identifyResult{}
	if match != nil {
		v := cameraViewOf(*match)
		result.Camera = &v
	}
	httpx.WriteJSON(w, result)
}

func findCamera(cameras []Camera, match func(Camera) bool) *Camera {
	if i := slices.IndexFunc(cameras, match); i >= 0 {
		return &cameras[i]
	}
	return nil
}

// headCapture keeps the first exifHeadMaxSize bytes written to it.
type headCapture struct{ buf bytes.Buffer }

func (h *headCapture) Write(p []byte) (int, error) {
	if room := exifHeadMaxSize - h.buf.Len(); room > 0 {
		h.buf.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

// learnSerial attaches the photo's body serial to the Import's Camera if that Camera has none yet.
func (t Tool) learnSerial(r *http.Request, imp Import, head []byte) {
	if imp.CameraID == "" {
		return
	}
	serial, ok := bodySerial(head)
	if !ok {
		return
	}
	if err := t.repo.AddCameraSerial(r.Context(), imp.CameraID, serial); err != nil {
		slog.ErrorContext(r.Context(), "learn camera serial", "error", err)
	}
}

func (t Tool) wantsSerial(r *http.Request, imp Import, mediaType string) bool {
	if imp.CameraID == "" || (mediaType != "jpeg" && mediaType != "raw") {
		return false
	}
	cam, err := t.repo.GetCamera(r.Context(), imp.CameraID)
	return err == nil && len(cam.Serials) == 0
}

type relabelRequest struct {
	CameraID *string `json:"cameraId"`
}

func (t Tool) relabelImport(w http.ResponseWriter, r *http.Request) {
	var req relabelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	imp, err := t.repo.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeRepoError(w, r, "get import", err)
		return
	}
	if imp.Status != StatusComplete {
		http.Error(w, "import is still in progress", http.StatusConflict)
		return
	}
	cameraID := ""
	if req.CameraID != nil {
		cameraID = *req.CameraID
	}
	cameraDir, ok := t.cameraDirectory(w, r, cameraID)
	if !ok {
		return
	}
	directory := cameraDir + "/" + path.Base(imp.Directory)
	if directory != imp.Directory {
		if err := t.dir.Move(r.Context(), imp.Directory, directory); err != nil {
			serverError(w, r, "move import", err)
			return
		}
	}
	if err := t.repo.SetImportCamera(r.Context(), imp.ID, cameraID, directory); err != nil {
		writeRepoError(w, r, "relabel import", err)
		return
	}
	imp.CameraID, imp.Directory = cameraID, directory
	t.writeView(w, r, imp)
}

// cameraDirectory resolves the storage folder for a Camera id, or unlabelled when empty.
func (t Tool) cameraDirectory(w http.ResponseWriter, r *http.Request, cameraID string) (string, bool) {
	if cameraID == "" {
		return unlabelledDirectory, true
	}
	cam, err := t.repo.GetCamera(r.Context(), cameraID)
	if errors.Is(err, ErrCameraNotFound) {
		http.Error(w, "unknown camera", http.StatusBadRequest)
		return "", false
	}
	if err != nil {
		serverError(w, r, "get camera", err)
		return "", false
	}
	return cam.Directory, true
}
