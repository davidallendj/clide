package resource

import (
	"fmt"
	"os"
)

func NewSourceFile(name string, path string, kwargs map[string]any) {
	// create new file in source directory with provided name
	template := []byte(fmt.Sprintf(`
	`))

	// process optional kwargs
	os.WriteFile(path+"/"+name+".cpp", template, 0o644)
}

// TODO: generate source based on header (?)
