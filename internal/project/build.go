package project

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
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

// Build returns whether the project output was linked.
func (p *Project) Build(ctx context.Context, stdout, stderr io.Writer) (bool, error) {
	var sources []string
	var headerPaths []string
	err := filepath.WalkDir(filepath.Join(p.Path, "src"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			switch filepath.Ext(path) {
			case ".cpp", ".cc", ".cxx":
				sources = append(sources, path)
			default:
				headerPaths = append(headerPaths, path)
			}
		}
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("find C++ sources: %w", err)
	}
	if len(sources) == 0 {
		return false, fmt.Errorf("no C++ sources in %s", filepath.Join(p.Path, "src"))
	}
	// A newly added header can shadow an older one without appearing in any
	// existing depfile; track the set of project headers as well.
	includeDir := filepath.Join(p.Path, "include")
	err = filepath.WalkDir(includeDir, func(path string, d fs.DirEntry, err error) error {
		if path == includeDir && os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if !d.IsDir() {
			headerPaths = append(headerPaths, path)
		}
		return nil
	})
	if err != nil {
		return false, err
	}

	compiler, err := buildTool(p.compiler())
	if err != nil {
		return false, fmt.Errorf("find C++ compiler: %w", err)
	}
	output := p.OutputPath()
	cache := filepath.Join(filepath.Dir(output), buildCache)
	dependencies, err := p.buildDependencies(ctx, compiler, cache, stdout, stderr)
	if err != nil {
		return false, err
	}
	compileFlags := append(p.compileArgs(), "-I", "include")
	if p.IsSharedLibrary() {
		compileFlags = append(compileFlags, "-fPIC")
	}
	compileFlags = append(compileFlags, dependencies.includes...)
	objects, err := p.compileUnits(ctx, compiler, filepath.Join(cache, "objects"), sources, compileFlags, fingerprint(headerPaths, dependencies.hostKeys), stdout, stderr)
	if err != nil {
		return false, err
	}
	inputs := append(objects, dependencies.archives...)
	// Preserve driver options such as -fsanitize that affect both stages.
	args := append(p.compileArgs(), inputs...)
	if p.IsSharedLibrary() {
		args = append(args, "-shared")
	}
	args = append(args, dependencies.system...)
	args = append(args, p.Config.LinkFlags...)
	key, err := productKey(compiler, args, inputs)
	if err != nil {
		return false, err
	}
	key = fingerprint(key, dependencies.hostKeys)
	linked := false
	err = makeProduct(output, key, func(temp string) error {
		linked = true
		if err := runTool(ctx, p.Path, compiler, stdout, stderr, append(args, "-o", temp)...); err != nil {
			return fmt.Errorf("link %s: %w", p.Config.Name, err)
		}
		return nil
	})
	return linked && err == nil, err
}

func pathSeparators() string {
	if filepath.Separator == '\\' {
		return `/\`
	}
	return "/"
}
