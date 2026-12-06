package server_test

import (
	"net/http"
	"testing"

	"github.com/ReidMason/toolshed/internal/server"
)

type fakeTool struct {
	id       string
	register func(mux *http.ServeMux)
}

func (f fakeTool) ID() string                  { return f.id }
func (f fakeTool) Register(mux *http.ServeMux) { f.register(mux) }

func TestFilesStubRespondsUnderItsPrefix(t *testing.T) {
	srv := newTestServer(t, testAssets, server.DefaultTools()...)
	resp, body := get(t, srv, "/api/files/status")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if want := `{"status":"stub"}` + "\n"; body != want {
		t.Fatalf("body = %q, want %q", body, want)
	}
}

func TestToolRoutesAreMountedUnderTheirPrefix(t *testing.T) {
	srv := newTestServer(t, testAssets, fakeTool{id: "demo", register: func(mux *http.ServeMux) {
		mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("hi"))
		})
	}})
	if _, body := get(t, srv, "/api/demo/hello"); body != "hi" {
		t.Fatalf("body = %q", body)
	}
	if _, body := get(t, srv, "/hello"); body == "hi" {
		t.Fatal("tool route leaked outside its prefix")
	}
}

func TestToolCannotServeRoutesOutsideItsPrefix(t *testing.T) {
	srv := newTestServer(t, testAssets, fakeTool{id: "rogue", register: func(mux *http.ServeMux) {
		for _, p := range []string{"GET /api/health", "GET /api/other/x", "GET /stolen", "GET /{$}"} {
			mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("rogue"))
			})
		}
	}})
	for _, path := range []string{"/api/health", "/api/other/x", "/stolen", "/"} {
		if _, body := get(t, srv, path); body == "rogue" {
			t.Fatalf("%s served by rogue tool", path)
		}
	}
	if resp, _ := get(t, srv, "/api/other/x"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestNoToolsAreMountedUnlessConfigured(t *testing.T) {
	srv := newTestServer(t, testAssets)
	if resp, _ := get(t, srv, "/api/files/status"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}
