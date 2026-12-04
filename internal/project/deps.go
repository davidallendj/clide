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

func (p *Project) AddDependency(ctx context.Context, spec string) error {
	name, request, specified := strings.Cut(spec, "@")
	if !specified {
		request = "*"
	}
	desired := copyDependencies(p.Config.Dependencies)
	desired[name] = request
	return p.changeDependencies(ctx, desired, []string{name})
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
	next := c.NewLock()
	for name, selected := range old.Packages {
		if _, keeping := desired[name]; keeping && c.SameRegistry(old) && next.Target == old.Target {
			next.Packages[name] = selected
		}
	}
	for _, name := range resolve {
		var previous deps.Release
		if c.SameRegistry(old) {
			previous = old.Packages[name]
		}
		pin, err := c.Resolve(ctx, name, desired[name], previous)
		if err != nil {
			return fmt.Errorf("resolve %s: %w", name, err)
		}
		next.Packages[name] = pin
	}
	if err := c.Check(next, desired); err != nil {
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

func (p *Project) buildDependencies(ctx context.Context, temp string, stdout, stderr io.Writer) ([]string, []string, error) {
	lock, err := p.LockedDependencies()
	if err != nil {
		return nil, nil, err
	}
	var includes, libraries []string
	for _, name := range deps.Names(lock.Packages) {
		pin := lock.Packages[name]
		if pin.Kind == deps.Executable {
			continue
		}
		dir := filepath.Join(temp, "packages", name)
		output := filepath.Join(temp, "lib"+name+".a")
		b, artifact, err := p.prepareDependency(ctx, name, pin, dir, output, stdout, stderr)
		if err != nil {
			return nil, nil, fmt.Errorf("dependency %s: %w", name, err)
		}
		includes = append(includes, includeArgs(dir, b.Manifest.IncludeDirs)...)
		if artifact != "" {
			libraries = append(libraries, artifact)
		}
	}
	return includes, libraries, nil
}

func includeArgs(dir string, entries []string) []string {
	var args []string
	for _, entry := range entries {
		args = append(args, "-I", filepath.Join(dir, filepath.FromSlash(entry)))
	}
	return args
}

func (p *Project) prepareDependency(ctx context.Context, name string, pin deps.Release, dir, output string, stdout, stderr io.Writer) (*deps.Bundle, string, error) {
	b, err := p.DependencyClient().LockedBundle(ctx, name, pin)
	if err != nil {
		return nil, "", err
	}
	if err := b.Extract(dir); err != nil {
		return nil, "", err
	}
	switch pin.Mode {
	case "headers":
		return b, "", nil
	case "prebuilt":
		file := filepath.Join(dir, filepath.FromSlash(pin.Artifact))
		if pin.Kind == deps.StaticLibrary {
			if err := checkArchive(file); err != nil {
				return nil, "", err
			}
		}
		return b, file, nil
	case "source":
		err := p.buildSourcePackage(ctx, b.Manifest, dir, output, stdout, stderr)
		return b, output, err
	default:
		return nil, "", fmt.Errorf("unsupported package mode %q", pin.Mode)
	}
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

func (p *Project) buildSourcePackage(ctx context.Context, m deps.Manifest, dir, output string, stdout, stderr io.Writer) error {
	args := p.compileArgs()
	args = append(args, includeArgs(dir, m.IncludeDirs)...)
	args = append(args, includeArgs(dir, m.Build.IncludeDirs)...)
	var sources []string
	for _, file := range m.Build.Sources {
		sources = append(sources, filepath.Join(dir, filepath.FromSlash(file)))
	}
	run := func(program string, args ...string) error {
		cmd := exec.CommandContext(ctx, program, args...)
		cmd.Dir, cmd.Stdout, cmd.Stderr = p.Path, stdout, stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: %w", program, err)
		}
		return nil
	}
	if m.Kind == deps.Executable {
		args = append(args, sources...)
		args = append(args, p.Config.LinkFlags...)
		return run(p.compiler(), append(args, "-o", output)...)
	}
	// Keep objects in a separate directory from the extracted package.
	objects, err := os.MkdirTemp(filepath.Dir(output), ".objects-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(objects)
	arArgs := []string{"rcs", output}
	for i, source := range sources {
		object := filepath.Join(objects, fmt.Sprintf("%d.o", i))
		compile := append(append([]string(nil), args...), "-c", source, "-o", object)
		if err := run(p.compiler(), compile...); err != nil {
			return err
		}
		arArgs = append(arArgs, object)
	}
	return run("ar", arArgs...)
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
	_, executable, err := p.prepareDependency(ctx, name, pin, filepath.Join(temp, "package"), output, stdout, stderr)
	if err != nil {
		return fmt.Errorf("dependency %s: %w", name, err)
	}
	if err := os.Chmod(executable, 0o755); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = p.Path, stdin, stdout, stderr
	return cmd.Run()
}
