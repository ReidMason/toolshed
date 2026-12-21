package server_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	server "github.com/ReidMason/toolshed/internal/adapters/http"
	"github.com/ReidMason/toolshed/internal/tools/snippets"
)

type snippetJSON struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Content string `json:"content"`
}

func newSnippetsServer(t *testing.T) *httptest.Server {
	t.Helper()
	return newTestServer(t, testAssets, server.NewSnippetsTool(snippets.NewService(snippets.NewMemoryRepository())))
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
	if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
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
	payload := `{"name":"n","content":"` + strings.Repeat("a", 1<<20+1) + `"}`
	resp, err := srv.Client().Post(srv.URL+"/api/snippets/snippets", "application/json", strings.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("over 1 MB: status = %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if want := strconv.Itoa(snippets.MaxContentBytes); !strings.Contains(string(body), want) {
		t.Fatalf("body %q does not mention limit %s", body, want)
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

type snippetSummaryJSON struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Preview   string  `json:"preview"`
	CreatedAt string  `json:"createdAt"`
	Content   *string `json:"content"`
}

func listSnippets(t *testing.T, srv *httptest.Server) (string, []snippetSummaryJSON) {
	t.Helper()
	resp, body := get(t, srv, "/api/snippets/snippets")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var list []snippetSummaryJSON
	if err := json.Unmarshal([]byte(body), &list); err != nil {
		t.Fatal(err)
	}
	return body, list
}

func TestSnippetsAreListedNewestFirst(t *testing.T) {
	srv := newSnippetsServer(t)
	for _, name := range []string{"first", "second", "third"} {
		saveSnippet(t, srv, name, "text")
	}
	_, list := listSnippets(t, srv)
	if len(list) != 3 || list[0].Name != "third" || list[1].Name != "second" || list[2].Name != "first" {
		t.Fatalf("list = %+v", list)
	}
	if list[0].ID == "" || list[0].CreatedAt == "" {
		t.Fatalf("missing id or createdAt: %+v", list[0])
	}
}

func TestListIsEmptyArrayWithNoSnippets(t *testing.T) {
	srv := newSnippetsServer(t)
	body, _ := listSnippets(t, srv)
	if strings.TrimSpace(body) != "[]" {
		t.Fatalf("body = %q", body)
	}
}

func TestListShowsOneLinePreviewWithoutFullContent(t *testing.T) {
	srv := newSnippetsServer(t)
	saveSnippet(t, srv, "multi", "\n\n  first line\nsecond line\n")
	saveSnippet(t, srv, "long", strings.Repeat("x", 500))
	body, list := listSnippets(t, srv)
	if list[1].Preview != "first line" {
		t.Fatalf("multi-line preview = %q", list[1].Preview)
	}
	if n := len([]rune(list[0].Preview)); n == 0 || n > 120 || strings.Contains(list[0].Preview, "\n") {
		t.Fatalf("long preview = %q", list[0].Preview)
	}
	if strings.Contains(body, strings.Repeat("x", 500)) || strings.Contains(body, `"content"`) {
		t.Fatalf("list leaks content: %s", body)
	}
}

func TestDeleteRemovesSnippetAndItsUrls(t *testing.T) {
	srv := newSnippetsServer(t)
	_, keep := saveSnippet(t, srv, "keep", "kept")
	_, doomed := saveSnippet(t, srv, "doomed", "gone")

	resp := send(t, srv, http.MethodDelete, "/api/snippets/snippets/"+doomed.ID, "")
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	for _, path := range []string{"/api/snippets/snippets/" + doomed.ID, "/api/snippets/snippets/" + doomed.ID + "/raw"} {
		if r, _ := get(t, srv, path); r.StatusCode != http.StatusNotFound {
			t.Fatalf("%s: status = %d", path, r.StatusCode)
		}
	}
	_, body := get(t, srv, "/api/snippets/snippets")
	if !strings.Contains(body, keep.ID) || strings.Contains(body, doomed.ID) {
		t.Fatalf("list = %s", body)
	}
}

func TestDeleteUnknownSnippetIs404(t *testing.T) {
	srv := newSnippetsServer(t)
	if resp := send(t, srv, http.MethodDelete, "/api/snippets/snippets/nope", ""); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestRenamingSnippetChangesNameOnly(t *testing.T) {
	srv := newSnippetsServer(t)
	_, created := saveSnippet(t, srv, "old", "  keep\tme\n")

	req, err := http.NewRequest(http.MethodPatch, srv.URL+"/api/snippets/snippets/"+created.ID, strings.NewReader(`{"name":"  new name "}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var returned snippetJSON
	if err := json.NewDecoder(resp.Body).Decode(&returned); err != nil {
		t.Fatal(err)
	}
	if returned.ID != created.ID || returned.Name != "new name" || returned.Content != "  keep\tme\n" {
		t.Fatalf("returned = %+v", returned)
	}

	_, body := get(t, srv, "/api/snippets/snippets/"+created.ID)
	var got snippetJSON
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "new name" || got.Content != "  keep\tme\n" {
		t.Fatalf("snippet = %+v", got)
	}
}

func TestRenamingSnippetToBlankIsRejected(t *testing.T) {
	srv := newSnippetsServer(t)
	_, created := saveSnippet(t, srv, "old", "text")
	resp := send(t, srv, http.MethodPatch, "/api/snippets/snippets/"+created.ID, `{"name":"   "}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if _, got := listSnippets(t, srv); got[0].Name != "old" {
		t.Fatalf("name = %q", got[0].Name)
	}
}

func TestRenameUnknownSnippetIs404(t *testing.T) {
	srv := newSnippetsServer(t)
	resp := send(t, srv, http.MethodPatch, "/api/snippets/snippets/nope", `{"name":"x"}`)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}
