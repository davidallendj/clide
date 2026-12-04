package repository_test

import (
	"davidallendj/clide/internal/repository"
	"os"
	"path/filepath"
	"testing"
)

func TestInitAndDiscover(t *testing.T) {
	dir := t.TempDir()
	if _, err := repository.FindWorkspace(dir); err == nil {
		t.Fatal("uninitialized directory discovered as workspace")
	}
	for i := 0; i < 2; i++ {
		if _, err := repository.Init(dir); err != nil {
			t.Fatal(err)
		}
	}
	nested := filepath.Join(dir, "nested")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := repository.FindWorkspace(nested)
	if err != nil || got != dir {
		t.Fatalf("FindWorkspace = %q, %v; want %q", got, err, dir)
	}
}
