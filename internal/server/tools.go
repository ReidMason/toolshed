package server

import (
	"net/http"

	"github.com/ReidMason/toolshed/internal/tools/files"
)

// Tool is a backend tool mounted under /api/<ID> on its own mux.
type Tool interface {
	ID() string
	Register(mux *http.ServeMux)
}

// DefaultTools returns the backend tools shipped with the application.
func DefaultTools() []Tool {
	return []Tool{
		files.New(files.NewMemoryStore(), files.NewMemoryRepository()),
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
