package project

import (
	"errors"
	"fmt"
	"os"
)

func (p *Project) Clean() error {
	path := p.Executable()
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("refusing to remove directory at executable path: %s", path)
	}
	return os.Remove(path)
}
