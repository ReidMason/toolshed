package files

import (
	"net/http"

	"github.com/ReidMason/toolshed/internal/httpx"
)

// Tool is the Files backend tool, currently a stub.
type Tool struct{}

// ID is the URL segment the tool is mounted under.
func (Tool) ID() string { return "files" }

// Register adds the tool's routes to its own mux.
func (Tool) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, map[string]string{"status": "stub"})
	})
}
