package project

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"davidallendj/clide/internal/deps"
)

func (p *Project) BuildTargets(ctx context.Context, name string, stdout, stderr io.Writer) error {
	targets := p.Config.Targets
	names := deps.Names(targets)
	if name != "" {
		names = []string{name}
	}
	built := map[string]string{}
	active := map[string]bool{}
	generated := map[string]bool{}
	outputs := map[string]string{}
	for _, name := range deps.Names(p.Config.Generators) {
		out := p.Config.Generators[name].Output
		if !filepath.IsLocal(out) || filepath.Clean(out) != out || !strings.HasPrefix(out, filepath.Join("build", "generated")+string(filepath.Separator)) {
			return fmt.Errorf("generator %s output must be under build/generated/", name)
		}
		if other, ok := outputs[out]; ok {
			return fmt.Errorf("generators %s and %s share output %s", other, name, out)
		}
		outputs[out] = name
	}
	generating := map[string]bool{}
	var generate func(string) error
	generate = func(rule string) error {
		if generated[rule] {
			return nil
		}
		if generating[rule] {
			return fmt.Errorf("generator dependency cycle at %s", rule)
		}
		generating[rule] = true
		for _, input := range p.Config.Generators[rule].Inputs {
			if producer, ok := outputs[filepath.Clean(input)]; ok {
				if err := generate(producer); err != nil {
					return err
				}
			}
		}
		if err := p.generate(ctx, rule, stdout, stderr); err != nil {
			return fmt.Errorf("generator %s: %w", rule, err)
		}
		delete(generating, rule)
		generated[rule] = true
		return nil
	}
	var visit func(string) error
	visit = func(name string) error {
		if active[name] {
			return fmt.Errorf("target dependency cycle at %s", name)
		}
		if built[name] != "" {
			return nil
		}
		t, ok := targets[name]
		if !ok || !projectName.MatchString(name) {
			return fmt.Errorf("unknown or invalid target %q", name)
		}
		active[name] = true
		for _, dep := range t.DependsOn {
			if targets[dep].Kind != "static-library" {
				return fmt.Errorf("target %s: dependency %s must be a static-library target", name, dep)
			}
			if err := visit(dep); err != nil {
				return err
			}
		}
		for _, rule := range t.Generate {
			if err := generate(rule); err != nil {
				return err
			}
		}
		// Reverse postorder puts dependent archives before the archives
		// supplying their symbols, even for a shared dependency.
		var archives []string
		seen := map[string]bool{}
		var collect func(string)
		collect = func(dep string) {
			if seen[dep] {
				return
			}
			seen[dep] = true
			children := targets[dep].DependsOn
			for i := len(children) - 1; i >= 0; i-- {
				collect(children[i])
			}
			archives = append(archives, built[dep])
		}
		for i := len(t.DependsOn) - 1; i >= 0; i-- {
			collect(t.DependsOn[i])
		}
		for i, j := 0, len(archives)-1; i < j; i, j = i+1, j-1 {
			archives[i], archives[j] = archives[j], archives[i]
		}
		path, changed, err := p.buildTarget(ctx, name, archives, stdout, stderr)
		if err != nil {
			return fmt.Errorf("target %s: %w", name, err)
		}
		delete(active, name)
		built[name] = path
		if changed {
			fmt.Fprintln(stdout, "Built:", path)
		} else {
			fmt.Fprintln(stdout, "Up to date:", path)
		}
		return nil
	}
	for _, name := range names {
		if err := visit(name); err != nil {
			return err
		}
	}
	return nil
}

func (p *Project) generate(ctx context.Context, name string, stdout, stderr io.Writer) error {
	g, ok := p.Config.Generators[name]
	if !ok || len(g.Command) == 0 || len(g.Inputs) == 0 {
		return fmt.Errorf("expected a declared command and at least one input")
	}
	if !strings.Contains(strings.Join(g.Command[1:], "\x00"), "{output}") {
		return fmt.Errorf("command must pass {output} as an argument")
	}
	program := g.Command[0]
	if !filepath.IsAbs(program) && strings.ContainsAny(program, pathSeparators()) {
		program = filepath.Join(p.Path, program)
	}
	driver, err := buildTool(program)
	if err != nil {
		return err
	}
	inputs := make([]string, 0, len(g.Inputs))
	for _, input := range g.Inputs {
		if !filepath.IsLocal(input) {
			return fmt.Errorf("invalid project-relative input %q", input)
		}
		inputs = append(inputs, filepath.Join(p.Path, input))
	}
	key, err := productKey(driver, g.Command, inputs)
	if err != nil {
		return err
	}
	output := filepath.Join(p.Path, g.Output)
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return err
	}
	return makeProduct(output, key, func(temp string) error {
		var args []string
		for _, arg := range g.Command[1:] {
			args = append(args, strings.ReplaceAll(arg, "{output}", temp))
		}
		return runTool(ctx, p.Path, driver, stdout, stderr, args...)
	})
}

func (p *Project) TargetOutput(name string) (string, error) {
	t, ok := p.Config.Targets[name]
	if !ok || !projectName.MatchString(name) {
		return "", fmt.Errorf("unknown or invalid target %q", name)
	}
	filename := name
	switch t.Kind {
	case "executable":
		if runtime.GOOS == "windows" {
			filename += ".exe"
		}
	case "static-library":
		filename = "lib" + name + ".a"
	case "shared-library":
		if runtime.GOOS != "linux" {
			return "", fmt.Errorf("shared libraries require Linux")
		}
		filename = "lib" + name + ".so"
	default:
		return "", fmt.Errorf("invalid kind %q", t.Kind)
	}
	return filepath.Join(p.Path, "build", "targets", name, filename), nil
}

func (p *Project) buildTarget(ctx context.Context, name string, archives []string, stdout, stderr io.Writer) (string, bool, error) {
	t := p.Config.Targets[name]
	output, err := p.TargetOutput(name)
	if err != nil {
		return "", false, err
	}
	cxx, err := buildTool(p.compiler())
	if err != nil {
		return "", false, err
	}
	var cc tool
	cache := filepath.Join(p.Path, "build", buildCache, "targets", name)
	proj := *p
	proj.Config.Kind = t.Kind
	if runtime.GOOS == "linux" && t.Kind == "static-library" {
		proj.Config.Kind = "shared-library"
	}
	deps, err := proj.buildDependencies(ctx, cxx, cache, stdout, stderr)
	if err != nil {
		return "", false, err
	}
	var objects []string
	seen := map[string]bool{}
	for i, g := range t.Groups {
		for _, source := range g.Sources {
			if !filepath.IsLocal(source) || seen[filepath.Clean(source)] {
				return "", false, fmt.Errorf("invalid or duplicate source %q", source)
			}
			seen[filepath.Clean(source)] = true
			driver, flags := cxx, p.compileArgs()
			switch filepath.Ext(source) {
			case ".cpp", ".cc", ".cxx":
			case ".c", ".S":
				if cc.path == "" {
					program := os.Getenv("CC")
					if program == "" {
						program = "cc"
					}
					cc, err = buildTool(program)
					if err != nil {
						return "", false, err
					}
				}
				driver, flags = cc, nil
			default:
				return "", false, fmt.Errorf("unsupported source type %q", source)
			}
			flags = append(flags, "-Iinclude", "-Ibuild/generated")
			flags = append(flags, deps.includes...)
			flags = append(flags, g.Flags...)
			if runtime.GOOS == "linux" && t.Kind != "executable" {
				flags = append(flags, "-fPIC")
			}
			result, err := p.compileUnits(ctx, driver, filepath.Join(cache, fmt.Sprint(i)), []string{filepath.Join(p.Path, source)}, flags, fingerprint(deps.hostKeys), stdout, stderr)
			if err != nil {
				return "", false, err
			}
			objects = append(objects, result...)
		}
	}
	if len(objects) == 0 {
		return "", false, fmt.Errorf("no sources")
	}
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return "", false, err
	}
	driver := cxx
	inputs := append(append(objects, archives...), deps.archives...)
	args := append(p.compileArgs(), inputs...)
	if t.Kind == "shared-library" {
		args = append(args, "-shared")
	}
	args = append(args, deps.system...)
	args = append(args, p.Config.LinkFlags...)
	args = append(args, t.LinkFlags...)
	if t.Kind == "static-library" {
		driver, err = buildTool("ar")
		if err != nil {
			return "", false, err
		}
		inputs, args = objects, []string{"rcs"}
	}
	key, err := productKey(driver, args, inputs)
	if err != nil {
		return "", false, err
	}
	changed := false
	err = makeProduct(output, fingerprint(key, deps.hostKeys), func(temp string) error {
		changed = true
		if t.Kind == "static-library" {
			return runTool(ctx, p.Path, driver, stdout, stderr, append([]string{"rcs", temp}, objects...)...)
		}
		return runTool(ctx, p.Path, driver, stdout, stderr, append(args, "-o", temp)...)
	})
	return output, changed, err
}
