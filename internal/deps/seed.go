package deps

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type starter struct {
	name, version, url, sha, root string
	// Map an upstream file or prefix to its path in the published ZIP.
	files   [][2]string
	sources []string
}

func githubArchive(repo, ref string) string {
	return "https://codeload.github.com/" + repo + "/zip/" + ref
}

var starters = []starter{
	{"cxxopts", "3.3.1", githubArchive("jarro2783/cxxopts", "v3.3.1"),
		"f35f27daa5f6fab84e4fffd02fc171cae085b14647e19687357394c1fe90ce6a", "cxxopts-3.3.1/",
		[][2]string{{"include/cxxopts.hpp", "include/cxxopts.hpp"}, {"LICENSE", "LICENSE"}}, nil},
	{"doctest", "2.4.12", githubArchive("doctest/doctest", "v2.4.12"),
		"7a7afb5f70d0b749d49ddfcb8a454299a8fcd53e9db9c131abe99b456e88a1fe", "doctest-2.4.12/",
		[][2]string{{"doctest/doctest.h", "include/doctest.h"}, {"doctest/doctest.h", "include/doctest/doctest.h"}, {"LICENSE.txt", "LICENSE.txt"}}, nil},
	snapshot("argparse", "557948f1236db9e27089959de837cc23de6c6bbd", "7185397b4541b3776484070b7776dcdc627a37d1825994ea83d13cdb79d185f4"),
	snapshot("csv2", "12989a1f0517c61aa273d4514f6364be79d2a211", "3b8c14cf1f8df9db57cbcebe6f880cd34094e7d282eac1931ca91b090cf700dd"),
	snapshot("indicators", "222382c3a6abbce32503792c59826063660ddb56", "8d6a0fdc16ac82a9e29f3b6670567a4d0fce1eb3be2f308cdffd183a8e4db19e"),
	snapshot("tabulate", "b35db4cce50a4b296290b0ae827305cdeb23751e", "15457f9a4060b451679d2f7b80551b2077ac21ba5b1e222dc18cff703cd25941"),
	{"fmt", "12.1.0", githubArchive("fmtlib/fmt", "12.1.0"),
		"e6a2b43c6ec4779fb53b15b705f7c20b4eb9d5ae35784d610ac6daec30737019", "fmt-12.1.0/",
		[][2]string{{"include/fmt/", "include/fmt/"}, {"LICENSE", "LICENSE"}}, []string{"src/format.cc", "src/os.cc"}},
	{"sqlite", "3.50.4", "https://www.sqlite.org/2025/sqlite-amalgamation-3500400.zip",
		"1d3049dd0f830a025a53105fc79fd2ab9431aea99e137809d064d8ee8356b032", "sqlite-amalgamation-3500400/",
		[][2]string{{"sqlite3.h", "include/sqlite3.h"}}, []string{"sqlite3.c"}},
	{"nlohmann-json", "3.12.0", githubArchive("nlohmann/json", "refs/tags/v3.12.0"),
		"34660b5e9a407195d55e8da705ed26cc6d175ce5a6b1fb957e701fb4d5b04022", "json-3.12.0/",
		[][2]string{{"single_include/nlohmann/", "include/nlohmann/"}, {"LICENSE.MIT", "LICENSE.MIT"}, {"LICENSES/", "LICENSES/"}}, nil},
	// Pin a post-1.1.0 snapshot whose document.h builds on newer GCC.
	{"rapidjson", "1.1.1", githubArchive("Tencent/rapidjson", "297637bc0a0f00dc504dbc1a47ebdaa577f8ae19"),
		"59c2919b6ce918dbc8336e904873806fa8acda9372dc9a8c43434accd79818b8", "rapidjson-297637bc0a0f00dc504dbc1a47ebdaa577f8ae19/",
		[][2]string{{"include/rapidjson/", "include/rapidjson/"}, {"license.txt", "license.txt"}}, nil},
	{"cli11", "2.6.1", githubArchive("CLIUtils/CLI11", "refs/tags/v2.6.1"),
		"44fd2b73ea6df72876cb0c53796062b2870c73495840b732c3451d5250316258", "CLI11-2.6.1/",
		[][2]string{{"include/CLI/", "include/CLI/"}, {"LICENSE", "LICENSE"}}, nil},
	{"eigen", "3.4.0", "https://gitlab.com/libeigen/eigen/-/archive/3.4.0/eigen-3.4.0.zip",
		"eba3f3d414d2f8cba2919c78ec6daab08fc71ba2ba4ae502b7e5d4d99fc02cda", "eigen-3.4.0/",
		[][2]string{{"Eigen/", "include/Eigen/"}, {"unsupported/Eigen/", "include/unsupported/Eigen/"}, {"COPYING.", "COPYING."}}, nil},
	{"plf-colony", "0.1.0", githubArchive("mattreecebentley/plf_colony", "812eca4bb2843b4443d75f183bdae61a39a14832"),
		"6316b11ca494aaadf4da5d747451cc40350d4cfb715a58c5dac26d38ca4f74b2", "plf_colony-812eca4bb2843b4443d75f183bdae61a39a14832/",
		[][2]string{{"plf_colony.h", "include/plf_colony.h"}, {"plf_tools.h", "include/plf_tools.h"},
			{"plf_tools_undef.h", "include/plf_tools_undef.h"}, {"LICENSE.md", "LICENSE.md"}}, nil},
}

// These snapshots match GDPM's submodule revisions.
func snapshot(name, commit, sha string) starter {
	licenses := map[string][]string{
		"csv2": {"LICENSE.mio"}, "indicators": {"LICENSE.termcolor"},
		"tabulate": {"LICENSE.optional-lite", "LICENSE.termcolor", "LICENSE.variant-lite"},
	}
	files := [][2]string{{"include/", "include/"}, {"LICENSE", "LICENSE"}}
	for _, license := range licenses[name] {
		files = append(files, [2]string{license, license})
	}
	return starter{name, "0.1.0", githubArchive("p-ranav/"+name, commit), sha, name + "-" + commit + "/",
		files, nil}
}

// Seed publishes only missing releases from the pinned catalog.
func Seed(ctx context.Context, dir string, names []string, stdout, stderr io.Writer) error {
	selected := make(map[string]bool)
	for _, name := range names {
		found := name == "boost" || name == "openssl" || name == "libcurl" || name == "sdl"
		_, system := systemCatalog[name]
		found = found || system
		for _, pkg := range starters {
			found = found || pkg.name == name
		}
		if !found {
			return fmt.Errorf("no starter package named %q", name)
		}
		selected[name] = true
	}
	for _, pkg := range starters {
		if len(selected) > 0 && !selected[pkg.name] {
			continue
		}
		if err := pkg.seed(ctx, dir, stdout, stderr); err != nil {
			return fmt.Errorf("seed %s@%s: %w", pkg.name, pkg.version, err)
		}
	}
	if err := seedSystemPackages(dir, selected, stdout); err != nil {
		return err
	}
	if len(selected) != 0 {
		return seedExtended(ctx, dir, selected, stdout, stderr)
	}
	return nil
}

func (s starter) seed(ctx context.Context, dir string, stdout, stderr io.Writer) error {
	label := s.name + "@" + s.version
	dest := filepath.Join(dir, s.name, s.version+".zip")
	if _, err := os.Lstat(dest); err == nil {
		fmt.Fprintln(stdout, "Already published:", label)
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	fmt.Fprintln(stdout, "Preparing:", label)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
	if err != nil {
		return err
	}
	res, err := registryHTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("upstream returned %s", res.Status)
	}
	data, err := readLimited(res.Body, maxArchive)
	if err != nil {
		return err
	}
	if digest(data) != s.sha {
		return fmt.Errorf("upstream SHA-256 mismatch: %s", s.url)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	upstream := make(map[string]*zip.File)
	for _, f := range z.File {
		if name, ok := strings.CutPrefix(f.Name, s.root); ok && f.Mode().IsRegular() && validPath(name) {
			upstream[name] = f
		}
	}
	manifest := Manifest{Schema: 1, Name: s.name, Version: s.version, Kind: HeaderOnly, IncludeDirs: []string{"include"}}
	files := make(map[string][]byte)
	for _, rule := range s.files {
		matched := false
		for name, f := range upstream {
			suffix, ok := strings.CutPrefix(name, rule[0])
			prefix := strings.HasSuffix(rule[0], "/") || strings.HasSuffix(rule[0], ".")
			if !ok || (!prefix && suffix != "") {
				continue
			}
			contents, err := readZip(f)
			if err != nil {
				return err
			}
			files[rule[1]+suffix] = contents
			matched = true
		}
		if !matched {
			return fmt.Errorf("upstream missing %q", rule[0])
		}
	}
	if len(s.sources) > 0 {
		library, err := s.build(ctx, upstream, files, stdout, stderr)
		if err != nil {
			return err
		}
		path := "lib/lib" + s.name + ".a"
		files[path] = library
		manifest.Kind = StaticLibrary
		manifest.Artifacts = []Artifact{{Target: HostTarget(""), Path: path}}
	}
	if err := publishStarter(dest, manifest, files); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "Published:", label)
	return nil
}

func (s starter) build(ctx context.Context, upstream map[string]*zip.File, files map[string][]byte, stdout, stderr io.Writer) ([]byte, error) {
	temp, err := os.MkdirTemp("", "clide-seed-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	write := func(name string, contents []byte) error {
		path := filepath.Join(temp, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		return os.WriteFile(path, contents, 0o644)
	}
	for name, contents := range files {
		if err := write(name, contents); err != nil {
			return nil, err
		}
	}
	run := func(program string, args ...string) error {
		// Resolve overrides before changing to the scratch directory.
		exe, err := exec.LookPath(program)
		if err != nil {
			return err
		}
		exe, err = filepath.Abs(exe)
		if err != nil {
			return err
		}
		cmd := exec.CommandContext(ctx, exe, args...)
		cmd.Dir, cmd.Stdout, cmd.Stderr = temp, stdout, stderr
		return cmd.Run()
	}
	compiler := envTool("CXX", "c++")
	flags := []string{"-O2", "-std=c++17", "-Iinclude"}
	if s.name == "sqlite" {
		compiler = envTool("CC", "cc")
		flags = []string{"-O2", "-Iinclude", "-DSQLITE_OMIT_LOAD_EXTENSION", "-DSQLITE_THREADSAFE=0"}
	}
	arArgs := []string{"rcs", "library.a"}
	for i, source := range s.sources {
		f := upstream[source]
		if f == nil {
			return nil, fmt.Errorf("upstream missing source %q", source)
		}
		contents, err := readZip(f)
		if err != nil {
			return nil, err
		}
		if err := write(source, contents); err != nil {
			return nil, err
		}
		object := fmt.Sprintf("unit-%d.o", i)
		if err := run(compiler, append(append([]string(nil), flags...), "-c", source, "-o", object)...); err != nil {
			return nil, fmt.Errorf("compile %s: %w", source, err)
		}
		arArgs = append(arArgs, object)
	}
	if err := run(envTool("AR", "ar"), arArgs...); err != nil {
		return nil, fmt.Errorf("archive static library: %w", err)
	}
	return os.ReadFile(filepath.Join(temp, "library.a"))
}

func envTool(variable, fallback string) string {
	if value := os.Getenv(variable); value != "" {
		return value
	}
	return fallback
}

func publishStarter(dest string, manifest Manifest, files map[string][]byte) error {
	meta, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	files["manifest.json"] = append(meta, '\n')
	var data bytes.Buffer
	z := zip.NewWriter(&data)
	for _, name := range Names(files) {
		w, err := z.Create(name)
		if err != nil {
			return err
		}
		if _, err := w.Write(files[name]); err != nil {
			return err
		}
	}
	if err := z.Close(); err != nil {
		return err
	}
	if data.Len() > maxArchive {
		return fmt.Errorf("starter archive exceeds registry size limit")
	}
	if _, err := Inspect(data.Bytes(), manifest.Name, manifest.Version); err != nil {
		return err
	}
	parent := filepath.Dir(dest)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(parent, ".clide-publish-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err := f.Chmod(0o644); err != nil {
		f.Close()
		return err
	}
	_, err = f.Write(data.Bytes())
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	// A concurrent publisher must not overwrite an existing version either.
	return os.Link(f.Name(), dest)
}
