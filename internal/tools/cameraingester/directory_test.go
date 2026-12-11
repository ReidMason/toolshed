package cameraingester_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ReidMason/toolshed/internal/tools/cameraingester"
)

func TestFilesystemDirectoryWritesFilesWithNestedPaths(t *testing.T) {
	root := t.TempDir()
	dir, err := cameraingester.NewFilesystemDirectory(root)
	if err != nil {
		t.Fatal(err)
	}
	size, err := dir.Put(context.Background(), "unlabelled/20260101-000000/DCIM/100MSDCF/A.ARW", strings.NewReader("abc"))
	if err != nil || size != 3 {
		t.Fatalf("size = %d, err = %v", size, err)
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
	if _, err := dir.Put(context.Background(), "../escaped", strings.NewReader("x")); err == nil {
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

func TestFilesystemDirectoryMovesAnImportBetweenCameras(t *testing.T) {
	root := t.TempDir()
	dir, err := cameraingester.NewFilesystemDirectory(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dir.Put(context.Background(), "unlabelled/20260101-000000/DCIM/A.ARW", strings.NewReader("abc")); err != nil {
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
