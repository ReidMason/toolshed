package server_test

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	postgres "github.com/ReidMason/toolshed/internal/adapters/postgres/culling"
)

func postgresRepo(t *testing.T) *postgres.Repository {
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

func TestReviewedStateLivesInPostgresAcrossRenumberingAndNewPhotos(t *testing.T) {
	vol := newFakeVolume()
	vol.add("b.ARW", "2024-05-01T12:00:00Z")
	vol.add("c.ARW", "2024-05-01T12:00:01Z")
	repo := postgresRepo(t)
	srv := cullingServerWithRepo(t, vol, repo)
	scan(t, srv)
	markReviewed(t, srv, 1)

	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	scan(t, srv)
	got := bursts(t, srv)
	if len(got) != 2 || got[0].Reviewed || !got[1].Reviewed {
		t.Fatalf("after renumbering: %+v", got)
	}

	vol.add("d.ARW", "2024-05-01T12:00:02Z")
	scan(t, srv)
	if got := bursts(t, srv); got[1].Reviewed {
		t.Fatalf("after new photo: %+v", got)
	}
}
