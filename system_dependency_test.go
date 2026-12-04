package main

import (
	"archive/zip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSystemDependencyWorkflow(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fixture links the Unix math library")
	}
	if _, err := exec.LookPath("pkg-config"); err != nil {
		t.Skip("pkg-config is not installed")
	}
	binary, _ := buildCLI(t)
	root := t.TempDir()
	registry := filepath.Join(root, "registry")
	runCLI(t, binary, root, 0, "registry", "seed", "--dir", registry, "zlib")
	z, err := zip.OpenReader(filepath.Join(registry, "zlib", "1.0.0.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if len(z.File) != 1 || z.File[0].Name != "manifest.json" {
		t.Fatal("system recipe should contain only a manifest")
	}
	url, stop := startRegistry(t, binary, registry)
	defer stop()
	runCLI(t, binary, root, 0, "init")
	runCLI(t, binary, root, 0, "new", "project", "demo")
	dir := filepath.Join(root, "demo")
	run := func(status int, args ...string) string {
		t.Helper()
		return runCLI(t, binary, dir, status, args...)
	}
	// A local PC fixture proves flag and version handling without requiring
	// any particular version of the real zlib SDK on the test machine.
	pc := t.TempDir()
	t.Setenv("PKG_CONFIG_PATH", pc)
	t.Setenv("PKG_CONFIG_LIBDIR", pc)
	run(0, "configure", "--registry", url)
	run(0, "deps", "add", "zlib")
	if out := run(1, "build"); !strings.Contains(out, "install the development packages") {
		t.Fatalf("missing SDK diagnostic: %s", out)
	}
	write := func(path, data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(dir, "src", "main.cpp"), `#include <iostream>
int main() { std::cout << CLIDE_PC_VALUE << '\n'; }
`)
	writePC := func(version string) {
		write(filepath.Join(pc, "zlib.pc"), "Name: zlib\nDescription: CLIDE test fixture\nVersion: "+
			version+"\nCflags: -DCLIDE_PC_VALUE=42\nLibs: -lm\n")
	}
	writePC("1.0")
	run(0, "build")
	if out := run(0, "run", "--no-build"); strings.TrimSpace(out) != "42" {
		t.Fatalf("pkg-config flags were not applied: %s", out)
	}
	if out := run(0, "build"); !strings.HasPrefix(out, "Up to date:") {
		t.Fatal(out)
	}
	writePC("2.0")
	if out := run(0, "build"); !strings.HasPrefix(out, "Built:") {
		t.Fatal(out)
	}
}
