package server

import (
	"encoding/json"
	"net/http"
)

func registerHealth(mux *http.ServeMux, version string) {
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "version": version})
	})
}
