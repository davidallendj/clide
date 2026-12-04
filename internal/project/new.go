package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

var resourceName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

func (p *Project) NewResource(kind, name string) error {
	if !resourceName.MatchString(name) {
		return fmt.Errorf("invalid resource name %q: start with a letter and use only letters, digits, or underscores", name)
	}
	header := filepath.Join(p.Path, "include", name+".hpp")
	source := filepath.Join(p.Path, "src", name+".cpp")
	headerText := "#pragma once\n"
	if kind == "class" {
		headerText += fmt.Sprintf("\nclass %s {\n};\n", name)
	}
	switch kind {
	case "header":
		return writeNewFile(header, headerText)
	case "source":
		return writeNewFile(source, "\n")
	case "class":
		if err := writeNewFile(header, headerText); err != nil {
			return err
		}
		if err := writeNewFile(source, fmt.Sprintf("#include \"%s.hpp\"\n", name)); err != nil {
			return errors.Join(err, os.Remove(header))
		}
		return nil
	default:
		return fmt.Errorf("unknown resource type %q", kind)
	}
}

func writeNewFile(path, content string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, writeErr := f.WriteString(content)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}
