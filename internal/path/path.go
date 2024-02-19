package path

import (
	"fmt"
	"os"
	"path/filepath"
)

func Exists(path string) bool {
	if _, err := os.Stat(path); err == nil {
		return true
	}
	return false
}

func GetCurrentWorkingDirectory() (string, error) {
	// get current directory path instead
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("could not get current working directory: %v", err)
	}
	return filepath.Dir(exePath), nil
}

func IsValid(path string) bool {
	// Check if file already exists
	if Exists(path) {
		return true
	}

	// Attempt to create it
	var d []byte
	if err := os.WriteFile(path, d, 0644); err == nil {
		os.Remove(path) // And delete it
		return true
	}
	return false
}
