package repository

import (
	"davidallendj/clide/internal/config"
	"davidallendj/clide/internal/path"
	"davidallendj/clide/internal/project"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// data structure of repository to manage projects
type Repository struct {
	Id       string
	Path     string
	Projects []project.Project
	// TODO: ...configuration...
}

func New() *Repository {
	return &Repository{
		Path:     "",
		Projects: []project.Project{},
	}
}

func (r *Repository) NewProject(name string) (*project.Project, error) {
	// make sure there are no projects with name
	hasName := slices.ContainsFunc(r.Projects, func(p project.Project) bool { return p.Name == name })
	if hasName {
		return nil, fmt.Errorf("project with name already exists in this repository")
	}

	p, err := project.New(name, r.Path+"/"+name)
	if err != nil {
		return nil, fmt.Errorf("failed to create new project: %v", err)
	}
	r.Projects = append(r.Projects, *p)
	return p, nil
}

func (r *Repository) GetProjectByName(name string) *project.Project {
	index := slices.IndexFunc(r.Projects, func(p project.Project) bool { return p.Name == name })
	return &r.Projects[index]
}

// load repository details from path
func Load(repoPath string) (*Repository, error) {
	// if no arguments, then use current directory as arg
	if repoPath == "" {
		cwd, err := path.GetCurrentWorkingDirectory()
		if err != nil {
			return nil, fmt.Errorf("could not get current directory: %v\n", err)
		} else {
			repoPath = cwd
		}
	}

	// make sure the directory exists
	if !path.Exists(repoPath) {
		return nil, fmt.Errorf("path does not exists")
	}

	return &Repository{
		Path:     repoPath,
		Projects: LoadProjects(repoPath),
	}, nil
}

// TODO: implement loading projects as well
func LoadProjects(path string) []project.Project {
	return []project.Project{}
}

func Save(path string, r *Repository) error {
	return nil
}

// initialize a repository with params
func (r *Repository) Init() error {

	// check if path is empty
	if r.Path == "" {
		return fmt.Errorf("empty path")
	}

	// check to see if path is valid
	isValidPath := path.IsValid(r.Path)
	if !isValidPath {
		return fmt.Errorf("invalid path or already initialized")
	}

	// if valid, make directory with initial files
	newPath := filepath.Clean(r.Path) + "/.clide"
	err := os.MkdirAll(newPath, os.ModePerm)
	if err != nil {
		return fmt.Errorf("could not make init directory: %w", err)
	}

	// create the default config file in the new directory
	err = config.MakeDefaultConfig(newPath + "/config.yaml")
	if err != nil {
		return fmt.Errorf("could not make default config: %w", err)
	}
	return nil
}

func (r *Repository) IsInitialized() bool {
	// check for `.clide` directory at path
	return path.IsValid(filepath.Clean(r.Path) + "/.clide")
}
