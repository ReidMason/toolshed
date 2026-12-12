package culling

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDirectorySelectedCopiesBytesAndMtimeAndRefusesToOverwrite(t *testing.T) {
	dir := t.TempDir()
	s := NewDirectorySelected(dir)
	mtime := time.Date(2023, 3, 4, 5, 6, 7, 0, time.UTC)

	if err := s.Put(context.Background(), "2024-05-01/a.ARW", strings.NewReader("raw bytes"), mtime); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "2024-05-01", "a.ARW")
	b, err := os.ReadFile(dest)
	info, _ := os.Stat(dest)
	if err != nil || string(b) != "raw bytes" || !info.ModTime().Equal(mtime) {
		t.Fatalf("copy = %q %v %v", b, info.ModTime(), err)
	}
	if err := s.Put(context.Background(), "2024-05-01/a.ARW", strings.NewReader("other"), mtime); !errors.Is(err, os.ErrExist) {
		t.Fatalf("err = %v", err)
	}
	if ok, err := s.Exists(context.Background(), "2024-05-01/a.ARW"); err != nil || !ok {
		t.Fatalf("exists = %v, %v", ok, err)
	}
	if err := s.Remove(context.Background(), "2024-05-01/a.ARW"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dest); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stat = %v", err)
	}
	if ok, err := s.Exists(context.Background(), "2024-05-01/a.ARW"); err != nil || ok {
		t.Fatalf("exists after remove = %v, %v", ok, err)
	}
}
