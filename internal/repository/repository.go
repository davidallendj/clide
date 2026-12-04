package repository

import (
	"davidallendj/clide/internal/project"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const marker = ".clide"

func Init(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if err := os.Mkdir(filepath.Join(dir, marker), 0o755); err != nil {
		if !errors.Is(err, os.ErrExist) {
			return "", err
		}
		if ok, checkErr := hasMarker(dir, marker, true); checkErr != nil {
			return "", checkErr
		} else if !ok {
			return "", err
		}
	}
	return dir, nil
}

func FindWorkspace(start string) (string, error) {
	return find(start, marker, true)
}

func FindProject(start string) (string, error) {
	return find(start, project.Manifest, false)
}

func find(start, name string, directory bool) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		ok, err := hasMarker(dir, name, directory)
		if err != nil {
			return "", err
		}
		if ok {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no %s found at or above %s", name, start)
		}
		dir = parent
	}
}

func hasMarker(dir, name string, directory bool) (bool, error) {
	path := filepath.Join(dir, name)
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if (directory && !info.IsDir()) || (!directory && !info.Mode().IsRegular()) {
		return false, fmt.Errorf("unexpected file type for %s", path)
	}
	return true, nil
}

func Projects(workspace string) ([]string, error) {
	entries, err := os.ReadDir(workspace)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == marker {
			continue
		}
		ok, err := hasMarker(filepath.Join(workspace, entry.Name()), project.Manifest, false)
		if err != nil {
			return nil, err
		}
		if ok {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}
