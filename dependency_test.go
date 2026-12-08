package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"davidallendj/clide/internal/deps"
)

func TestDependencyWorkflow(t *testing.T) {
	if _, err := exec.LookPath("ar"); err != nil {
		t.Skip("ar is not installed")
	}
	binary, compiler := buildCLI(t)
	registry := t.TempDir()
	publisher := t.TempDir()
	workspace := t.TempDir()
	project := filepath.Join(workspace, "hello")
	run := func(code int, args ...string) string {
		t.Helper()
		return runCLI(t, binary, project, code, args...)
	}
	contains := func(out, want string) {
		t.Helper()
		if !strings.Contains(out, want) {
			t.Fatalf("output %q does not contain %q", out, want)
		}
	}
	write := func(file, data string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	invoke := func(command string, args ...string) {
		t.Helper()
		if output, err := exec.Command(command, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s %v: %v\n%s", command, args, err, output)
		}
	}
	target := deps.HostTarget("")
	publish := func(m deps.Manifest, files map[string][]byte) string {
		t.Helper()
		m.Schema = 1
		mf, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		files["manifest.json"] = mf
		var data bytes.Buffer
		w := zip.NewWriter(&data)
		for name, payload := range files {
			f, err := w.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.Write(payload); err != nil {
				t.Fatal(err)
			}
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		dir := filepath.Join(registry, m.Name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(dir, m.Version+".zip")
		if err := os.WriteFile(file, data.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return file
	}
	publishLibrary := func(release string, answer int, target deps.Target) string {
		t.Helper()
		source := filepath.Join(publisher, "answer.cpp")
		object := filepath.Join(publisher, "answer.o")
		archive := filepath.Join(publisher, "libanswer.a")
		write(source, fmt.Sprintf("int answer() { return %d; }\n", answer))
		invoke(compiler, "-c", source, "-o", object)
		invoke("ar", "rcs", archive, object)
		data, err := os.ReadFile(archive)
		if err != nil {
			t.Fatal(err)
		}
		return publish(deps.Manifest{
			Name: "answer", Version: release, Kind: deps.StaticLibrary, IncludeDirs: []string{"include"},
			Artifacts: []deps.Artifact{{Target: target, Path: "lib/libanswer.a"}},
		}, map[string][]byte{"include/answer.hpp": []byte("int answer();\n"), "lib/libanswer.a": data})
	}

	v1 := publishLibrary("1.0.0", 10, target)
	url, stopRegistry := startRegistry(t, binary, registry)
	runCLI(t, binary, workspace, 0, "init")
	runCLI(t, binary, workspace, 0, "new", "project", "hello")
	run(0, "configure", "--registry", url)
	run(0, "deps", "add", "answer@^1.0.0")
	contains(run(0, "deps", "list"), "answer@1.0.0")
	write(filepath.Join(project, "src", "main.cpp"), `#include <iostream>
#include "answer.hpp"
int main() { std::cout << answer() << '\n'; }
`)
	cache := filepath.Join(project, ".clide-deps")
	evict := func() {
		t.Helper()
		if err := os.RemoveAll(cache); err != nil {
			t.Fatal(err)
		}
	}
	evict()
	run(0, "build")
	contains(run(0, "run", "--no-build"), "10")
	evict()
	old, err := os.ReadFile(v1)
	if err != nil {
		t.Fatal(err)
	}
	write(v1, "changed package contents")
	contains(run(1, "build"), "checksum mismatch")
	contains(run(0, "run", "--no-build"), "10")
	write(v1, string(old))

	publishLibrary("1.1.0", 11, target)
	other := target
	other.ABI = "unsupported"
	publishLibrary("1.2.0", 12, other)
	publishLibrary("2.0.0", 20, target)
	run(0, "build")
	contains(run(0, "run", "--no-build"), "10")
	run(0, "deps", "update", "answer")
	contains(run(0, "deps", "list"), "answer@1.1.0")
	contains(run(1, "deps", "add", "answer@1.2.0"), "no prebuilt artifact")
	contains(run(0, "deps", "list"), "answer@1.1.0")
	run(0, "build")
	contains(run(0, "run", "--no-build"), "11")

	publish(deps.Manifest{Name: "answer-base", Version: "1.0.0", Kind: deps.StaticLibrary,
		IncludeDirs: []string{"include"}, Build: &deps.BuildSpec{Driver: "clide", Sources: []string{"src/base.cpp"}},
	}, map[string][]byte{
		"src/base.cpp":     []byte("int base() { return 41; }\n"),
		"include/base.hpp": []byte("int base();\n"),
	})
	publish(deps.Manifest{Name: "answer-source", Version: "0.1.0", Kind: deps.StaticLibrary,
		IncludeDirs: []string{"include"}, Build: &deps.BuildSpec{Driver: "clide", Sources: []string{"src/answer.cpp"}},
		Dependencies: map[string]string{"answer-base": "1.0.0"},
	}, map[string][]byte{
		"src/answer.cpp":     []byte("#include \"answer.hpp\"\n#include \"base.hpp\"\nint answer() { return 1 + base(); }\n"),
		"include/answer.hpp": []byte("int answer();\n"),
	})
	toolSource := filepath.Join(publisher, "tool.cpp")
	toolName := "say"
	if runtime.GOOS == "windows" {
		toolName += ".exe"
	}
	tool := filepath.Join(publisher, toolName)
	write(toolSource, "#include <cstdio>\nint main(int n, char** a) { if(n>1) std::puts(a[1]); }\n")
	invoke(compiler, toolSource, "-o", tool)
	toolBytes, err := os.ReadFile(tool)
	if err != nil {
		t.Fatal(err)
	}
	publish(deps.Manifest{Name: "say", Version: "1.0.0", Kind: deps.Executable,
		Artifacts: []deps.Artifact{{Target: target, Path: "bin/" + toolName}},
	}, map[string][]byte{"bin/" + toolName: toolBytes})
	run(0, "deps", "remove", "answer")
	readState := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(project, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	configBefore, lockBefore := readState("clide.yaml"), readState("clide.lock")
	contains(run(1, "deps", "add", "answer-source@0.1.0", "missing"), "cannot resolve missing")
	contains(run(1, "deps", "add", "answer-source", "answer-source@0.1.0"), "duplicate dependency")
	if readState("clide.yaml") != configBefore || readState("clide.lock") != lockBefore {
		t.Fatal("failed batch changed project dependency state")
	}
	run(0, "deps", "add", "answer-source@0.1.0", "say")
	contains(run(0, "deps", "list"), "answer-base@1.0.0 (static-library; source, transitive)")
	stopRegistry() // Cached, locked releases are sufficient for offline builds.
	run(0, "build")
	contains(run(0, "run", "--no-build"), "42")
	contains(run(0, "deps", "exec", "say", "--", "--hello"), "--hello")
	run(0, "deps", "remove", "answer-source")
	if out := run(0, "deps", "list"); strings.Contains(out, "answer-base") {
		t.Fatalf("orphaned transitive package: %s", out)
	}
	failure := exec.Command(binary, "build")
	failure.Dir = project
	if out, err := failure.CombinedOutput(); err == nil {
		t.Fatalf("build succeeded after removing answer-source: %s", out)
	}
	contains(run(0, "run", "--no-build"), "42")
}

func startRegistry(t *testing.T, binary, path string) (string, func()) {
	t.Helper()
	cmd := exec.Command(binary, "registry", "serve", "--dir", path, "--listen", "127.0.0.1:0")
	cmd.Stderr = os.Stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	stopped := false
	stop := func() {
		if !stopped {
			stopped = true
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}
	t.Cleanup(stop)
	startup := make(chan string, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		scanner.Scan()
		startup <- scanner.Text()
	}()
	select {
	case line := <-startup:
		url, ok := strings.CutPrefix(line, "Serving registry at ")
		if !ok || !strings.HasPrefix(url, "http://127.0.0.1:") {
			t.Fatalf("registry did not start: %q", line)
		}
		return url, stop
	case <-time.After(5 * time.Second):
		t.Fatal("timed out starting registry")
		return "", nil
	}
}
