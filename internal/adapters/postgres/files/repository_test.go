package files_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	filespg "github.com/ReidMason/toolshed/internal/adapters/postgres/files"
	"github.com/ReidMason/toolshed/internal/tools/files"
)

func openRepo(t *testing.T) *filespg.Repository {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	repo, err := filespg.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "TRUNCATE files_bundles CASCADE"); err != nil {
		t.Fatal(err)
	}
	return repo
}

func bundle(id, name string, at time.Time, paths ...string) files.Bundle {
	b := files.Bundle{ID: id, Name: name, CreatedAt: at}
	for i, p := range paths {
		b.Files = append(b.Files, files.File{Path: p, Size: int64(10 * (i + 1)), Key: id + "/" + p})
	}
	return b
}

func TestCreatedBundleIsListedWithItsFilesInOrder(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	want := bundle("b1", "brave-otter", at, "z.txt", "dir/a.txt", "m.txt")

	if err := repo.Create(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d bundles", len(got))
	}
	g := got[0]
	if g.ID != "b1" || g.Name != "brave-otter" || !g.CreatedAt.Equal(at) {
		t.Fatalf("bundle = %+v", g)
	}
	if len(g.Files) != 3 {
		t.Fatalf("files = %+v", g.Files)
	}
	for i, f := range want.Files {
		if g.Files[i] != f {
			t.Fatalf("file %d = %+v, want %+v", i, g.Files[i], f)
		}
	}
}

func TestListIsNewestFirst(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, id := range []string{"old", "new", "mid"} {
		at := base.Add(time.Duration([]int{0, 2, 1}[i]) * time.Hour)
		if err := repo.Create(ctx, bundle(id, id, at, "f")); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, b := range got {
		ids = append(ids, b.ID)
	}
	if len(ids) != 3 || ids[0] != "new" || ids[1] != "mid" || ids[2] != "old" {
		t.Fatalf("order = %v", ids)
	}
}

func TestOpenIsIdempotent(t *testing.T) {
	repo := openRepo(t)
	again, err := filespg.Open(context.Background(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	again.Close()
	_ = repo
}

func TestBundlesWithSameNameAreAllowed(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	at := time.Now()
	if err := repo.Create(ctx, bundle("a", "same", at, "f")); err != nil {
		t.Fatal(err)
	}
	if err := repo.Create(ctx, bundle("b", "same", at, "f")); err != nil {
		t.Fatal(err)
	}
}

func TestDuplicateIDLeavesNoPartialBundle(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	at := time.Now()
	if err := repo.Create(ctx, bundle("a", "one", at, "f")); err != nil {
		t.Fatal(err)
	}
	if err := repo.Create(ctx, bundle("a", "two", at, "g")); err == nil {
		t.Fatal("expected error on duplicate id")
	}
	got, _ := repo.List(ctx)
	if len(got) != 1 || len(got[0].Files) != 1 || got[0].Files[0].Path != "f" {
		t.Fatalf("got %+v", got)
	}
}

func TestGetReturnsBundleWithFilesInOrder(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	want := bundle("b1", "brave-otter", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), "z.txt", "dir/a.txt", "m.txt")
	if err := repo.Create(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(ctx, "b1")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "b1" || got.Name != "brave-otter" || !got.CreatedAt.Equal(want.CreatedAt) || len(got.Files) != 3 {
		t.Fatalf("bundle = %+v", got)
	}
	for i, f := range want.Files {
		if got.Files[i] != f {
			t.Fatalf("file %d = %+v, want %+v", i, got.Files[i], f)
		}
	}
}

func TestGetUnknownIDReturnsErrBundleNotFound(t *testing.T) {
	repo := openRepo(t)
	if _, err := repo.Get(context.Background(), "missing"); !errors.Is(err, files.ErrBundleNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestRenameChangesOnlyTheName(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	want := bundle("b1", "brave-otter", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), "a.txt", "b.txt")
	if err := repo.Create(ctx, want); err != nil {
		t.Fatal(err)
	}
	if err := repo.Rename(ctx, "b1", "renamed"); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(ctx, "b1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "renamed" || len(got.Files) != 2 || !got.CreatedAt.Equal(want.CreatedAt) {
		t.Fatalf("bundle = %+v", got)
	}
}

func TestRenameUnknownIDReturnsErrBundleNotFound(t *testing.T) {
	repo := openRepo(t)
	if err := repo.Rename(context.Background(), "missing", "x"); !errors.Is(err, files.ErrBundleNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestDeleteRemovesBundleAndItsFiles(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	if err := repo.Create(ctx, bundle("b1", "one", time.Now(), "a.txt")); err != nil {
		t.Fatal(err)
	}
	if err := repo.Create(ctx, bundle("b2", "two", time.Now(), "a.txt")); err != nil {
		t.Fatal(err)
	}
	if err := repo.Delete(ctx, "b1"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(ctx, "b1"); !errors.Is(err, files.ErrBundleNotFound) {
		t.Fatalf("err = %v", err)
	}
	got, err := repo.Get(ctx, "b2")
	if err != nil || len(got.Files) != 1 {
		t.Fatalf("b2 = %+v, err = %v", got, err)
	}
}

func TestDeleteUnknownIDReturnsErrBundleNotFound(t *testing.T) {
	repo := openRepo(t)
	if err := repo.Delete(context.Background(), "missing"); !errors.Is(err, files.ErrBundleNotFound) {
		t.Fatalf("err = %v", err)
	}
}
