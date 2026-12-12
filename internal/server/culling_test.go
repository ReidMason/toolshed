package server_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ReidMason/toolshed/internal/tools/culling"
	"github.com/ReidMason/toolshed/internal/tools/snippets"
)

func mountedTools(t *testing.T, body string) []string {
	t.Helper()
	var listed struct {
		Tools []string `json:"tools"`
	}
	if err := json.Unmarshal([]byte(body), &listed); err != nil {
		t.Fatal(err)
	}
	return listed.Tools
}

func TestCullingIsOfferedWhenTheDataDirectoryIsConfigured(t *testing.T) {
	tool, err := culling.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	srv := newTestServer(t, testAssets, snippets.New(snippets.NewMemoryRepository()), tool)

	_, body := get(t, srv, "/api/tools")
	if tools := mountedTools(t, body); !slices.Contains(tools, "culling") || !slices.Contains(tools, "snippets") {
		t.Fatalf("tools = %v", tools)
	}
	resp, body := get(t, srv, "/api/culling/clusters")
	if resp.StatusCode != http.StatusOK || body != "{\"clusters\":[]}\n" {
		t.Fatalf("status = %d body = %q", resp.StatusCode, body)
	}
}

func TestCullingIsNotOfferedWithoutADataDirectory(t *testing.T) {
	srv := newTestServer(t, testAssets, snippets.New(snippets.NewMemoryRepository()))

	_, body := get(t, srv, "/api/tools")
	if tools := mountedTools(t, body); slices.Contains(tools, "culling") {
		t.Fatalf("tools = %v", tools)
	}
	if resp, _ := get(t, srv, "/api/culling/clusters"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestCullingCreatesItsSubdirectoriesUnderTheDataDirectory(t *testing.T) {
	dir := t.TempDir()
	if _, err := culling.New(dir); err != nil {
		t.Fatal(err)
	}
	for _, sub := range []string{"incoming", "selected", "cache"} {
		if info, err := os.Stat(filepath.Join(dir, "culling", sub)); err != nil || !info.IsDir() {
			t.Errorf("culling/%s missing: %v", sub, err)
		}
	}
}
