package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSharedLibraryWorkflow(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux shared-library target")
	}
	cli, compiler := buildCLI(t)
	root := t.TempDir()
	runCLI(t, cli, root, 0, "init")
	runCLI(t, cli, root, 0, "new", "project", "plugin")
	dir := filepath.Join(root, "plugin")
	write := func(name, code string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(code), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("src/main.cpp", `extern "C" { int value = 42; int answer() { return value; } }`)
	host := write("host.cpp", `#include <dlfcn.h>
int main(int argc, char** argv) {
    if (argc != 2) return 1;
    void* lib = dlopen(argv[1], RTLD_NOW);
    if (!lib) return 2;
    auto answer = reinterpret_cast<int(*)()>(dlsym(lib, "answer"));
    return answer && answer() == 42 ? 0 : 3;
}
`)
	runCLI(t, cli, dir, 0, "configure", "--kind", "shared-library")
	runCLI(t, cli, dir, 0, "build")
	if out := runCLI(t, cli, dir, 0, "build"); !strings.HasPrefix(out, "Up to date:") {
		t.Fatal(out)
	}
	if out := runCLI(t, cli, dir, 1, "run"); !strings.Contains(out, "cannot run a shared library") {
		t.Fatal(out)
	}
	loader := filepath.Join(dir, "host")
	if out, err := exec.Command(compiler, host, "-ldl", "-o", loader).CombinedOutput(); err != nil {
		t.Fatalf("compile host: %v\n%s", err, out)
	}
	output := filepath.Join(dir, "build", "libplugin.so")
	if out, err := exec.Command(loader, output).CombinedOutput(); err != nil {
		t.Fatalf("load library: %v\n%s", err, out)
	}
	runCLI(t, cli, dir, 0, "clean")
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("expected clean to remove %s: %v", output, err)
	}
}
