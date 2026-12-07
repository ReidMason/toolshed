package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ReidMason/toolshed/internal/tools/snippets"
)

type snippetJSON struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Content string `json:"content"`
}

func newSnippetsServer(t *testing.T) *httptest.Server {
	t.Helper()
	return newTestServer(t, testAssets, snippets.New(snippets.NewMemoryRepository()))
}

func saveSnippet(t *testing.T, srv *httptest.Server, name, content string) (*http.Response, snippetJSON) {
	t.Helper()
	payload, err := json.Marshal(map[string]string{"name": name, "content": content})
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Post(srv.URL+"/api/snippets/snippets", "application/json", strings.NewReader(string(payload)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var s snippetJSON
	_ = json.NewDecoder(resp.Body).Decode(&s)
	return resp, s
}

func TestSavedSnippetCanBeViewed(t *testing.T) {
	srv := newSnippetsServer(t)
	resp, created := saveSnippet(t, srv, "deploy cmd", "  kubectl get pods\n\tdone\n")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	resp, body := get(t, srv, "/api/snippets/snippets/"+created.ID)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var got snippetJSON
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID == "" || got.Name != "deploy cmd" || got.Content != "  kubectl get pods\n\tdone\n" {
		t.Fatalf("snippet = %+v", got)
	}
}

func TestRawReturnsExactContentAsPlainText(t *testing.T) {
	srv := newSnippetsServer(t)
	_, created := saveSnippet(t, srv, "n", "  line1\n<b>line2</b>\n")
	resp, body := get(t, srv, "/api/snippets/snippets/"+created.ID+"/raw")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("content-type = %q", ct)
	}
	if body != "  line1\n<b>line2</b>\n" {
		t.Fatalf("body = %q", body)
	}
}

func TestEmptyOrWhitespaceContentIsRejected(t *testing.T) {
	srv := newSnippetsServer(t)
	for _, content := range []string{"", " \n\t "} {
		if resp, _ := saveSnippet(t, srv, "n", content); resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("content %q: status = %d", content, resp.StatusCode)
		}
	}
}

func TestContentOverOneMegabyteIsRejected(t *testing.T) {
	srv := newSnippetsServer(t)
	if resp, _ := saveSnippet(t, srv, "n", strings.Repeat("a", 1<<20)); resp.StatusCode != http.StatusCreated {
		t.Fatalf("exactly 1 MB: status = %d", resp.StatusCode)
	}
	if resp, _ := saveSnippet(t, srv, "n", strings.Repeat("a", 1<<20+1)); resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("over 1 MB: status = %d", resp.StatusCode)
	}
}

func TestUnknownSnippetIsNotFound(t *testing.T) {
	srv := newSnippetsServer(t)
	for _, path := range []string{"/api/snippets/snippets/nope", "/api/snippets/snippets/nope/raw"} {
		if resp, _ := get(t, srv, path); resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s: status = %d", path, resp.StatusCode)
		}
	}
}

func TestBlankNameGetsRandomName(t *testing.T) {
	srv := newSnippetsServer(t)
	_, created := saveSnippet(t, srv, "  ", "x")
	if created.Name == "" {
		t.Fatal("name is empty")
	}
}
