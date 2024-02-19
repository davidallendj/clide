package repository_test

import (
	"davidallendj/clide/internal/path"
	"davidallendj/clide/internal/repository"
	"os"

	"testing"
)

func TestInit(t *testing.T) {
	// test making and initializing a directory

	// make a new testing directory if it doesn't exist
	testPath := "/tmp/clide/tests/init"
	isValidPath := path.IsValid(testPath)
	if !isValidPath {
		os.MkdirAll(testPath, os.ModePerm)
	}

	// try initializing the test directory
	repo := repository.New()
	repo.Path = testPath
	err := repo.Init()
	if err != nil {
		t.Errorf("failed to initialize test repository: %v\n", err)
	}

	// remove the test directory
	err = os.RemoveAll(testPath)
	if err != nil {
		t.Errorf("failed to remove test directory: %v\n", err)
	}

}
