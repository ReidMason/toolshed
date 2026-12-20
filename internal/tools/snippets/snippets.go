package snippets

import (
	cryptorand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"

	"github.com/ReidMason/toolshed/internal/adapters/http/httpx"
	"github.com/ReidMason/toolshed/internal/lib/randname"
)

// MaxContentBytes is the largest Snippet content accepted.
const MaxContentBytes = 1 << 20

// maxRequestBytes leaves room for JSON escaping and the name around maximal content.
const maxRequestBytes = 6*MaxContentBytes + 4096

// Tool is the Snippets backend tool.
type Tool struct {
	repo Repository
	now  func() time.Time
}

// New builds the Snippets tool over the given repository.
func New(repo Repository) Tool { return Tool{repo: repo, now: time.Now} }

// ID is the URL segment the tool is mounted under.
func (Tool) ID() string { return "snippets" }

// Register adds the tool's routes to its own mux.
func (t Tool) Register(mux *http.ServeMux) {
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

func viewOf(s Snippet) snippetView {
	return snippetView{ID: s.ID, Name: s.Name, Content: s.Content, CreatedAt: s.CreatedAt}
}

func summaryOf(s Snippet) snippetSummary {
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

func (t Tool) listSnippets(w http.ResponseWriter, r *http.Request) {
	all, err := t.repo.List(r.Context())
	if err != nil {
		serverError(w, r, "list snippets", err)
		return
	}
	out := make([]snippetSummary, 0, len(all))
	for _, s := range all {
		out = append(out, summaryOf(s))
	}
	httpx.WriteJSON(w, out)
}

func (t Tool) createSnippet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBytes)).Decode(&body); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			tooLargeError(w)
			return
		}
		http.Error(w, "expected JSON body", http.StatusBadRequest)
		return
	}
	if len(body.Content) > MaxContentBytes {
		tooLargeError(w)
		return
	}
	if strings.TrimSpace(body.Content) == "" {
		http.Error(w, "content is required", http.StatusBadRequest)
		return
	}
	s := Snippet{ID: newID(), Name: strings.TrimSpace(body.Name), Content: body.Content, CreatedAt: t.now()}
	if s.Name == "" {
		s.Name = randname.Name(rand.IntN)
	}
	if err := t.repo.Create(r.Context(), s); err != nil {
		serverError(w, r, "create snippet", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	httpx.WriteJSON(w, viewOf(s))
}

func (t Tool) getSnippet(w http.ResponseWriter, r *http.Request) {
	s, ok := t.findSnippet(w, r)
	if !ok {
		return
	}
	httpx.WriteJSON(w, viewOf(s))
}

func (t Tool) renameSnippet(w http.ResponseWriter, r *http.Request) {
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
	if err := t.repo.Rename(r.Context(), r.PathValue("id"), name); errors.Is(err, ErrSnippetNotFound) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		serverError(w, r, "rename snippet", err)
		return
	}
	s, ok := t.findSnippet(w, r)
	if !ok {
		return
	}
	httpx.WriteJSON(w, viewOf(s))
}

func (t Tool) rawSnippet(w http.ResponseWriter, r *http.Request) {
	s, ok := t.findSnippet(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write([]byte(s.Content))
}

func (t Tool) deleteSnippet(w http.ResponseWriter, r *http.Request) {
	err := t.repo.Delete(r.Context(), r.PathValue("id"))
	if errors.Is(err, ErrSnippetNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		serverError(w, r, "delete snippet", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (t Tool) findSnippet(w http.ResponseWriter, r *http.Request) (Snippet, bool) {
	s, err := t.repo.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, ErrSnippetNotFound) {
		http.NotFound(w, r)
		return Snippet{}, false
	}
	if err != nil {
		serverError(w, r, "get snippet", err)
		return Snippet{}, false
	}
	return s, true
}

func tooLargeError(w http.ResponseWriter) {
	http.Error(w, fmt.Sprintf("content exceeds %d bytes", MaxContentBytes), http.StatusRequestEntityTooLarge)
}

func serverError(w http.ResponseWriter, r *http.Request, op string, err error) {
	slog.ErrorContext(r.Context(), op, "error", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}

func newID() string {
	var b [12]byte
	_, _ = cryptorand.Read(b[:])
	return hex.EncodeToString(b[:])
}
