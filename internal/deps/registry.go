package deps

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Registry exposes only package indexes and immutable versioned ZIP archives.
func Registry(dir string) (http.Handler, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("registry root is not a directory: %s", dir)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/v1/packages/"), "/")
		if !strings.HasPrefix(r.URL.Path, "/v1/packages/") || len(parts) != 2 || !ValidName(parts[0]) {
			http.NotFound(w, r)
			return
		}
		pkg := filepath.Join(dir, parts[0])
		info, err := os.Lstat(pkg)
		if err != nil || !info.IsDir() {
			http.NotFound(w, r)
			return
		}
		if parts[1] == "versions" {
			entries, err := os.ReadDir(pkg)
			if err != nil {
				http.Error(w, "could not read package index", http.StatusInternalServerError)
				return
			}
			versions := make([]string, 0, len(entries))
			for _, entry := range entries {
				if !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".zip") {
					continue
				}
				s := strings.TrimSuffix(entry.Name(), ".zip")
				if _, err := parseVersion(s); err == nil {
					versions = append(versions, s)
				}
			}
			sort.Slice(versions, func(i, j int) bool {
				a, _ := parseVersion(versions[i])
				b, _ := parseVersion(versions[j])
				return b.less(a)
			})
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodGet {
				_ = json.NewEncoder(w).Encode(versions)
			}
			return
		}
		file := parts[1]
		if !strings.HasSuffix(file, ".zip") {
			http.NotFound(w, r)
			return
		}
		if _, err := parseVersion(strings.TrimSuffix(file, ".zip")); err != nil {
			http.NotFound(w, r)
			return
		}
		archive := filepath.Join(pkg, file)
		info, err = os.Lstat(archive)
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxArchive {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(archive)
		if err != nil {
			http.Error(w, "could not open package", http.StatusInternalServerError)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", "application/zip")
		http.ServeContent(w, r, file, info.ModTime(), f)
	}), nil
}
