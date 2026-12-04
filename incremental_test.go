package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestIncrementalBuild(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("compiler logger uses a shell wrapper")
	}
	binary, compiler := buildCLI(t)
	workspace := t.TempDir()
	runCLI(t, binary, workspace, 0, "init")
	runCLI(t, binary, workspace, 0, "new", "project", "hello")
	project := filepath.Join(workspace, "hello")
	log := filepath.Join(project, "compiler.log")
	wrapper := filepath.Join(project, "cxx-wrapper")
	write := func(path, text string, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(project, path), []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
	write("cxx-wrapper", `#!/bin/sh
for arg do
    if [ "$arg" = "-c" ]; then
        for unit do
            case "$unit" in
                *.cpp) printf 'compile %s\n' "${unit##*/}" >> "$CLIDE_TEST_LOG" ;;
            esac
        done
        exec "$CLIDE_TEST_CXX" "$@"
    fi
done
printf 'link\n' >> "$CLIDE_TEST_LOG"
exec "$CLIDE_TEST_CXX" "$@"
`, 0o755)
	t.Setenv("CLIDE_TEST_LOG", log)
	t.Setenv("CLIDE_TEST_CXX", compiler)
	t.Setenv("CXX", wrapper)
	write("src/main.cpp", "int helper(); int main() { return helper() == 7 ? 0 : 1; }\n", 0o644)
	write("src/helper.cpp", "#include \"helper values #$.hpp\"\nint helper() { return answer; }\n", 0o644)
	write("include/helper values #$.hpp", "constexpr int answer = 7;\n", 0o644)

	build := func(want, calls string) {
		t.Helper()
		write("compiler.log", "", 0o644)
		out := runCLI(t, binary, project, 0, "build")
		if !strings.Contains(out, want) {
			t.Fatalf("build output %q doesn't contain %q", out, want)
		}
		data, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != calls {
			t.Fatalf("compiler calls = %q; want %q", data, calls)
		}
	}
	build("Built:", "compile helper.cpp\ncompile main.cpp\nlink\n")
	build("Up to date:", "")
	write("include/helper values #$.hpp", "constexpr int answer = 8;\n", 0o644)
	build("Built:", "compile helper.cpp\nlink\n")
	write("src/main.cpp", "int helper(); int main() { return helper() == 8 ? 0 : 1; }\n", 0o644)
	build("Built:", "compile main.cpp\nlink\n")

	runCLI(t, binary, project, 0, "configure", "--link-flag=-pthread")
	build("Built:", "link\n")
	runCLI(t, binary, project, 0, "configure", "--compile-flag=-g")
	build("Built:", "compile helper.cpp\ncompile main.cpp\nlink\n")
	build("Up to date:", "")
	runCLI(t, binary, project, 0, "run", "--no-build")
}
