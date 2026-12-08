package deps

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const (
	StaticLibrary = "static-library"
	HeaderOnly    = "header-only"
	SystemLibrary = "system-library"
	Executable    = "executable"

	maxArchive  = 128 << 20
	maxExpanded = 256 << 20
	maxJSON     = 1 << 20
)

type Target struct {
	OS   string `json:"os"`
	Arch string `json:"arch"`
	ABI  string `json:"abi"`
}

func HostTarget(abi string) Target {
	if abi == "" {
		abi = "default"
	}
	return Target{OS: runtime.GOOS, Arch: runtime.GOARCH, ABI: abi}
}

func (t Target) String() string { return t.OS + "/" + t.Arch + "/" + t.ABI }

type Artifact struct {
	Target
	Path string `json:"path"`
}

type BuildSpec struct {
	Driver      string   `json:"driver"`
	Sources     []string `json:"sources"`
	IncludeDirs []string `json:"include_dirs,omitempty"`
}

type Manifest struct {
	Schema          int               `json:"schema"`
	Name            string            `json:"name"`
	Version         string            `json:"version"`
	Kind            string            `json:"kind"`
	IncludeDirs     []string          `json:"include_dirs,omitempty"`
	Artifacts       []Artifact        `json:"artifacts,omitempty"`
	Build           *BuildSpec        `json:"build,omitempty"`
	Dependencies    map[string]string `json:"dependencies,omitempty"`
	SystemLibraries []string          `json:"system_libraries,omitempty"`
	PkgConfig       []string          `json:"pkg_config,omitempty"`
}

var systemLibrary = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_+.-]{0,63}$`)

type Selection struct {
	Kind     string `json:"kind"`
	Mode     string `json:"mode"`
	Artifact string `json:"artifact,omitempty"`
}

type Bundle struct {
	Manifest Manifest
	files    []*zip.File
}

func decodeJSON(data []byte, into any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("unexpected data after JSON value")
	}
	return nil
}

func validPath(name string) bool {
	if name == "." || !fs.ValidPath(name) || !filepath.IsLocal(filepath.FromSlash(name)) ||
		strings.ContainsAny(name, `\:*?"<>|`) {
		return false
	}
	for _, component := range strings.Split(name, "/") {
		if strings.TrimRight(component, " .") != component {
			return false
		}
		for _, r := range component {
			if r < ' ' {
				return false
			}
		}
	}
	return true
}

func Inspect(data []byte, name, release string) (*Bundle, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	if len(r.File) > 32768 {
		return nil, fmt.Errorf("archive has too many entries")
	}
	files := make(map[string]*zip.File)
	dirs := make(map[string]bool)
	seen := make(map[string]bool)
	var total uint64
	for _, f := range r.File {
		dir := f.FileInfo().IsDir()
		entry := f.Name
		if dir {
			entry = strings.TrimSuffix(entry, "/")
		}
		key := strings.ToLower(entry)
		if !validPath(entry) || (!dir && !f.Mode().IsRegular()) || seen[key] {
			return nil, fmt.Errorf("invalid or duplicate archive entry %q", f.Name)
		}
		seen[key] = true
		if dir {
			dirs[entry] = true
		} else {
			if f.UncompressedSize64 > maxExpanded-total {
				return nil, fmt.Errorf("archive exceeds unpacked size limit")
			}
			total += f.UncompressedSize64
			files[entry] = f
		}
		for parent := path.Dir(entry); parent != "."; parent = path.Dir(parent) {
			dirs[parent] = true
		}
	}
	for name := range files {
		if dirs[name] {
			return nil, fmt.Errorf("archive path %q is both a directory and file", name)
		}
	}
	f := files["manifest.json"]
	if f == nil || f.UncompressedSize64 > maxJSON {
		return nil, fmt.Errorf("missing or oversized manifest.json")
	}
	raw, err := readZip(f)
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := decodeJSON(raw, &m); err != nil {
		return nil, fmt.Errorf("manifest.json: %w", err)
	}
	if m.Schema != 1 || m.Name != name || m.Version != release {
		return nil, fmt.Errorf("manifest must declare schema 1 and identify %s@%s", name, release)
	}
	if err := validateRequirements(m.Dependencies); err != nil {
		return nil, err
	}
	for _, lib := range m.SystemLibraries {
		if !systemLibrary.MatchString(lib) {
			return nil, fmt.Errorf("invalid system library %q: expected a bare library name", lib)
		}
	}
	if m.Kind != SystemLibrary && len(m.PkgConfig) > 0 {
		return nil, fmt.Errorf("pkg_config is only supported for system-library packages")
	}
	switch m.Kind {
	case SystemLibrary:
		if len(m.PkgConfig) == 0 || len(m.Artifacts) != 0 || m.Build != nil || len(m.IncludeDirs) != 0 || len(m.SystemLibraries) != 0 {
			return nil, fmt.Errorf("system-library packages require pkg_config and cannot declare artifacts, build, include_dirs, or system_libraries")
		}
		for _, module := range m.PkgConfig {
			if !systemLibrary.MatchString(module) {
				return nil, fmt.Errorf("invalid pkg-config module %q: expected a bare module name", module)
			}
		}
	case HeaderOnly:
		if len(m.Artifacts) != 0 || m.Build != nil || len(m.IncludeDirs) == 0 {
			return nil, fmt.Errorf("header-only packages require include_dirs and cannot declare artifacts or build")
		}
	case StaticLibrary, Executable:
		if (len(m.Artifacts) > 0) == (m.Build != nil) {
			return nil, fmt.Errorf("%s packages require exactly one of artifacts or build", m.Kind)
		}
		if m.Kind == Executable && m.Build == nil && (len(m.Dependencies) > 0 || len(m.SystemLibraries) > 0) {
			return nil, fmt.Errorf("prebuilt executables must not specify link dependencies")
		}
	default:
		return nil, fmt.Errorf("unsupported package kind %q", m.Kind)
	}
	checkDirs := func(paths []string) error {
		for _, dir := range paths {
			if !dirs[dir] {
				return fmt.Errorf("include directory %q not found in archive", dir)
			}
		}
		return nil
	}
	if err := checkDirs(m.IncludeDirs); err != nil {
		return nil, err
	}
	targets := make(map[Target]bool)
	for _, a := range m.Artifacts {
		if !label.MatchString(a.OS) || !label.MatchString(a.Arch) || !ValidABI(a.ABI) || targets[a.Target] {
			return nil, fmt.Errorf("invalid or duplicate artifact target %s", a.Target)
		}
		targets[a.Target] = true
		if a.Path == "manifest.json" || files[a.Path] == nil {
			return nil, fmt.Errorf("artifact file %q not found in archive", a.Path)
		}
		if m.Kind == StaticLibrary && path.Ext(a.Path) != ".a" && path.Ext(a.Path) != ".lib" {
			return nil, fmt.Errorf("static library %q must use .a or .lib", a.Path)
		}
	}
	if b := m.Build; b != nil {
		if b.Driver != "clide" || len(b.Sources) == 0 {
			return nil, fmt.Errorf("source build requires driver \"clide\" and at least one source")
		}
		if err := checkDirs(b.IncludeDirs); err != nil {
			return nil, err
		}
		for _, source := range b.Sources {
			switch path.Ext(source) {
			case ".cpp", ".cxx", ".cc":
				if files[source] != nil {
					continue
				}
			}
			return nil, fmt.Errorf("invalid or missing C++ source %q", source)
		}
	}
	return &Bundle{Manifest: m, files: r.File}, nil
}

func (b *Bundle) Select(t Target) (Selection, error) {
	m := b.Manifest
	if m.Kind == SystemLibrary {
		return Selection{Kind: m.Kind, Mode: "pkg-config"}, nil
	}
	if m.Kind == HeaderOnly {
		return Selection{Kind: m.Kind, Mode: "headers"}, nil
	}
	if m.Build != nil {
		return Selection{Kind: m.Kind, Mode: "source"}, nil
	}
	var available []string
	for _, a := range m.Artifacts {
		if a.Target == t {
			return Selection{Kind: m.Kind, Mode: "prebuilt", Artifact: a.Path}, nil
		}
		available = append(available, a.Target.String())
	}
	return Selection{}, fmt.Errorf("no prebuilt artifact for %s (available: %s)", t, strings.Join(available, ", "))
}

func readZip(f *zip.File) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return readLimited(r, int64(f.UncompressedSize64))
}

// Extract writes only into a fresh, caller-owned directory.
func (b *Bundle) Extract(dir string) error {
	for _, f := range b.files {
		out := filepath.Join(dir, filepath.FromSlash(f.Name))
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(out, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		if err := extractFile(out, f); err != nil {
			return fmt.Errorf("extract %s: %w", f.Name, err)
		}
	}
	return nil
}

func extractFile(out string, f *zip.File) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	w, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	// Read through EOF to validate ZIP checksums. The reader also checks the
	// claimed size, but limit output independently.
	n, copyErr := io.Copy(w, io.LimitReader(r, int64(f.UncompressedSize64)+1))
	if n != int64(f.UncompressedSize64) {
		copyErr = errors.Join(copyErr, fmt.Errorf("unexpected unpacked size"))
	}
	return errors.Join(copyErr, w.Close())
}
