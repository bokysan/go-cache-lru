package filestore

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/juev/go-cache-lru/internal/storage"
	"github.com/juev/go-cache-lru/internal/storage/storagetest"
)

func TestStore(t *testing.T) {
	b, err := storage.Open(context.Background(), storagetest.FileURL(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	storagetest.Run(t, b)
}

// Someone else's old temp file in the same directory must survive a list,
// which cleans up only after writers of this package.
func TestListKeepsForeignTempFiles(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "v2", "reports")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(sub, ".tmp-draft")
	stale, fresh := filepath.Join(sub, tempPrefix+"1"), filepath.Join(sub, tempPrefix+"2")
	for _, p := range []string{foreign, stale, fresh} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Now().Add(-2 * staleTemp)
	for _, p := range []string{foreign, stale} {
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.List(context.Background(), "v2/", func(storage.Item) error { return nil }); err != nil {
		t.Fatal(err)
	}
	for p, want := range map[string]bool{foreign: true, stale: false, fresh: true} {
		if _, err := os.Stat(p); (err == nil) != want || (err != nil && !errors.Is(err, fs.ErrNotExist)) {
			t.Errorf("%s: exists %v (%v), want %v", filepath.Base(p), err == nil, err, want)
		}
	}
}
