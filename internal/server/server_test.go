package server_test

import (
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
)

var testAssets = fstest.MapFS{
	"index.html":        {Data: []byte("<html>app</html>")},
	"assets/app-abc.js": {Data: []byte("console.log(1)")},
	"favicon.svg":       {Data: []byte("<svg/>")},
}

func TestHealthReportsStatusAndVersion(t *testing.T) {
	srv := newTestServer(t, testAssets)
	resp, body := get(t, srv, "/api/health")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if want := `{"status":"ok","version":"1.2.3"}` + "\n"; body != want {
		t.Fatalf("body = %q, want %q", body, want)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content type = %q", ct)
	}
}

func TestServesIndexAtRootWithRevalidation(t *testing.T) {
	srv := newTestServer(t, testAssets)
	resp, body := get(t, srv, "/")
	if resp.StatusCode != http.StatusOK || body != "<html>app</html>" {
		t.Fatalf("status = %d, body = %q", resp.StatusCode, body)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("cache-control = %q", cc)
	}
	if resp.Header.Get("ETag") == "" {
		t.Fatal("missing ETag")
	}
}

func TestUnknownPageFallsBackToIndex(t *testing.T) {
	srv := newTestServer(t, testAssets)
	resp, body := get(t, srv, "/tools/percentage")
	if resp.StatusCode != http.StatusOK || body != "<html>app</html>" {
		t.Fatalf("status = %d, body = %q", resp.StatusCode, body)
	}
}

func TestNonHashedFileIsServedWithRevalidation(t *testing.T) {
	srv := newTestServer(t, testAssets)
	resp, body := get(t, srv, "/favicon.svg")
	if body != "<svg/>" || resp.Header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("body = %q, cache-control = %q", body, resp.Header.Get("Cache-Control"))
	}
}

func TestMatchingETagReturnsNotModified(t *testing.T) {
	srv := newTestServer(t, testAssets)
	first, _ := get(t, srv, "/")
	resp, _ := get(t, srv, "/", "If-None-Match", first.Header.Get("ETag"))
	if resp.StatusCode != http.StatusNotModified {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestHashedAssetsAreImmutable(t *testing.T) {
	srv := newTestServer(t, testAssets)
	resp, body := get(t, srv, "/assets/app-abc.js")
	if body != "console.log(1)" {
		t.Fatalf("body = %q", body)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "public, max-age=31536000, immutable" {
		t.Fatalf("cache-control = %q", cc)
	}
}

func TestMissingHashedAssetIsNotFound(t *testing.T) {
	srv := newTestServer(t, testAssets)
	resp, _ := get(t, srv, "/assets/missing.js")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if cc := resp.Header.Get("Cache-Control"); strings.Contains(cc, "immutable") {
		t.Fatalf("cache-control = %q", cc)
	}
}

func TestUnknownAPIPathIsNotFound(t *testing.T) {
	srv := newTestServer(t, testAssets)
	for _, path := range []string{"/api", "/api/nope", "/api/health/extra"} {
		resp, body := get(t, srv, path)
		if resp.StatusCode != http.StatusNotFound || body == "<html>app</html>" {
			t.Fatalf("%s: status = %d, body = %q", path, resp.StatusCode, body)
		}
	}
}
