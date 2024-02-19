package project

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v2"
)

type IProject interface {
	NewResource(params *NewResourceParams)
	Build(params *BuildParams)
	Clean(params *CleanParams)
	Run(params *RunParams)
}

// data structure for a single C/C++ project
type Project struct {
	Id           string `yaml:"id"`
	Name         string `yaml:"name"`
	Version      string `yaml:"version"`
	Path         string `yaml:"path"`
	BuildCmd     string `yaml:"build.command"`
	BuildPath    string `yaml:"build.path"`
	BuildFlags   string `yaml:"build.flags"`
	IncludeDirs  string `yaml:"include_directories"`
	LinkDirs     string `yaml:"link_directories"`
	LinkFlags    string `yaml:"link_flags"`
	CompilerPath string `yaml:"compiler_path"`
}

func New(name string, path string) (*Project, error) {
	// create new directory if it doesn't exist
	projectPath := filepath.Clean(path)
	err := os.MkdirAll(projectPath, os.ModePerm)
	if err != nil {
		return nil, fmt.Errorf("")
	}

	// create `include` and `src` directories
	os.MkdirAll(projectPath+"/include", os.ModePerm)
	os.MkdirAll(projectPath+"/src", os.ModePerm)

	// create a default `main.cpp` source file
	mainCpp := []byte(`
	#include <stdio.h>

	int main(int argc, char **argv){
		printf("Hello, world!");
		return 0;
	}
	`)
	err = os.WriteFile(projectPath+"/main.cpp", mainCpp, 0o644)
	if err != nil {

	}

	// create a default `CMakeLists.txt` file for project
	cmake := []byte(
		fmt.Sprintf(`
			cmake_minimum_required(VERSION 3.1...3.27)
			project(%s VERSION 1.0 LANGUAGES CXX)
			`, name),
	)
	err = os.WriteFile(projectPath+"/CMakeLists.txt", cmake, 0o644)
	// TODO: set default project name
	// TODO: set default build path relative to current directory
	// TODO: set default build params
	return nil, nil
}

func Load(path string) (*Project, error) {
	// marshal contents of project from YAML
	var p *Project
	return p, nil
}

func Save(path string, p *Project) error {
	// unmarshal contents into a YAML file
	yaml, err := yaml.Marshal(&p)
	if err != nil {
		return fmt.Errorf("could not marshal project to YAML: %v\n", err)
	}
	err = os.WriteFile(path, yaml, 0644)
	if err != nil {
		return fmt.Errorf("could write to file: %v\n", err)
	}

	return nil
}

// TODO: tools commands and arguments
// init, build, clean
