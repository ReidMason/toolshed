package cameraingester_test

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ReidMason/toolshed/internal/tools/cameraingester"
)

func TestFilesystemDirectoryWritesFilesWithNestedPaths(t *testing.T) {
	root := t.TempDir()
	dir, err := cameraingester.NewFilesystemDirectory(root)
	if err != nil {
		t.Fatal(err)
	}
	const p = "unlabelled/20260101-000000/DCIM/100MSDCF/A.ARW"
	ctx := context.Background()
	if n, err := dir.WritePart(ctx, p, 0, strings.NewReader("ab")); err != nil || n != 2 {
		t.Fatalf("first part = %d, err = %v", n, err)
	}
	if n, err := dir.WritePart(ctx, p, 2, strings.NewReader("c")); err != nil || n != 3 {
		t.Fatalf("second part = %d, err = %v", n, err)
	}
	size, sum, err := dir.Commit(ctx, p)
	if err != nil || size != 3 || sum != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("size = %d, sum = %s, err = %v", size, sum, err)
	}
	got, err := os.ReadFile(filepath.Join(root, "unlabelled/20260101-000000/DCIM/100MSDCF/A.ARW"))
	if err != nil || string(got) != "abc" {
		t.Fatalf("content = %q, err = %v", got, err)
	}
}

func TestFilesystemDirectoryCannotWriteOutsideItsRoot(t *testing.T) {
	root := t.TempDir()
	dir, err := cameraingester.NewFilesystemDirectory(filepath.Join(root, "media"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dir.WritePart(context.Background(), "../escaped", 0, strings.NewReader("x")); err == nil {
		t.Fatal("expected an error")
	}
	if _, err := os.Stat(filepath.Join(root, "escaped")); err == nil {
		t.Fatal("file escaped the root")
	}
}

func TestFilesystemDirectoryReportsFreeSpace(t *testing.T) {
	dir, err := cameraingester.NewFilesystemDirectory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	free, err := dir.FreeSpace(context.Background())
	if err != nil || free <= 0 {
		t.Fatalf("free = %d, err = %v", free, err)
	}
}

func TestFilesystemDirectoryKeepsOnlyCompleteChunksWhenAWriteFails(t *testing.T) {
	dir, err := cameraingester.NewFilesystemDirectory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := dir.WritePart(ctx, "a.mp4", 0, strings.NewReader("abc")); err != nil {
		t.Fatal(err)
	}
	broken := io.MultiReader(strings.NewReader("xx"), iotest.ErrReader(errors.New("dropped")))
	if _, err := dir.WritePart(ctx, "a.mp4", 3, broken); err == nil {
		t.Fatal("expected an error")
	}
	if n, err := dir.PartSize(ctx, "a.mp4"); err != nil || n != 3 {
		t.Fatalf("part size = %d, err = %v", n, err)
	}
	if _, err := dir.WritePart(ctx, "a.mp4", 1, strings.NewReader("x")); !errors.Is(err, cameraingester.ErrOffsetMismatch) {
		t.Fatalf("err = %v", err)
	}
}

func TestFilesystemDirectoryMovesAnImportBetweenCameras(t *testing.T) {
	root := t.TempDir()
	dir, err := cameraingester.NewFilesystemDirectory(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dir.WritePart(context.Background(), "unlabelled/20260101-000000/DCIM/A.ARW", 0, strings.NewReader("abc")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := dir.Commit(context.Background(), "unlabelled/20260101-000000/DCIM/A.ARW"); err != nil {
		t.Fatal(err)
	}
	if err := dir.Move(context.Background(), "unlabelled/20260101-000000", "a7/20260101-000000"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, "a7/20260101-000000/DCIM/A.ARW"))
	if err != nil || string(got) != "abc" {
		t.Fatalf("content = %q, err = %v", got, err)
	}
	if err := dir.Move(context.Background(), "unlabelled/missing", "a7/missing"); err != nil {
		t.Fatalf("moving an Import with no Media: %v", err)
	}
}

func TestFilesystemDirectoryKeepsPartialUploadsApartFromCardFilesNamedPart(t *testing.T) {
	root := t.TempDir()
	dir, err := cameraingester.NewFilesystemDirectory(root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := dir.WritePart(ctx, "i/x.part", 0, strings.NewReader("card-file")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := dir.Commit(ctx, "i/x.part"); err != nil {
		t.Fatal(err)
	}
	if _, err := dir.WritePart(ctx, "i/x", 0, strings.NewReader("partial")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, "i/x.part"))
	if err != nil || string(got) != "card-file" {
		t.Fatalf("card file = %q, err = %v", got, err)
	}
}

func TestFilesystemDirectoryRemovingAnImportAlsoRemovesItsPartialUploads(t *testing.T) {
	dir, err := cameraingester.NewFilesystemDirectory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := dir.WritePart(ctx, "cam/stamp/A.MP4", 0, strings.NewReader("half")); err != nil {
		t.Fatal(err)
	}
	if err := dir.RemoveAll(ctx, "cam/stamp"); err != nil {
		t.Fatal(err)
	}
	if n, err := dir.PartSize(ctx, "cam/stamp/A.MP4"); err != nil || n != 0 {
		t.Fatalf("part size = %d, err = %v", n, err)
	}
}
