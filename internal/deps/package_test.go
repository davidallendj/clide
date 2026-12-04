package deps

import (
	"archive/zip"
	"bytes"
	"os"
	"testing"
)

func TestArchiveRejectsUnsafeEntries(t *testing.T) {
	for _, tc := range []struct {
		name, path string
		mode       os.FileMode
	}{
		{"parent traversal", "../outside", 0o644},
		{"backslash traversal", `include\..\outside`, 0o644},
		{"trailing space traversal", "include/.. /outside", 0o644},
		{"symbolic link", "include/outside", os.ModeSymlink | 0o777},
		{"duplicate manifest", "Manifest.json", 0o644},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var data bytes.Buffer
			w := zip.NewWriter(&data)
			for _, name := range []string{"manifest.json", "include/example.hpp"} {
				f, err := w.Create(name)
				if err != nil {
					t.Fatal(err)
				}
				if name == "manifest.json" {
					if _, err := f.Write([]byte(`{"schema":1,"name":"example","version":"1.0.0","kind":"header-only","include_dirs":["include"]}`)); err != nil {
						t.Fatal(err)
					}
				}
			}
			h := &zip.FileHeader{Name: tc.path}
			h.SetMode(tc.mode)
			if _, err := w.CreateHeader(h); err != nil {
				t.Fatal(err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			if _, err := Inspect(data.Bytes(), "example", "1.0.0"); err == nil {
				t.Fatal("unsafe archive accepted")
			}
		})
	}
}

func TestVersionConstraints(t *testing.T) {
	for _, tc := range []struct {
		request, version string
		want             bool
	}{
		{"^1.2.3", "1.10.0", true},
		{"^1.2.3", "1.2.2", false},
		{"^1.2.3", "2.0.0", false},
		{"^0.2.3", "0.2.4", true},
		{"^0.2.3", "0.3.0", false},
		{"^0.0.3", "0.0.4", false},
		{"1.2.3", "1.2.4", false},
		{"*", "0.0.0", true},
	} {
		match, err := constraint(tc.request)
		if err != nil {
			t.Fatal(err)
		}
		v, err := parseVersion(tc.version)
		if err != nil {
			t.Fatal(err)
		}
		if match(v) != tc.want {
			t.Errorf("match(%q, %q) != %v", tc.request, tc.version, tc.want)
		}
	}
}
