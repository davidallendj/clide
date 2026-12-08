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

func TestSeedGDPMSystemPackages(t *testing.T) {
	root := t.TempDir()
	want := map[string]string{"libzip": "libzip", "readline": "readline", "sqlite-system": "sqlite3", "libcurl-system": "libcurl"}
	if err := Seed(context.Background(), root, Names(want), io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	for name, module := range want {
		archive, err := os.ReadFile(filepath.Join(root, name, systemRecipeVersion+".zip"))
		if err != nil {
			t.Fatal(err)
		}
		b, err := Inspect(archive, name, systemRecipeVersion)
		if err != nil {
			t.Fatal(err)
		}
		if m := b.Manifest; m.Kind != SystemLibrary || len(m.PkgConfig) != 1 || m.PkgConfig[0] != module {
			t.Fatalf("unexpected recipe for %s: %+v", name, m)
		}
	}
}
