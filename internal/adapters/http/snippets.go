package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/ReidMason/toolshed/internal/adapters/http/httpx"
	"github.com/ReidMason/toolshed/internal/tools/snippets"
)

// maxSnippetRequestBytes leaves room for JSON escaping and the name around maximal content.
const maxSnippetRequestBytes = 6*snippets.MaxContentBytes + 4096

// SnippetsTool serves the Snippets service over HTTP.
type SnippetsTool struct {
	svc snippets.Service
}

// NewSnippetsTool builds the Snippets HTTP tool over the given service.
func NewSnippetsTool(svc snippets.Service) SnippetsTool { return SnippetsTool{svc: svc} }

// ID is the URL segment the tool is mounted under.
func (SnippetsTool) ID() string { return "snippets" }

// Register adds the tool's routes to its own mux.
func (t SnippetsTool) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /snippets", t.createSnippet)
	mux.HandleFunc("GET /snippets", t.listSnippets)
	mux.HandleFunc("GET /snippets/{id}", t.getSnippet)
	mux.HandleFunc("GET /snippets/{id}/raw", t.rawSnippet)
	mux.HandleFunc("DELETE /snippets/{id}", t.deleteSnippet)
	mux.HandleFunc("PATCH /snippets/{id}", t.renameSnippet)
}

type snippetView struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

func viewOf(s snippets.Snippet) snippetView {
	return snippetView{ID: s.ID, Name: s.Name, Content: s.Content, CreatedAt: s.CreatedAt}
}

func summaryOf(s snippets.Snippet) snippetSummary {
	return snippetSummary{ID: s.ID, Name: s.Name, Preview: previewOf(s.Content), CreatedAt: s.CreatedAt}
}

type snippetSummary struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Preview   string    `json:"preview"`
	CreatedAt time.Time `json:"createdAt"`
}

const previewRunes = 100

func previewOf(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if r := []rune(line); len(r) > previewRunes {
			return string(r[:previewRunes]) + "…"
		}
		return line
	}
	return ""
}

func (t SnippetsTool) listSnippets(w http.ResponseWriter, r *http.Request) {
	all, err := t.svc.List(r.Context())
	if err != nil {
		snippetServerError(w, r, "list snippets", err)
		return
	}
	out := make([]snippetSummary, 0, len(all))
	for _, s := range all {
		out = append(out, summaryOf(s))
	}
	httpx.WriteJSON(w, out)
}

func (t SnippetsTool) createSnippet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSnippetRequestBytes)).Decode(&body); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			snippetTooLargeError(w)
			return
		}
		http.Error(w, "expected JSON body", http.StatusBadRequest)
		return
	}
	s, err := t.svc.Create(r.Context(), body.Name, body.Content)
	switch {
	case errors.Is(err, snippets.ErrContentTooLarge):
		snippetTooLargeError(w)
		return
	case errors.Is(err, snippets.ErrContentRequired):
		http.Error(w, "content is required", http.StatusBadRequest)
		return
	case err != nil:
		snippetServerError(w, r, "create snippet", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	httpx.WriteJSON(w, viewOf(s))
}

func (t SnippetsTool) getSnippet(w http.ResponseWriter, r *http.Request) {
	s, ok := t.findSnippet(w, r)
	if !ok {
		return
	}
	httpx.WriteJSON(w, viewOf(s))
}

func (t SnippetsTool) renameSnippet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil {
		http.Error(w, "expected JSON body", http.StatusBadRequest)
		return
	}
	s, err := t.svc.Rename(r.Context(), r.PathValue("id"), body.Name)
	switch {
	case errors.Is(err, snippets.ErrNameRequired):
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	case errors.Is(err, snippets.ErrSnippetNotFound):
		http.NotFound(w, r)
		return
	case err != nil:
		snippetServerError(w, r, "rename snippet", err)
		return
	}
	httpx.WriteJSON(w, viewOf(s))
}

func (t SnippetsTool) rawSnippet(w http.ResponseWriter, r *http.Request) {
	s, ok := t.findSnippet(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write([]byte(s.Content))
}

func (t SnippetsTool) deleteSnippet(w http.ResponseWriter, r *http.Request) {
	err := t.svc.Delete(r.Context(), r.PathValue("id"))
	if errors.Is(err, snippets.ErrSnippetNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		snippetServerError(w, r, "delete snippet", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (t SnippetsTool) findSnippet(w http.ResponseWriter, r *http.Request) (snippets.Snippet, bool) {
	s, err := t.svc.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, snippets.ErrSnippetNotFound) {
		http.NotFound(w, r)
		return snippets.Snippet{}, false
	}
	if err != nil {
		snippetServerError(w, r, "get snippet", err)
		return snippets.Snippet{}, false
	}
	return s, true
}

func snippetTooLargeError(w http.ResponseWriter) {
	http.Error(w, fmt.Sprintf("content exceeds %d bytes", snippets.MaxContentBytes), http.StatusRequestEntityTooLarge)
}

func snippetServerError(w http.ResponseWriter, r *http.Request, op string, err error) {
	slog.ErrorContext(r.Context(), op, "error", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
