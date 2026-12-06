package files

import (
	"encoding/json"
	"net/http"
)

// Tool is the Files backend tool, currently a stub.
type Tool struct{}

// ID is the URL segment the tool is mounted under.
func (Tool) ID() string { return "files" }

// Register adds the tool's routes to its own mux.
func (Tool) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "stub"})
	})
}
