package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func send(t *testing.T, srv *httptest.Server, method, path, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	return resp
}

func TestRenameChangesNameOnly(t *testing.T) {
	srv, store := newFilesServer(t)
	_, created := saveBundle(t, srv, "old", upload{"dir/a.txt", "hello"})

	resp := send(t, srv, http.MethodPatch, "/api/files/bundles/"+created.ID, `{"name":"  new name "}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}

	_, body := get(t, srv, "/api/files/bundles/"+created.ID)
	var got bundleDetailJSON
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "new name" || got.CreatedAt != created.CreatedAt || got.TotalSize != 5 ||
		len(got.Files) != 1 || got.Files[0].Path != "dir/a.txt" {
		t.Fatalf("bundle = %+v", got)
	}
	if store.Count() != 1 {
		t.Fatalf("objects = %d", store.Count())
	}
}

func TestRenameToBlankIsRejected(t *testing.T) {
	srv, _ := newFilesServer(t)
	_, created := saveBundle(t, srv, "old", upload{"a.txt", "hello"})
	resp := send(t, srv, http.MethodPatch, "/api/files/bundles/"+created.ID, `{"name":"   "}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if got := listBundles(t, srv); got[0].Name != "old" {
		t.Fatalf("name = %q", got[0].Name)
	}
}

func TestRenameUnknownBundleIs404(t *testing.T) {
	srv, _ := newFilesServer(t)
	resp := send(t, srv, http.MethodPatch, "/api/files/bundles/nope", `{"name":"x"}`)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestDeleteRemovesBundleAndFreesStorage(t *testing.T) {
	srv, store := newFilesServer(t)
	_, keep := saveBundle(t, srv, "keep", upload{"k.txt", "kept"})
	_, doomed := saveBundle(t, srv, "doomed", upload{"a.txt", "hello"}, upload{"d/b.txt", "world"})

	resp := send(t, srv, http.MethodDelete, "/api/files/bundles/"+doomed.ID, "")
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d", resp.StatusCode)
	}

	if r, _ := get(t, srv, "/api/files/bundles/"+doomed.ID); r.StatusCode != http.StatusNotFound {
		t.Fatalf("get status = %d", r.StatusCode)
	}
	if got := listBundles(t, srv); len(got) != 1 || got[0].ID != keep.ID {
		t.Fatalf("list = %+v", got)
	}
	if store.Count() != 1 || store.TotalBytes() != 4 {
		t.Fatalf("count = %d, bytes = %d", store.Count(), store.TotalBytes())
	}
}

func TestDeleteUnknownBundleIs404(t *testing.T) {
	srv, _ := newFilesServer(t)
	resp := send(t, srv, http.MethodDelete, "/api/files/bundles/nope", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}
