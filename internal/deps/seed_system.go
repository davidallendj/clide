package deps

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const systemRecipeVersion = "1.0.0"

var systemCatalog = map[string]string{
	"libzip":         "libzip",
	"readline":       "readline",
	"sqlite-system":  "sqlite3",
	"libcurl-system": "libcurl",
	"qt6-widgets":    "Qt6Widgets",
	"gtk4":           "gtk4",
	"zlib":           "zlib",
	"libpng":         "libpng",
	"libxml2":        "libxml-2.0",
	"libuv":          "libuv",
}

func seedSystemPackages(dir string, selected map[string]bool, out io.Writer) error {
	for _, name := range Names(systemCatalog) {
		if len(selected) > 0 && !selected[name] {
			continue
		}
		label := name + "@" + systemRecipeVersion
		dest := filepath.Join(dir, name, systemRecipeVersion+".zip")
		if _, err := os.Lstat(dest); err == nil {
			fmt.Fprintln(out, "Already published:", label)
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		m := Manifest{Schema: 1, Name: name, Version: systemRecipeVersion, Kind: SystemLibrary,
			PkgConfig: []string{systemCatalog[name]}}
		if err := publishStarter(dest, m, make(map[string][]byte)); err != nil {
			return fmt.Errorf("seed %s: %w", label, err)
		}
		fmt.Fprintln(out, "Published:", label, "(system package)")
	}
	return nil
}
