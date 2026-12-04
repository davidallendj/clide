package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func buildCLI(t *testing.T) (string, string) {
	t.Helper()
	compiler, err := exec.LookPath("c++")
	if err != nil {
		t.Skip("c++ compiler is not installed")
	}
	compiler, err = filepath.Abs(compiler)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CXX", compiler)
	binary := filepath.Join(t.TempDir(), "clide")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}

	return binary, compiler
}

func runCLI(t *testing.T, binary, dir string, code int, args ...string) string {
	t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	got := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("clide %v: %v\n%s", args, err, out)
		}
		got = exit.ExitCode()
	}
	if got != code {
		t.Fatalf("clide %v: exit %d, want %d\n%s", args, got, code, out)
	}
	return string(out)
}

func TestCLIWorkflow(t *testing.T) {
	binary, _ := buildCLI(t)
	executableName := "hello"
	if runtime.GOOS == "windows" {
		executableName += ".exe"
	}
	run := func(dir string, code int, args ...string) string {
		t.Helper()
		return runCLI(t, binary, dir, code, args...)
	}
	contains := func(out, want string) {
		t.Helper()
		if !strings.Contains(out, want) {
			t.Fatalf("output %q does not contain %q", out, want)
		}
	}
	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	workspace := t.TempDir()
	run(workspace, 1, "new", "project", "hello")
	run(workspace, 0, "init")
	run(workspace, 0, "new", "project", "hello")
	run(workspace, 1, "new", "project", "hello")
	contains(run(workspace, 0, "status"), "hello")
	project := filepath.Join(workspace, "hello")
	src := filepath.Join(project, "src")
	run(src, 0, "new", "class", "Example")
	run(src, 1, "new", "header", "Example")
	contains(run(workspace, 0, "configure", "-p", "hello", "--std", "c++20", "--compile-flag=-DCLIDE_TEST=1"), "c++20")
	contains(run(src, 0, "config"), "-DCLIDE_TEST=1")
	run(src, 1, "configure", "--std", "invalid")
	contains(run(src, 0, "configure"), "c++20")

	// A deliberately invalid compatibility file must not affect a CLIDE build.
	write(filepath.Join(project, "CMakeLists.txt"), "message(FATAL_ERROR \"CLIDE must not use CMake\")\n")
	run(workspace, 0, "build", "-p", "hello")
	contains(run(src, 0, "run", "--no-build"), "Hello, world!")

	mainFile := filepath.Join(src, "main.cpp")
	write(mainFile, `#include <iostream>
#include "Example.hpp"
#if __cplusplus < 202002L || CLIDE_TEST != 1
#error build settings were not applied
#endif
int main(int argc, char** argv) {
    if (argc > 1) std::cout << argv[1] << '\n';
    return argc > 2 ? 7 : 0;
}
`)
	run(src, 1, "rebuild")
	run(src, 0, "build")
	contains(run(src, 0, "run", "--no-build", "--", "--forwarded"), "--forwarded")
	run(src, 7, "run", "--no-build", "--", "one", "two")
	write(mainFile, "#error this build should fail\n")
	run(src, 1, "build")
	contains(run(src, 0, "run", "--no-build", "--", "still works"), "still works")
	run(src, 1, "run")
	run(src, 0, "clean")
	run(src, 1, "run", "--no-build")
	if _, err := os.Stat(filepath.Join(project, "build", executableName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected executable to be removed; stat error: %v", err)
	}
	write(mainFile, "int main() { return 0; }\n")
	run(src, 0, "run")
}
