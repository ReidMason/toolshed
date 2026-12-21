package server

import (
	"net/http"

	"github.com/ReidMason/toolshed/internal/adapters/http/httpx"
)

func registerHealth(mux *http.ServeMux, version string) {
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, map[string]string{"status": "ok", "version": version})
	})
}
