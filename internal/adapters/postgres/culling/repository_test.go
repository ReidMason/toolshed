package postgres_test

import (
	"context"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	postgres "github.com/ReidMason/toolshed/internal/adapters/postgres/culling"
	"github.com/ReidMason/toolshed/internal/tools/culling"
)

func openRepo(t *testing.T) *postgres.Repository {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	repo, err := postgres.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "TRUNCATE culling_photos"); err != nil {
		t.Fatal(err)
	}
	return repo
}

func samePhoto(a, b culling.Photo) bool {
	return a.Path == b.Path && a.Companion == b.Companion && a.Size == b.Size &&
		a.ModTime.Equal(b.ModTime) && a.CompanionModTime.Equal(b.CompanionModTime) && a.CompanionSize == b.CompanionSize &&
		a.CapturedAt.Equal(b.CapturedAt) && a.Picked == b.Picked && a.Reviewed == b.Reviewed &&
		slices.Equal(a.Picks, b.Picks)
}

func TestSavedPhotoIsListedWithEveryField(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	want := culling.Photo{
		Path:             "trip/a.ARW",
		Companion:        "trip/a.JPG",
		Size:             123456789012,
		ModTime:          time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		CompanionModTime: time.Date(2026, 1, 2, 3, 4, 6, 0, time.UTC),
		CompanionSize:    4321,
		CapturedAt:       time.Date(2026, 1, 2, 3, 4, 4, 0, time.UTC),
		Picks:            []string{"2026-01/a.ARW", "2026-01/a.JPG"},
		Picked:           true,
		Reviewed:         true,
	}
	if err := repo.Save(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !samePhoto(got[0], want) {
		t.Fatalf("list = %+v, want %+v", got, want)
	}
}

func TestPhotoWithoutOptionalFieldsRoundTrips(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	want := culling.Photo{Path: "b.JPG", Size: 5, ModTime: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	if err := repo.Save(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !samePhoto(got[0], want) {
		t.Fatalf("list = %+v, want %+v", got, want)
	}
	if len(got[0].Picks) != 0 || !got[0].CapturedAt.IsZero() || !got[0].CompanionModTime.IsZero() {
		t.Fatalf("zero values not preserved: %+v", got[0])
	}
}

func TestSaveReplacesThePhotoAtThatPath(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	p := culling.Photo{Path: "a.JPG", Size: 1}
	if err := repo.Save(ctx, p); err != nil {
		t.Fatal(err)
	}
	p.Picked, p.Reviewed, p.Picks = true, true, []string{"x/a.JPG"}
	if err := repo.Save(ctx, p); err != nil {
		t.Fatal(err)
	}
	got, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !samePhoto(got[0], p) {
		t.Fatalf("list = %+v, want %+v", got, p)
	}
}

func TestListIsOrderedByPath(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	for _, path := range []string{"c.JPG", "a.JPG", "b.JPG"} {
		if err := repo.Save(ctx, culling.Photo{Path: path}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].Path != "a.JPG" || got[1].Path != "b.JPG" || got[2].Path != "c.JPG" {
		t.Fatalf("list = %+v", got)
	}
}

func TestDeleteRemovesOnlyThosePaths(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	for _, path := range []string{"a.JPG", "b.JPG", "c.JPG"} {
		if err := repo.Save(ctx, culling.Photo{Path: path}); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Delete(ctx, []string{"a.JPG", "c.JPG", "missing.JPG"}); err != nil {
		t.Fatal(err)
	}
	got, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Path != "b.JPG" {
		t.Fatalf("list = %+v", got)
	}
}

func TestStateSurvivesReopeningTheRepository(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	want := culling.Photo{Path: "a.JPG", Picked: true, Reviewed: true, Picks: []string{"s/a.JPG"}}
	if err := repo.Save(ctx, want); err != nil {
		t.Fatal(err)
	}
	again, err := postgres.Open(ctx, os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	got, err := again.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !samePhoto(got[0], want) {
		t.Fatalf("list = %+v, want %+v", got, want)
	}
}

func TestReviewedMarkIsStoredPerPhoto(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	marked := culling.Photo{Path: "a.JPG", Size: 1, Reviewed: true}
	plain := culling.Photo{Path: "b.JPG", Size: 1}
	for _, p := range []culling.Photo{marked, plain} {
		if err := repo.Save(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || !got[0].Reviewed || got[1].Reviewed {
		t.Fatalf("reviewed marks = %+v, want only a.JPG marked", got)
	}
}

func TestGetReturnsOnlyThePhotoAtThePath(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	want := culling.Photo{Path: "trip/a.ARW", Size: 1, ModTime: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), Picks: []string{}}
	for _, p := range []culling.Photo{want, {Path: "trip/b.ARW", ModTime: want.ModTime, Picks: []string{}}} {
		if err := repo.Save(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	got, ok, err := repo.Get(ctx, "trip/a.ARW")
	if err != nil || !ok || !samePhoto(got, want) {
		t.Fatalf("get = %+v, %v, %v", got, ok, err)
	}
	if _, ok, err := repo.Get(ctx, "trip/missing.ARW"); err != nil || ok {
		t.Fatalf("get missing = %v, %v", ok, err)
	}
}
