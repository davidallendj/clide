package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Name         string               `yaml:"name"`
	Kind         string               `yaml:"kind,omitempty"`
	Compiler     string               `yaml:"compiler,omitempty"`
	Standard     string               `yaml:"standard"`
	CompileFlags []string             `yaml:"compile_flags,omitempty"`
	LinkFlags    []string             `yaml:"link_flags,omitempty"`
	Registry     string               `yaml:"registry,omitempty"`
	ABI          string               `yaml:"abi,omitempty"`
	Dependencies map[string]string    `yaml:"dependencies,omitempty"`
	Targets      map[string]Target    `yaml:"targets,omitempty"`
	Generators   map[string]Generator `yaml:"generators,omitempty"`
}

type Target struct {
	Kind      string        `yaml:"kind"`
	Groups    []SourceGroup `yaml:"groups"`
	DependsOn []string      `yaml:"depends_on,omitempty"`
	Generate  []string      `yaml:"generate,omitempty"`
	LinkFlags []string      `yaml:"link_flags,omitempty"`
}

type SourceGroup struct {
	Sources []string `yaml:"sources"`
	Flags   []string `yaml:"flags,omitempty"`
}

type Generator struct {
	Command []string `yaml:"command"`
	Inputs  []string `yaml:"inputs"`
	Output  string   `yaml:"output"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	cfg := Config{Standard: "c++17"}
	if err := yaml.UnmarshalStrict(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return cfg, nil
}

func Save(path string, cfg Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return WriteFile(path, data)
}

// WriteFile replaces a file by staging its contents in the same directory.
func WriteFile(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".clide-write-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
