package cameraingester_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	postgres "github.com/ReidMason/toolshed/internal/adapters/postgres/cameraingester"
	"github.com/ReidMason/toolshed/internal/tools/cameraingester"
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
	if _, err := pool.Exec(ctx, "TRUNCATE camera_ingester_imports, camera_ingester_cameras CASCADE"); err != nil {
		t.Fatal(err)
	}
	return repo
}

func newImport(id string, at time.Time) cameraingester.Import {
	return cameraingester.Import{ID: id, Name: id, Directory: "unlabelled/" + id, Status: cameraingester.StatusImporting, CreatedAt: at}
}

func TestImportRoundTripsWithMediaAndIgnoredFiles(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := repo.Create(ctx, newImport("i1", at)); err != nil {
		t.Fatal(err)
	}
	media := cameraingester.Media{Path: "DCIM/A.ARW", Type: "raw", Size: 5, Status: cameraingester.MediaFailed, Reason: "hash mismatch", ModifiedAt: 1700000000123, Hash: "abc"}
	if err := repo.RecordMedia(ctx, "i1", media); err != nil {
		t.Fatal(err)
	}
	media.Size = 7
	if err := repo.RecordMedia(ctx, "i1", media); err != nil {
		t.Fatal(err)
	}
	ignored := cameraingester.IgnoredFile{Path: "MISC/x.txt", Reason: "unsupported"}
	if err := repo.RecordIgnored(ctx, "i1", ignored); err != nil {
		t.Fatal(err)
	}
	skipped := cameraingester.SkippedFile{Path: "DCIM/B.ARW", Size: 9}
	if err := repo.RecordSkipped(ctx, "i1", skipped); err != nil {
		t.Fatal(err)
	}
	if err := repo.Complete(ctx, "i1"); err != nil {
		t.Fatal(err)
	}

	got, err := repo.Get(ctx, "i1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Directory != "unlabelled/i1" || got.Status != cameraingester.StatusComplete || !got.CreatedAt.Equal(at) {
		t.Fatalf("import = %+v", got)
	}
	if len(got.Media) != 1 || got.Media[0] != media || len(got.Ignored) != 1 || got.Ignored[0] != ignored || len(got.Skipped) != 1 || got.Skipped[0] != skipped {
		t.Fatalf("media = %+v, ignored = %+v", got.Media, got.Ignored)
	}
}

func TestListReturnsNewestFirstWithTheirMedia(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	_ = repo.Create(ctx, newImport("old", at))
	_ = repo.Create(ctx, newImport("new", at.Add(time.Hour)))
	_ = repo.RecordMedia(ctx, "old", cameraingester.Media{Path: "A.ARW", Type: "raw", Size: 1})

	list, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != "new" || list[1].ID != "old" || len(list[1].Media) != 1 || len(list[0].Media) != 0 {
		t.Fatalf("list = %+v", list)
	}
}

func TestUnknownImportIsNotFound(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	if _, err := repo.Get(ctx, "nope"); !errors.Is(err, cameraingester.ErrImportNotFound) {
		t.Fatalf("get err = %v", err)
	}
	if err := repo.Complete(ctx, "nope"); !errors.Is(err, cameraingester.ErrImportNotFound) {
		t.Fatalf("complete err = %v", err)
	}
	if err := repo.RecordMedia(ctx, "nope", cameraingester.Media{Path: "a", Type: "raw"}); !errors.Is(err, cameraingester.ErrImportNotFound) {
		t.Fatalf("record media err = %v", err)
	}
	if err := repo.RecordIgnored(ctx, "nope", cameraingester.IgnoredFile{Path: "a", Reason: "x"}); !errors.Is(err, cameraingester.ErrImportNotFound) {
		t.Fatalf("record ignored err = %v", err)
	}
}

func TestCamerasRoundTripAndLearnSerialsAndLayoutsOnce(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	if err := repo.CreateCamera(ctx, cameraingester.Camera{ID: "c1", Name: "A7 IV", Directory: "a7-iv"}); err != nil {
		t.Fatal(err)
	}
	_ = repo.AddCameraSerial(ctx, "c1", "SN-1")
	_ = repo.AddCameraSerial(ctx, "c1", "SN-1")
	_ = repo.AddCameraLayout(ctx, "c1", "L")
	_ = repo.AddCameraLayout(ctx, "c1", "L")
	if err := repo.RenameCamera(ctx, "c1", "Studio"); err != nil {
		t.Fatal(err)
	}

	got, err := repo.GetCamera(ctx, "c1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Studio" || got.Directory != "a7-iv" || len(got.Serials) != 1 || got.Serials[0] != "SN-1" || len(got.Layouts) != 1 {
		t.Fatalf("camera = %+v", got)
	}
	if list, err := repo.ListCameras(ctx); err != nil || len(list) != 1 {
		t.Fatalf("list = %+v, err = %v", list, err)
	}
	if _, err := repo.GetCamera(ctx, "nope"); !errors.Is(err, cameraingester.ErrCameraNotFound) {
		t.Fatalf("get err = %v", err)
	}
	if err := repo.AddCameraSerial(ctx, "nope", "x"); !errors.Is(err, cameraingester.ErrCameraNotFound) {
		t.Fatalf("add serial err = %v", err)
	}
}

func TestImportCameraCanBeRelabelled(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	_ = repo.CreateCamera(ctx, cameraingester.Camera{ID: "c1", Name: "A7", Directory: "a7"})
	imp := newImport("i1", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	imp.CameraID = "c1"
	if err := repo.Create(ctx, imp); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetImportCamera(ctx, "i1", "", "unlabelled/i1"); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.Get(ctx, "i1")
	if got.CameraID != "" || got.Directory != "unlabelled/i1" {
		t.Fatalf("import = %+v", got)
	}
	if err := repo.SetImportCamera(ctx, "nope", "", "x"); !errors.Is(err, cameraingester.ErrImportNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestRenameAndDeleteImport(t *testing.T) {
	repo := openRepo(t)
	ctx := context.Background()
	if err := repo.Create(ctx, newImport("i1", time.Now())); err != nil {
		t.Fatal(err)
	}
	if err := repo.RecordMedia(ctx, "i1", cameraingester.Media{Path: "A.ARW", Type: "raw", Size: 1}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Rename(ctx, "i1", "Wedding"); err != nil {
		t.Fatal(err)
	}
	if got, _ := repo.Get(ctx, "i1"); got.Name != "Wedding" {
		t.Fatalf("name = %q", got.Name)
	}
	if err := repo.Delete(ctx, "i1"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(ctx, "i1"); !errors.Is(err, cameraingester.ErrImportNotFound) {
		t.Fatalf("get after delete err = %v", err)
	}
	if err := repo.Rename(ctx, "i1", "x"); !errors.Is(err, cameraingester.ErrImportNotFound) {
		t.Fatalf("rename err = %v", err)
	}
	if err := repo.Delete(ctx, "i1"); !errors.Is(err, cameraingester.ErrImportNotFound) {
		t.Fatalf("delete err = %v", err)
	}
}
