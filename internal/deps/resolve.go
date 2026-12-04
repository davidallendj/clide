package deps

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strings"
)

func validateRequirements(requirements map[string]string) error {
	for _, name := range Names(requirements) {
		if !ValidName(name) {
			return fmt.Errorf("invalid dependency name %q", name)
		}
		if _, err := constraint(requirements[name]); err != nil {
			return fmt.Errorf("dependency %s: %w", name, err)
		}
	}
	return nil
}

type requirement struct {
	request, from string
}

func requirements(roots map[string]string, pins map[string]Release) map[string][]requirement {
	all := make(map[string][]requirement)
	for name, request := range roots {
		all[name] = []requirement{{request, "project"}}
	}
	for _, parent := range Names(pins) {
		pin := pins[parent]
		for name, request := range pin.Dependencies {
			all[name] = append(all[name], requirement{request, parent + "@" + pin.Version})
		}
	}
	return all
}

func accepts(needs []requirement, v string) bool {
	release, err := parseVersion(v)
	if err != nil {
		return false
	}
	for _, need := range needs {
		match, err := constraint(need.request)
		if err != nil || !match(release) {
			return false
		}
	}
	return true
}

type conflict struct{ message string }

func (c conflict) Error() string { return c.message }

func cannotResolve(name string, needs []requirement, cause error) error {
	var parts []string
	for _, need := range needs {
		parts = append(parts, need.from+" requires "+need.request)
	}
	msg := fmt.Sprintf("cannot resolve %s (%s)", name, strings.Join(parts, "; "))
	if cause != nil {
		msg += ": " + cause.Error()
	}
	return conflict{msg}
}

// ResolveGraph prefers unchanged pins, and backtracks when a package version
// introduces incompatible requirements. Only a complete graph is saved.
func (c Client) ResolveGraph(ctx context.Context, roots map[string]string, old *Lock, update []string) (*Lock, error) {
	if err := validateRequirements(roots); err != nil {
		return nil, err
	}
	r := resolver{
		client: c, indexes: make(map[string][]string), releases: make(map[string]releaseResult),
		old: old, update: make(map[string]bool),
	}
	var refresh func(string)
	refresh = func(name string) {
		if r.update[name] {
			return
		}
		r.update[name] = true
		for dep := range old.Packages[name].Dependencies {
			refresh(dep)
		}
	}
	for _, name := range update {
		refresh(name)
	}
	pins, err := r.solve(ctx, roots, make(map[string]Release))
	if err != nil {
		return nil, err
	}
	lock := c.NewLock()
	lock.Packages = pins
	return lock, c.Check(lock, roots)
}

type releaseResult struct {
	pin Release
	err error
}

type resolver struct {
	client   Client
	old      *Lock
	update   map[string]bool
	indexes  map[string][]string
	releases map[string]releaseResult
	steps    int
}

func (r *resolver) solve(ctx context.Context, roots map[string]string, selected map[string]Release) (map[string]Release, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.steps++
	if r.steps > 10000 || len(selected) > 512 {
		return nil, fmt.Errorf("dependency graph exceeded resolution limits; narrow the requested versions")
	}
	needs := requirements(roots, selected)
	var next string
	for _, name := range Names(needs) {
		if pin, ok := selected[name]; ok {
			if !accepts(needs[name], pin.Version) {
				return nil, cannotResolve(name, needs[name], fmt.Errorf("tried %s", pin.Version))
			}
		} else if next == "" {
			next = name
		}
	}
	if next == "" {
		if _, err := linkOrder(roots, selected); err != nil {
			return nil, conflict{err.Error()}
		}
		return maps.Clone(selected), nil
	}
	var reason error
	try := func(pin Release) (map[string]Release, error) {
		selected[next] = pin
		pins, err := r.solve(ctx, roots, selected)
		delete(selected, next)
		var rejected conflict
		if errors.As(err, &rejected) {
			if reason == nil {
				reason = err
			}
			return nil, nil
		}
		return pins, err
	}
	old := r.old.Packages[next]
	sameRegistry := r.client.SameRegistry(r.old)
	preferOld := old.Version != "" && sameRegistry && r.old.Target == r.client.Target &&
		!r.update[next] && accepts(needs[next], old.Version)
	if preferOld {
		if pins, err := try(old); pins != nil || err != nil {
			return pins, err
		}
	}
	candidates, err := r.candidates(ctx, next, needs[next])
	if err != nil {
		return nil, err
	}
	for _, v := range candidates {
		if !accepts(needs[next], v) || (preferOld && v == old.Version) {
			continue
		}
		key := next + "@" + v
		result, seen := r.releases[key]
		if !seen {
			want := ""
			if sameRegistry && old.Version == v {
				want = old.SHA256
			}
			result.pin, result.err = r.client.release(ctx, next, v, want)
			r.releases[key] = result
		}
		if result.err != nil {
			var unavailable unavailableRelease
			if !errors.As(result.err, &unavailable) {
				return nil, result.err
			}
			if reason == nil {
				reason = result.err
			}
			continue
		}
		if pins, err := try(result.pin); pins != nil || err != nil {
			return pins, err
		}
	}
	if _, nested := reason.(conflict); nested {
		return nil, reason
	}
	return nil, cannotResolve(next, needs[next], reason)
}

func (r *resolver) candidates(ctx context.Context, name string, needs []requirement) ([]string, error) {
	for _, need := range needs {
		if _, err := parseVersion(need.request); err == nil {
			return []string{need.request}, nil
		}
	}
	if index, exists := r.indexes[name]; exists {
		return index, nil
	}
	index, err := r.client.versions(ctx, name)
	var status *registryStatus
	if errors.As(err, &status) && status.code == http.StatusNotFound {
		err = nil
	}
	if err == nil {
		r.indexes[name] = index
	}
	return index, err
}

// LinkOrder returns reachable packages with dependents before their dependencies,
// including when two packages share a static library.
func (l *Lock) LinkOrder(roots map[string]string) ([]string, error) {
	return linkOrder(roots, l.Packages)
}

func linkOrder(roots map[string]string, pins map[string]Release) ([]string, error) {
	var ordered, stack []string
	seen := make(map[string]bool)
	active := make(map[string]bool)
	var visit func(string) error
	visit = func(name string) error {
		if active[name] {
			return fmt.Errorf("dependency cycle: %s -> %s", strings.Join(stack, " -> "), name)
		}
		if seen[name] {
			return nil
		}
		pin, ok := pins[name]
		if !ok {
			return fmt.Errorf("dependency %s is not pinned", name)
		}
		active[name] = true
		stack = append(stack, name)
		deps := Names(pin.Dependencies)
		for i := len(deps) - 1; i >= 0; i-- {
			dep := deps[i]
			if pins[dep].Kind == Executable {
				return fmt.Errorf("%s depends on executable %s; tools must be direct dependencies", name, dep)
			}
			if err := visit(dep); err != nil {
				return err
			}
		}
		active[name] = false
		stack = stack[:len(stack)-1]
		seen[name] = true
		ordered = append(ordered, name)
		return nil
	}
	names := Names(roots)
	for i := len(names) - 1; i >= 0; i-- {
		if err := visit(names[i]); err != nil {
			return nil, err
		}
	}
	for i, j := 0, len(ordered)-1; i < j; i, j = i+1, j-1 {
		ordered[i], ordered[j] = ordered[j], ordered[i]
	}
	return ordered, nil
}
