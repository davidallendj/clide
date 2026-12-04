package project

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func (p *Project) compiler() string {
	compiler := p.Config.Compiler
	if compiler == "" {
		compiler = os.Getenv("CXX")
	}
	if compiler == "" {
		compiler = "c++"
	}
	if !filepath.IsAbs(compiler) && strings.ContainsAny(compiler, pathSeparators()) {
		compiler = filepath.Join(p.Path, compiler)
	}
	return compiler
}

func (p *Project) compileArgs() []string {
	return append([]string{"-std=" + p.Config.Standard}, p.Config.CompileFlags...)
}

func (p *Project) Build(ctx context.Context, stdout, stderr io.Writer) error {
	var sources []string
	err := filepath.WalkDir(filepath.Join(p.Path, "src"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			switch filepath.Ext(path) {
			case ".cpp", ".cc", ".cxx":
				sources = append(sources, path)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("find C++ sources: %w", err)
	}
	if len(sources) == 0 {
		return fmt.Errorf("no C++ sources in %s", filepath.Join(p.Path, "src"))
	}

	output := p.Executable()
	dir := filepath.Dir(output)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	temp, err := os.MkdirTemp(dir, ".clide-build-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	binDir := filepath.Join(temp, "bin")
	if err := os.Mkdir(binDir, 0o755); err != nil {
		return err
	}
	binary := filepath.Join(binDir, filepath.Base(output))
	includes, libraries, err := p.buildDependencies(ctx, temp, stdout, stderr)
	if err != nil {
		return err
	}
	args := append(p.compileArgs(), "-I", "include")
	args = append(args, includes...)
	args = append(args, sources...)
	args = append(args, libraries...)
	args = append(args, p.Config.LinkFlags...)
	args = append(args, "-o", binary)
	compiler := p.compiler()
	cmd := exec.CommandContext(ctx, compiler, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = p.Path, stdout, stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("compile %s with %s: %w", p.Config.Name, compiler, err)
	}
	return os.Rename(binary, output)
}

func pathSeparators() string {
	if filepath.Separator == '\\' {
		return `/\`
	}
	return "/"
}
