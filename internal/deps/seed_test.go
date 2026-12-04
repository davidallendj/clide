package deps

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestSeedPreservesPublishedVersion(t *testing.T) {
	root := t.TempDir()
	files := map[string][]byte{"include/example.hpp": []byte("#pragma once\n")}
	m := Manifest{Schema: 1, Name: "example", Version: "1.0.0", Kind: HeaderOnly, IncludeDirs: []string{"include"}}
	dest := filepath.Join(root, m.Name, m.Version+".zip")
	if err := publishStarter(dest, m, files); err != nil {
		t.Fatal(err)
	}
	s := starter{name: m.Name, version: m.Version} // An existing release needs no upstream URL.
	if err := s.seed(context.Background(), root, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := publishStarter(dest, m, files); !os.IsExist(err) {
		t.Fatalf("a second publish should not replace the ZIP: %v", err)
	}
	if err := Seed(context.Background(), root, []string{"unknown"}, io.Discard, io.Discard); err == nil {
		t.Fatal("accepted an unknown starter package")
	}
}
