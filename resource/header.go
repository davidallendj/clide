package resource

import (
	"fmt"
	"os"
)

func NewHeaderFile(name string, path string, kwargs map[string]any) {
	// create new file in include directory with provided name
	template := []byte(fmt.Sprintf(`
	#ifndef %s_HPP_
	#define %s_HPP_

	class %s {

	};

	#endif
	`, name, name, name))
	os.WriteFile(path+"/"+name+".hpp", template, 0o644)

	// process optional kwargs
}
