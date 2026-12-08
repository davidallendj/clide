package project

import (
	"davidallendj/clide/internal/config"
	"davidallendj/clide/internal/deps"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
)

const Manifest = "clide.yaml"

var (
	projectName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)
	cppStandard = regexp.MustCompile(`^(c|gnu)\+\+[A-Za-z0-9]+$`)
)

type Project struct {
	Path   string
	Config config.Config
}

func New(name, workspace string) (*Project, error) {
	p := &Project{
		Path:   filepath.Join(workspace, name),
		Config: config.Config{Name: name, Standard: "c++17"},
	}
	if err := p.validate(); err != nil {
		return nil, err
	}
	if err := os.Mkdir(p.Path, 0o755); err != nil {
		return nil, fmt.Errorf("create project directory: %w", err)
	}
	for _, dir := range []string{"src", "include"} {
		if err := os.Mkdir(filepath.Join(p.Path, dir), 0o755); err != nil {
			return nil, err
		}
	}
	for _, file := range []struct{ name, content string }{
		{"src/main.cpp", "#include <iostream>\n\nint main() {\n    std::cout << \"Hello, world!\\n\";\n}\n"},
		{"CMakeLists.txt", fmt.Sprintf(`cmake_minimum_required(VERSION 3.16)
project(%[1]s LANGUAGES CXX)

file(GLOB_RECURSE CLIDE_SOURCES CONFIGURE_DEPENDS "src/*.cpp" "src/*.cc" "src/*.cxx")
add_executable(clide_app ${CLIDE_SOURCES})
set_target_properties(clide_app PROPERTIES OUTPUT_NAME "%[1]s" CXX_STANDARD 17 CXX_STANDARD_REQUIRED YES CXX_EXTENSIONS NO)
target_include_directories(clide_app PRIVATE include)
`, name)},
		{".gitignore", "/build/\n/.clide-deps/\n"},
	} {
		if err := os.WriteFile(filepath.Join(p.Path, file.name), []byte(file.content), 0o644); err != nil {
			return nil, err
		}
	}
	if err := p.Save(); err != nil {
		return nil, err
	}
	return p, nil
}

func Load(path string) (*Project, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	cfg, err := config.Load(filepath.Join(path, Manifest))
	if err != nil {
		return nil, err
	}
	p := &Project{Path: path, Config: cfg}
	return p, p.validate()
}

func (p *Project) Save() error {
	if err := p.validate(); err != nil {
		return err
	}
	return config.Save(filepath.Join(p.Path, Manifest), p.Config)
}

func (p *Project) validate() error {
	switch p.Config.Kind {
	case "", "executable":
	case "shared-library":
		if runtime.GOOS != "linux" {
			return fmt.Errorf("shared-library projects currently require Linux")
		}
	default:
		return fmt.Errorf("unknown project kind %q (use executable or shared-library)", p.Config.Kind)
	}
	if !projectName.MatchString(p.Config.Name) {
		return fmt.Errorf("invalid project name %q: start with a letter and use only letters, digits, underscores, or hyphens", p.Config.Name)
	}
	if !cppStandard.MatchString(p.Config.Standard) {
		return fmt.Errorf("invalid C++ standard %q (example: c++20)", p.Config.Standard)
	}
	if p.Config.Registry != "" {
		if err := deps.ValidateRegistry(p.Config.Registry); err != nil {
			return err
		}
	}
	if p.Config.ABI != "" && !deps.ValidABI(p.Config.ABI) {
		return fmt.Errorf("invalid ABI label %q", p.Config.ABI)
	}
	return nil
}

func (p *Project) IsSharedLibrary() bool { return p.Config.Kind == "shared-library" }

func (p *Project) OutputPath() string {
	name := p.Config.Name
	if p.IsSharedLibrary() {
		name = "lib" + name + ".so"
	} else if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(p.Path, "build", name)
}
