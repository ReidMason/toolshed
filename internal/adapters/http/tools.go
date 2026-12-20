package server

import (
	"net/http"

	ingesterhttp "github.com/ReidMason/toolshed/internal/adapters/http/cameraingester"
	"github.com/ReidMason/toolshed/internal/adapters/http/httpx"
	"github.com/ReidMason/toolshed/internal/tools/cameraingester"
	"github.com/ReidMason/toolshed/internal/tools/files"
	"github.com/ReidMason/toolshed/internal/tools/snippets"
)

// Tool is a backend tool mounted under /api/<ID> on its own mux.
type Tool interface {
	ID() string
	Register(mux *http.ServeMux)
}

// DefaultTools returns the backend tools shipped with the application.
// A nil repository or store falls back to in-memory storage.
func DefaultTools(repo files.Repository, store files.ObjectStore, snippetRepo snippets.Repository, importRepo cameraingester.Repository, mediaDir cameraingester.MediaDirectory) []Tool {
	if repo == nil {
		repo = files.NewMemoryRepository()
	}
	if store == nil {
		store = files.NewMemoryStore()
	}
	if snippetRepo == nil {
		snippetRepo = snippets.NewMemoryRepository()
	}
	if importRepo == nil {
		importRepo = cameraingester.NewMemoryRepository()
	}
	if mediaDir == nil {
		mediaDir = cameraingester.NewMemoryDirectory()
	}
	return []Tool{
		NewFilesTool(store, repo),
		NewSnippetsTool(snippets.NewService(snippetRepo)),
		ingesterhttp.New(mediaDir, importRepo),
	}
}

func mountTools(mux *http.ServeMux, tools []Tool) {
	for _, t := range tools {
		sub := http.NewServeMux()
		t.Register(sub)
		prefix := "/api/" + t.ID()
		mux.Handle(prefix+"/", http.StripPrefix(prefix, sub))
	}
}

func registerToolList(mux *http.ServeMux, tools []Tool) {
	ids := make([]string, 0, len(tools))
	for _, t := range tools {
		ids = append(ids, t.ID())
	}
	mux.HandleFunc("GET /api/tools", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, map[string][]string{"tools": ids})
	})
}
