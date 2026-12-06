package server_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/ReidMason/toolshed/internal/server"
)

func newTestServer(t *testing.T, assets fstest.MapFS) *httptest.Server {
	t.Helper()
	handler, cleanup, err := server.New(context.Background(), server.Config{
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		Assets:  assets,
		Version: "1.2.3",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

func get(t *testing.T, srv *httptest.Server, path string, headers ...string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, srv.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, string(body)
}

func newTestServerWithTools(t *testing.T, tools ...server.Tool) *httptest.Server {
	t.Helper()
	handler, cleanup, err := server.New(context.Background(), server.Config{
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		Assets:  testAssets,
		Version: "1.2.3",
		Tools:   tools,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}
