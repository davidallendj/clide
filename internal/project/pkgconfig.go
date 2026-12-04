package project

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"unicode"
)

func (p *Project) systemInputs(ctx context.Context, modules []string) (dependencyInputs, error) {
	// Module names are validated by the manifest parser. Only locally installed
	// .pc files supply arguments; the registry can't supply flags or a command.
	query := func(action string) (string, error) {
		cmd := exec.CommandContext(ctx, "pkg-config", append([]string{action}, modules...)...)
		cmd.Dir = p.Path
		data, err := cmd.Output()
		if err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				return "", fmt.Errorf("pkg-config %s failed: %s; install the development packages or check PKG_CONFIG_PATH",
					strings.Join(modules, " "), strings.TrimSpace(string(exit.Stderr)))
			}
			return "", fmt.Errorf("run pkg-config for %s: %w", strings.Join(modules, " "), err)
		}
		return string(data), nil
	}
	versions, err := query("--modversion")
	if err != nil {
		return dependencyInputs{}, err
	}
	cflags, err := query("--cflags")
	if err != nil {
		return dependencyInputs{}, err
	}
	libs, err := query("--libs")
	if err != nil {
		return dependencyInputs{}, err
	}
	compile, err := splitFlags(cflags)
	if err != nil {
		return dependencyInputs{}, err
	}
	link, err := splitFlags(libs)
	if err != nil {
		return dependencyInputs{}, err
	}
	return dependencyInputs{
		includes: compile, system: link, hostKeys: []string{fingerprint(modules, versions, compile, link)},
	}, nil
}

// pkg-config emits shell-escaped words. Decode quoting, but never run a shell
// or perform expansions, variable substitution, or globbing.
func splitFlags(text string) ([]string, error) {
	var flags []string
	var word strings.Builder
	var quote rune
	active, escaped := false, false
	for _, r := range text {
		switch {
		case escaped:
			word.WriteRune(r)
			escaped = false
		case r == '\\' && quote != '\'':
			active, escaped = true, true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				word.WriteRune(r)
			}
		case r == '\'' || r == '"':
			active, quote = true, r
		case unicode.IsSpace(r):
			if active {
				flags = append(flags, word.String())
				word.Reset()
				active = false
			}
		default:
			active = true
			word.WriteRune(r)
		}
	}
	if quote != 0 || escaped {
		return nil, fmt.Errorf("unexpected quoting in pkg-config flags")
	}
	if active {
		flags = append(flags, word.String())
	}
	return flags, nil
}
