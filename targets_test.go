package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMixedTargets(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("fixture tested with the native Linux toolchain")
	}
	for _, tool := range []string{"python3", "cc", "ar"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s unavailable", tool)
		}
	}
	cli, _ := buildCLI(t)
	dir := t.TempDir()
	for _, name := range []string{"clide.yaml", "generate.py", "version.txt", "src/main.cpp", "src/version.c", "tests/check.cpp"} {
		data, err := os.ReadFile(filepath.Join("examples/mixed_targets", name))
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runCLI(t, cli, dir, 0, "build", "--target", "greet")
	check := filepath.Join(dir, "build/targets/check/check")
	if _, err := os.Stat(check); !os.IsNotExist(err) {
		t.Fatalf("unselected test target: %v", err)
	}
	runCLI(t, cli, dir, 0, "build")
	if out := runCLI(t, cli, dir, 0, "build"); strings.Count(out, "Up to date:") != 3 {
		t.Fatal(out)
	}
	runCLI(t, cli, dir, 0, "run", "--target", "check", "--no-build")
	if err := os.WriteFile(filepath.Join(dir, "version.txt"), []byte("2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runCLI(t, cli, dir, 0, "build")
	out, err := exec.Command(filepath.Join(dir, "build/targets/greet/greet")).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "Hello from version 2" {
		t.Fatalf("updated executable: %s, %v", out, err)
	}
	runCLI(t, cli, dir, 0, "clean", "--target", "check")
	if _, err := os.Stat(check); !os.IsNotExist(err) {
		t.Fatalf("expected clean to remove selected output: %v", err)
	}
	runCLI(t, cli, dir, 0, "run", "--target", "greet", "--no-build")
	runCLI(t, cli, dir, 1, "run", "--target", "core", "--no-build")
}
