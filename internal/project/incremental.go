package project

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"davidallendj/clide/internal/config"
)

const buildCache = ".clide-cache"

type tool struct {
	path string
	key  string
}

func buildTool(program string) (tool, error) {
	path, err := exec.LookPath(program)
	if err != nil {
		return tool{}, err
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return tool{}, err
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return tool{}, err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return tool{}, err
	}
	env := []string{}
	for _, name := range []string{
		"PATH", "CPATH", "CPLUS_INCLUDE_PATH", "C_INCLUDE_PATH", "LIBRARY_PATH", "GCC_EXEC_PREFIX",
		"COMPILER_PATH", "SDKROOT", "MACOSX_DEPLOYMENT_TARGET", "SOURCE_DATE_EPOCH",
	} {
		env = append(env, name+"="+os.Getenv(name))
	}
	return tool{path, fingerprint("build-v1", path, resolved, info.Size(), info.ModTime().UnixNano(), env)}, nil
}

func fingerprint(parts ...any) string {
	data, _ := json.Marshal(parts) // Callers pass strings, numbers, slices and maps of strings.
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func fileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

type productState struct {
	Key    string
	Output string
	Inputs map[string]string `json:",omitempty"`
}

func currentProduct(output, key string) bool {
	state, err := os.ReadFile(output + ".json")
	if err != nil {
		return false
	}
	var record productState
	if json.Unmarshal(state, &record) != nil || key != record.Key {
		return false
	}
	if hash, err := fileHash(output); err != nil || hash != record.Output {
		return false
	}
	for path, previous := range record.Inputs {
		if hash, err := fileHash(path); err != nil || hash != previous {
			return false
		}
	}
	return true
}

func replaceProduct(temp, output, key string, inputs map[string]string) error {
	hash, err := fileHash(temp)
	if err != nil {
		return err
	}
	data, err := json.Marshal(productState{Key: key, Output: hash, Inputs: inputs})
	if err != nil {
		return err
	}
	// Publish the binary only after all potentially failing state writes. If
	// the final rename fails, the output hash forces a retry on the next build.
	if err := config.WriteFile(output+".json", data); err != nil {
		return err
	}
	return os.Rename(temp, output)
}

func runTool(ctx context.Context, dir string, t tool, stdout, stderr io.Writer, args ...string) error {
	cmd := exec.CommandContext(ctx, t.path, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, stdout, stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", t.path, err)
	}
	return nil
}

func (p *Project) compileUnits(ctx context.Context, compiler tool, dir string, sources, flags []string, layout string, stdout, stderr io.Writer) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	objects := make([]string, 0, len(sources))
	for _, source := range sources {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		object := filepath.Join(dir, fingerprint(source)+".o")
		objects = append(objects, object)
		key := fingerprint(compiler.key, source, flags, layout)
		if currentProduct(object, key) {
			continue
		}
		if err := p.compileUnit(ctx, compiler, source, object, flags, key, stdout, stderr); err != nil {
			return nil, fmt.Errorf("compile %s: %w", source, err)
		}
	}
	return objects, nil
}

func (p *Project) compileUnit(ctx context.Context, compiler tool, source, object string, flags []string, key string, stdout, stderr io.Writer) error {
	// Run from the project directory, but isolate outputs until verified.
	staging, err := os.MkdirTemp(filepath.Dir(object), ".compile-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	temp, depfile := filepath.Join(staging, "unit.o"), filepath.Join(staging, "unit.d")
	args := append(append([]string(nil), flags...), "-MD", "-MF", depfile, "-MT", "clide-object", "-c", source, "-o", temp)
	if err := runTool(ctx, p.Path, compiler, stdout, stderr, args...); err != nil {
		return err
	}
	data, err := os.ReadFile(depfile)
	if err != nil {
		return err
	}
	dependencies, err := parseDepfile(string(data))
	if err != nil {
		return err
	}
	inputs := make(map[string]string, len(dependencies)+1)
	for _, name := range append(dependencies, source) {
		if !filepath.IsAbs(name) {
			name = filepath.Join(p.Path, name)
		}
		if _, done := inputs[name]; !done {
			hash, err := fileHash(name)
			if err != nil {
				return fmt.Errorf("read input %s: %w", name, err)
			}
			inputs[name] = hash
		}
	}
	return replaceProduct(temp, object, key, inputs)
}

// GCC and Clang emit Makefile-style paths, even though we don't use Make.
func parseDepfile(text string) ([]string, error) {
	text, ok := strings.CutPrefix(text, "clide-object:")
	if !ok {
		return nil, fmt.Errorf("unexpected compiler dependency file format")
	}
	text = strings.ReplaceAll(text, "\\\r\n", " ")
	text = strings.ReplaceAll(text, "\\\n", " ")
	var result []string
	var word strings.Builder
	flush := func() {
		if word.Len() > 0 {
			result = append(result, word.String())
			word.Reset()
		}
	}
	for i := 0; i < len(text); i++ {
		switch c := text[i]; c {
		case '\n', '\r':
			// Ignore any extra phony-target lines emitted with -MP.
			flush()
			return result, nil
		case ' ', '\t':
			flush()
		case '\\', '$':
			if i+1 < len(text) &&
				((c == '\\' && strings.ContainsRune(" \t#\\", rune(text[i+1]))) || (c == '$' && text[i+1] == '$')) {
				i++
				c = text[i]
			}
			word.WriteByte(c)
		default:
			word.WriteByte(c)
		}
	}
	flush()
	return result, nil
}

func productKey(t tool, flags, inputs []string) (string, error) {
	var hashes []string
	for _, input := range inputs {
		hash, err := fileHash(input)
		if err != nil {
			return "", err
		}
		hashes = append(hashes, hash)
	}
	return fingerprint(t.key, flags, inputs, hashes), nil
}

func makeProduct(output, key string, build func(string) error) error {
	if currentProduct(output, key) {
		return nil
	}
	dir, err := os.MkdirTemp(filepath.Dir(output), ".link-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	temp := filepath.Join(dir, filepath.Base(output))
	if err := build(temp); err != nil {
		return err
	}
	return replaceProduct(temp, output, key, nil)
}

func materializePackage(dir string, extract func(string) error) error {
	if fi, err := os.Lstat(dir); err == nil && fi.IsDir() {
		return nil
	} else if err == nil || !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("invalid package cache path %s", dir)
	}
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".unpack-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := extract(stage); err != nil {
		return err
	}
	if err := os.Rename(stage, dir); err != nil {
		if info, statErr := os.Lstat(dir); statErr != nil || !info.IsDir() {
			return err
		}
	}
	return nil
}
