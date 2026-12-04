package deps

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"davidallendj/clide/internal/config"
)

const lockName = "clide.lock"

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

type Lock struct {
	Schema   int                `json:"schema"`
	Registry string             `json:"registry"`
	Target   Target             `json:"target"`
	Packages map[string]Release `json:"packages"`
}

func (c Client) NewLock() *Lock {
	return &Lock{Schema: 1, Registry: strings.TrimRight(c.Registry, "/"), Target: c.Target, Packages: make(map[string]Release)}
}

func (c Client) ReadLock() (*Lock, error) {
	f, err := os.Open(filepath.Join(c.ProjectDir, lockName))
	if errors.Is(err, os.ErrNotExist) {
		return c.NewLock(), nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := readLimited(f, maxJSON)
	if err != nil {
		return nil, err
	}
	var lock Lock
	if err := decodeJSON(data, &lock); err != nil {
		return nil, fmt.Errorf("parse %s: %w", lockName, err)
	}
	if lock.Schema != 1 || lock.Packages == nil {
		return nil, fmt.Errorf("invalid %s schema", lockName)
	}
	for name, pin := range lock.Packages {
		if !ValidName(name) || !sha256Hex.MatchString(pin.SHA256) {
			return nil, fmt.Errorf("invalid pin for %q in %s", name, lockName)
		}
		if _, err := parseVersion(pin.Version); err != nil {
			return nil, fmt.Errorf("%s: %w", lockName, err)
		}
		valid := pin.Kind == HeaderOnly && pin.Mode == "headers" && pin.Artifact == ""
		valid = valid || (pin.Kind == SystemLibrary && pin.Mode == "pkg-config" && pin.Artifact == "")
		if pin.Kind == StaticLibrary || pin.Kind == Executable {
			valid = (pin.Mode == "source" && pin.Artifact == "") || (pin.Mode == "prebuilt" && validPath(pin.Artifact))
		}
		if !valid {
			return nil, fmt.Errorf("invalid artifact selection for %q in %s", name, lockName)
		}
		if err := validateRequirements(pin.Dependencies); err != nil {
			return nil, fmt.Errorf("invalid dependencies for %s in %s: %w", name, lockName, err)
		}
	}
	return &lock, nil
}

func (c Client) SameRegistry(lock *Lock) bool {
	return lock.Registry == strings.TrimRight(c.Registry, "/")
}

func (c Client) Check(lock *Lock, requests map[string]string) error {
	if len(requests) > 0 && (!c.SameRegistry(lock) || c.Target != lock.Target) {
		return fmt.Errorf("%s was generated for registry %q and target %s; run clide deps update", lockName, lock.Registry, lock.Target)
	}
	order, err := lock.LinkOrder(requests)
	if err != nil {
		return fmt.Errorf("%s: %w; run clide deps update", lockName, err)
	}
	if len(order) != len(lock.Packages) {
		return fmt.Errorf("%s contains unused packages; run clide deps update", lockName)
	}
	all := requirements(requests, lock.Packages)
	for _, name := range Names(all) {
		if !accepts(all[name], lock.Packages[name].Version) {
			return fmt.Errorf("%w; run clide deps update", cannotResolve(name, all[name], nil))
		}
	}
	return nil
}

func (c Client) SaveLock(lock *Lock) error {
	data, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return err
	}
	if len(data)+1 > maxJSON {
		return fmt.Errorf("%s exceeds size limit", lockName)
	}
	return config.WriteFile(filepath.Join(c.ProjectDir, lockName), append(data, '\n'))
}

func Names[V any](packages map[string]V) []string {
	names := make([]string, 0, len(packages))
	for name := range packages {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
