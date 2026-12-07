package snippets

import (
	cryptorand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"

	"github.com/ReidMason/toolshed/internal/httpx"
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
	mux.HandleFunc("GET /snippets/{id}", t.getSnippet)
	mux.HandleFunc("GET /snippets/{id}/raw", t.rawSnippet)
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

func (t Tool) createSnippet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBytes)).Decode(&body); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "content too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "expected JSON body", http.StatusBadRequest)
		return
	}
	if len(body.Content) > MaxContentBytes {
		http.Error(w, "content too large", http.StatusRequestEntityTooLarge)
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

func (t Tool) rawSnippet(w http.ResponseWriter, r *http.Request) {
	s, ok := t.findSnippet(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(s.Content))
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

func serverError(w http.ResponseWriter, r *http.Request, op string, err error) {
	slog.ErrorContext(r.Context(), op, "error", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}

func newID() string {
	var b [12]byte
	_, _ = cryptorand.Read(b[:])
	return hex.EncodeToString(b[:])
}
