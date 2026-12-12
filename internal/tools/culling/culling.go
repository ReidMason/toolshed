// Package culling is the Culling backend tool: it groups camera bursts and lets the user pick keepers.
package culling

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/ReidMason/toolshed/internal/httpx"
)

// Tool is the Culling backend tool.
type Tool struct {
	root string
}

// New prepares the Culling subdirectories under dataDir and builds the tool.
func New(dataDir string) (Tool, error) {
	root := filepath.Join(dataDir, "culling")
	for _, sub := range []string{"incoming", "selected", "cache"} {
		if err := os.MkdirAll(filepath.Join(root, sub), 0o755); err != nil {
			return Tool{}, fmt.Errorf("create culling directory: %w", err)
		}
	}
	return Tool{root: root}, nil
}

// ID is the URL segment the tool is mounted under.
func (Tool) ID() string { return "culling" }

// Register adds the tool's routes to its own mux.
func (Tool) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /clusters", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, map[string]any{"clusters": []any{}})
	})
}
