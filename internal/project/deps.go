package project

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"davidallendj/clide/internal/deps"
)

func (p *Project) DependencyClient() deps.Client {
	return deps.Client{ProjectDir: p.Path, Registry: p.Config.Registry, Target: deps.HostTarget(p.Config.ABI)}
}

func (p *Project) LockedDependencies() (*deps.Lock, error) {
	c := p.DependencyClient()
	lock, err := c.ReadLock()
	if err != nil {
		return nil, err
	}
	return lock, c.Check(lock, p.Config.Dependencies)
}

func (p *Project) AddDependencies(ctx context.Context, specs []string) error {
	desired := copyDependencies(p.Config.Dependencies)
	seen := make(map[string]bool)
	names := make([]string, 0, len(specs))
	for _, spec := range specs {
		name, request, specified := strings.Cut(spec, "@")
		if seen[name] {
			return fmt.Errorf("duplicate dependency %q", name)
		}
		seen[name] = true
		if !specified {
			request = "*"
		}
		desired[name] = request
		names = append(names, name)
	}
	return p.changeDependencies(ctx, desired, names)
}

func (p *Project) RemoveDependency(ctx context.Context, name string) error {
	desired := copyDependencies(p.Config.Dependencies)
	if _, ok := desired[name]; !ok {
		return fmt.Errorf("dependency %q is not configured", name)
	}
	delete(desired, name)
	return p.changeDependencies(ctx, desired, nil)
}

func (p *Project) UpdateDependencies(ctx context.Context, name string) error {
	targets := deps.Names(p.Config.Dependencies)
	if name != "" {
		if _, ok := p.Config.Dependencies[name]; !ok {
			return fmt.Errorf("dependency %q is not configured", name)
		}
		targets = []string{name}
	}
	return p.changeDependencies(ctx, p.Config.Dependencies, targets)
}

func copyDependencies(original map[string]string) map[string]string {
	out := make(map[string]string, len(original))
	maps.Copy(out, original)
	return out
}

func (p *Project) changeDependencies(ctx context.Context, desired map[string]string, resolve []string) error {
	c := p.DependencyClient()
	old, err := c.ReadLock()
	if err != nil {
		return err
	}
	next, err := c.ResolveGraph(ctx, desired, old, resolve)
	if err != nil {
		return err
	}
	if maps.Equal(p.Config.Dependencies, desired) {
		return c.SaveLock(next)
	}
	original := p.Config.Dependencies
	p.Config.Dependencies = desired
	if err := p.Save(); err != nil {
		p.Config.Dependencies = original
		return err
	}
	if err := c.SaveLock(next); err != nil {
		p.Config.Dependencies = original
		return errors.Join(err, p.Save())
	}
	return nil
}

type dependencyInputs struct {
	includes, archives, system, hostKeys []string
}

func gatherInputs(order []string, all map[string]dependencyInputs) dependencyInputs {
	var result dependencyInputs
	for _, name := range order {
		input := all[name]
		result.includes = append(result.includes, input.includes...)
		result.archives = append(result.archives, input.archives...)
		result.system = append(result.system, input.system...)
		result.hostKeys = append(result.hostKeys, input.hostKeys...)
	}
	return result
}

func (p *Project) buildDependencies(ctx context.Context, compiler tool, cache string, stdout, stderr io.Writer) (dependencyInputs, error) {
	lock, err := p.LockedDependencies()
	if err != nil {
		return dependencyInputs{}, err
	}
	roots := copyDependencies(p.Config.Dependencies)
	for name := range roots {
		if lock.Packages[name].Kind == deps.Executable {
			delete(roots, name)
		}
	}
	return p.prepareLibraries(ctx, compiler, cache, lock, roots, p.IsSharedLibrary(), stdout, stderr)
}

func (p *Project) prepareLibraries(ctx context.Context, compiler tool, cache string, lock *deps.Lock, roots map[string]string, pic bool, stdout, stderr io.Writer) (dependencyInputs, error) {
	order, err := lock.LinkOrder(roots)
	if err != nil {
		return dependencyInputs{}, err
	}
	prepared := make(map[string]dependencyInputs)
	for i := len(order) - 1; i >= 0; i-- {
		name := order[i]
		pin := lock.Packages[name]
		dir := filepath.Join(cache, "packages", pin.SHA256)
		b, err := p.DependencyClient().LockedBundle(ctx, name, pin)
		if err == nil && pin.Mode != "pkg-config" {
			err = materializePackage(dir, b.Extract)
		}
		if err != nil {
			return dependencyInputs{}, fmt.Errorf("dependency %s: %w", name, err)
		}
		input := dependencyInputs{includes: includeArgs(dir, b.Manifest.IncludeDirs), system: libraryFlags(b.Manifest.SystemLibraries)}
		switch pin.Mode {
		case "pkg-config":
			input, err = p.systemInputs(ctx, b.Manifest.PkgConfig)
			if err != nil {
				return dependencyInputs{}, fmt.Errorf("dependency %s: %w", name, err)
			}
		case "prebuilt":
			artifact := filepath.Join(dir, filepath.FromSlash(pin.Artifact))
			if err := checkArchive(artifact); err != nil {
				return dependencyInputs{}, fmt.Errorf("dependency %s: %w", name, err)
			}
			input.archives = []string{artifact}
		case "source":
			closure, err := lock.LinkOrder(pin.Dependencies)
			if err != nil {
				return dependencyInputs{}, err
			}
			buildDir := filepath.Join(cache, "libraries", pin.SHA256)
			inherited := gatherInputs(closure, prepared)
			archive, err := p.buildSourceLibrary(ctx, b.Manifest, compiler, dir, buildDir, inherited, pic, stdout, stderr)
			if err != nil {
				return dependencyInputs{}, fmt.Errorf("dependency %s: %w", name, err)
			}
			input.archives = []string{archive}
		}
		prepared[name] = input
	}
	return gatherInputs(order, prepared), nil
}

func libraryFlags(libraries []string) []string {
	var flags []string
	for _, library := range libraries {
		flags = append(flags, "-l"+library)
	}
	return flags
}

func includeArgs(dir string, entries []string) []string {
	var args []string
	for _, entry := range entries {
		args = append(args, "-I", filepath.Join(dir, filepath.FromSlash(entry)))
	}
	return args
}

func checkArchive(file string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	var magic [8]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil || string(magic[:]) != "!<arch>\n" {
		return fmt.Errorf("%s is not a regular static library archive", filepath.Base(file))
	}
	return nil
}

func (p *Project) sourcePackageArgs(m deps.Manifest, dir string) ([]string, []string) {
	args := p.compileArgs()
	args = append(args, includeArgs(dir, m.IncludeDirs)...)
	args = append(args, includeArgs(dir, m.Build.IncludeDirs)...)
	var sources []string
	for _, file := range m.Build.Sources {
		sources = append(sources, filepath.Join(dir, filepath.FromSlash(file)))
	}
	return args, sources
}

func (p *Project) buildSourceLibrary(ctx context.Context, m deps.Manifest, compiler tool, dir, buildDir string, inherited dependencyInputs, pic bool, stdout, stderr io.Writer) (string, error) {
	args, sources := p.sourcePackageArgs(m, dir)
	args = append(args, inherited.includes...)
	if pic {
		args = append(args, "-fPIC")
	}
	objects, err := p.compileUnits(ctx, compiler, filepath.Join(buildDir, "objects"), sources, args, fingerprint(inherited.hostKeys), stdout, stderr)
	if err != nil {
		return "", err
	}
	ar, err := buildTool("ar")
	if err != nil {
		return "", err
	}
	archive := filepath.Join(buildDir, "lib"+m.Name+".a")
	key, err := productKey(ar, []string{"rcs"}, objects)
	if err != nil {
		return "", err
	}
	return archive, makeProduct(archive, key, func(temp string) error {
		return runTool(ctx, p.Path, ar, stdout, stderr, append([]string{"rcs", temp}, objects...)...)
	})
}

func (p *Project) ExecDependency(ctx context.Context, name string, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	lock, err := p.LockedDependencies()
	if err != nil {
		return err
	}
	pin, ok := lock.Packages[name]
	if !ok || pin.Kind != deps.Executable {
		return fmt.Errorf("dependency %q is not a locked executable", name)
	}
	temp, err := os.MkdirTemp("", "clide-tool-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	output := filepath.Join(temp, name)
	if runtime.GOOS == "windows" {
		output += ".exe"
	}
	dir := filepath.Join(temp, "package")
	bundle, err := p.DependencyClient().LockedBundle(ctx, name, pin)
	if err == nil {
		err = bundle.Extract(dir)
	}
	if err != nil {
		return fmt.Errorf("dependency %s: %w", name, err)
	}
	executable := output
	if pin.Mode == "prebuilt" {
		executable = filepath.Join(dir, filepath.FromSlash(pin.Artifact))
	} else {
		compiler, err := buildTool(p.compiler())
		if err != nil {
			return err
		}
		flags, sources := p.sourcePackageArgs(bundle.Manifest, dir)
		cache := filepath.Join(filepath.Dir(p.OutputPath()), buildCache)
		input, err := p.prepareLibraries(ctx, compiler, cache, lock, pin.Dependencies, false, stdout, stderr)
		if err != nil {
			return err
		}
		flags = append(flags, input.includes...)
		flags = append(flags, sources...)
		flags = append(flags, input.archives...)
		flags = append(flags, libraryFlags(bundle.Manifest.SystemLibraries)...)
		flags = append(flags, input.system...)
		flags = append(flags, p.Config.LinkFlags...)
		if err := runTool(ctx, p.Path, compiler, stdout, stderr, append(flags, "-o", output)...); err != nil {
			return fmt.Errorf("dependency %s: %w", name, err)
		}
	}
	if err := os.Chmod(executable, 0o755); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = p.Path, stdin, stdout, stderr
	return cmd.Run()
}
