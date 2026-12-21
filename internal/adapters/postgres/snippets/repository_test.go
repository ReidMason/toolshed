package snippets_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	snippetspg "github.com/ReidMason/toolshed/internal/adapters/postgres/snippets"
	"github.com/ReidMason/toolshed/internal/tools/snippets"
)

func openRepo(t *testing.T) *snippetspg.Repository {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	repo, err := snippetspg.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "TRUNCATE snippets_snippets"); err != nil {
		t.Fatal(err)
	}
	return repo
}

func TestCreatedSnippetIsReturnedByGet(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	want := snippets.Snippet{
		ID:        "s1",
		Name:      "brave-otter",
		Content:   "  line one\n\tline two\n",
		CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}
	if err := repo.Create(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(ctx, "s1")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != want.ID || got.Name != want.Name || got.Content != want.Content || !got.CreatedAt.Equal(want.CreatedAt) {
		t.Fatalf("snippet = %+v, want %+v", got, want)
	}
}

func TestGetUnknownSnippetIsNotFound(t *testing.T) {
	repo := openRepo(t)
	if _, err := repo.Get(context.Background(), "missing"); !errors.Is(err, snippets.ErrSnippetNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestListReturnsSnippetsNewestFirst(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for i, id := range []string{"old", "mid", "new"} {
		s := snippets.Snippet{ID: id, Name: id, Content: "c", CreatedAt: base.Add(time.Duration(i) * time.Minute)}
		if err := repo.Create(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].ID != "new" || got[1].ID != "mid" || got[2].ID != "old" {
		t.Fatalf("list = %+v", got)
	}
}

func TestDeleteRemovesOnlyThatSnippet(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	for _, id := range []string{"a", "b"} {
		if err := repo.Create(ctx, snippets.Snippet{ID: id, Name: id, Content: "c", CreatedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Delete(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(ctx, "a"); !errors.Is(err, snippets.ErrSnippetNotFound) {
		t.Fatalf("err = %v", err)
	}
	if _, err := repo.Get(ctx, "b"); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteUnknownSnippetIsNotFound(t *testing.T) {
	repo := openRepo(t)
	if err := repo.Delete(context.Background(), "missing"); !errors.Is(err, snippets.ErrSnippetNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestRenameChangesOnlyTheName(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	want := snippets.Snippet{ID: "s1", Name: "old", Content: "text", CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	if err := repo.Create(ctx, want); err != nil {
		t.Fatal(err)
	}
	if err := repo.Rename(ctx, "s1", "renamed"); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(ctx, "s1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "renamed" || got.Content != want.Content || !got.CreatedAt.Equal(want.CreatedAt) {
		t.Fatalf("snippet = %+v", got)
	}
}

func TestRenameUnknownIDReturnsErrSnippetNotFound(t *testing.T) {
	repo := openRepo(t)
	if err := repo.Rename(context.Background(), "missing", "x"); !errors.Is(err, snippets.ErrSnippetNotFound) {
		t.Fatalf("err = %v", err)
	}
}
