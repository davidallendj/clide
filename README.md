# CLIDE — Command-Line IDE

CLIDE is an opinionated command-line tool for small C++ projects. It scaffolds a
project, saves its build settings, and invokes the C++ compiler directly.
You don't need CMake to build or run a project with CLIDE.

## Install

You need Go 1.21.4 or newer to build CLIDE and a GCC- or Clang-compatible C++
compiler to build your projects. From this repository:

```sh
go install .
```

Make sure Go's binary directory (`$(go env GOPATH)/bin` by default) is on `PATH`.

## Quick start

```sh
mkdir cpp-workspace
cd cpp-workspace
clide init
clide new project hello
cd hello

clide configure --std c++20 --compile-flag=-Wall
clide build
clide run --no-build
# Hello, world!

# After editing src/main.cpp:
clide build
clide run --no-build
```

`clide init [directory]` marks an existing directory as a workspace. CLIDE finds
the workspace or project by walking up from your current directory. From the
workspace root, run `clide status` to list projects and use `--project hello`
(or `-p hello`) to target one, for example `clide build -p hello`.

## Project layout and commands

```text
hello/
├── clide.yaml
├── CMakeLists.txt
├── include/
└── src/
    └── main.cpp
```

- `clide new class MyClass` creates `include/MyClass.hpp` and `src/MyClass.cpp`.
  Use `clide new header MyClass` or `clide new source MyClass` for one file.
  Existing files aren't overwritten.
- `clide build` compiles and links all `.cpp`, `.cc`, and `.cxx` files under
  `src/` into one executable at `build/<name>` (`.exe` on Windows). Run it
  again after editing; there is no separate rebuild command or incremental
  compilation. If a build fails, the last successful executable stays in place.
- `clide run -- arg1 --example` builds and runs the executable from the project
  root, passing along arguments after `--`. `clide run --no-build` skips compilation.
- `clide clean` removes only the executable CLIDE produces.

## Configuration

`clide configure` (alias `clide config`) shows the saved settings. Set them with
flags or edit `clide.yaml`:

```yaml
name: hello
compiler: clang++
standard: c++20
compile_flags:
  - -Wall
  - -O2
link_flags:
  - -pthread
```

The default is `c++17`. If `compiler` is unset, CLIDE uses `CXX` or falls back
to `c++`. The compiler setting is a single executable name or path, not a shell
command. Relative compiler paths are resolved from the project directory.

For example, `clide configure --compiler clang++ --compile-flag=-Wall
--compile-flag=-O2 --link-flag=-pthread` replaces the saved compiler and both
flag lists. Use `--compiler=` to restore the fallback, or `--compile-flag=` and
`--link-flag=` to clear those lists.

The generated `CMakeLists.txt` is a compatibility scaffold for editors and other
tools. CLIDE neither reads nor runs it, and `clide configure` does not update it.
If you use CMake separately, keep its settings in sync yourself and use a
separate build directory. The scaffold does not import CLIDE dependencies.

## Dependencies

### Try SQLite and RapidJSON

The [Hello World example](examples/hello_world/) queries SQLite and uses
RapidJSON to print `{"message":"Hello, world!"}`. From this repository:

```sh
go build -o ./clide .
python3 examples/hello_world/prepare_packages.py
./clide registry serve --dir examples/hello_world/packages
```

Then, in a second terminal from the repository root:

```sh
cd examples/hello_world
../../clide deps add sqlite@3.50.4
../../clide deps add rapidjson@1.1.0
../../clide build
../../clide run --no-build
```

### Run a registry

Start a registry in a separate terminal:

```sh
clide registry serve --dir ./packages
```

It listens on `127.0.0.1:8080` by default. Use `--listen` to change the address.
For remote use, put it behind an HTTPS reverse proxy; the client only allows
plain HTTP for localhost. The registry is read-only and has no authentication
or upload API.

The registry logs each HTTP request to stderr, including version lookups,
archive downloads, and failures. Each entry shows the method, path, HTTP
status, response bytes, and elapsed time. A build that uses only cached
packages won't contact the registry.

In a project:

```sh
clide configure --registry http://127.0.0.1:8080
clide deps add 'answer@^1.0.0'
clide deps list
clide build
clide deps update answer
clide deps remove answer
```

- `add` accepts an exact stable version (`1.2.3`), a caret range (`^1.2.3`),
  or any stable version (`*`, also the default when the version is omitted).
  A caret range keeps the first nonzero component fixed: `^1.2.3` stays on
  major version 1, and `^0.2.3` stays on minor version 2 within major version 0.
- `update [name]` selects the newest compatible release in the requested range
  for one or all dependencies. Use `add name@new-range` to change the range.
- `deps exec <name> -- <args>` explicitly launches a locked executable package.
  Executable packages aren't linked into the project or run automatically.

Keep `clide.yaml` and `clide.lock` together in version control. The first stores
your requested versions; the second records exact releases, selected artifacts,
SHA-256 checksums, registry URL, and target. `build` uses the lockfile without
upgrading. It can fetch missing archives and can work offline once those archives
are cached. The project-local `.clide-deps/` cache is disposable; `deps remove`
removes the pin and link inputs, not cached archives. Run `clide deps update`
after changing the registry or ABI or moving the project to a different target.
The current implementation supports direct dependencies only.

### Publish a package

Place a ZIP archive at `packages/<name>/<version>.zip`. The archive must
contain `manifest.json` at its root. For example, `packages/answer/1.0.0.zip`
can contain `include/answer.hpp`, `lib/libanswer.a`, and this manifest:

```json
{
  "schema": 1,
  "name": "answer",
  "version": "1.0.0",
  "kind": "static-library",
  "include_dirs": ["include"],
  "artifacts": [
    {"os": "linux", "arch": "amd64", "abi": "default", "path": "lib/libanswer.a"}
  ]
}
```

CLIDE adds the public include directories and links the selected static library.
You can include one artifact per OS/architecture/ABI combination in a release.
Selection uses the host Go OS and architecture (`linux/amd64`, for example)
and the label set by `clide configure --abi` (`default` if unset). The label is a
publisher/user agreement, not automatic compiler, standard-library, or ABI
detection. Cross-compilation and shared libraries aren't supported. Use kind
`executable` for a standalone tool or `header-only` with just `include_dirs` for
a library that doesn't need an artifact.

For a source package, omit `artifacts` and declare a `build` section instead:

```json
"build": {
  "driver": "clide",
  "sources": ["src/answer.cpp"],
  "include_dirs": ["src/private"]
}
```

The rest of the manifest is unchanged. `build.include_dirs` are optional and
private to the package; top-level `include_dirs` are public. CLIDE uses the
project's compiler settings, and source static libraries also require `ar`.
It compiles source libraries during `clide build` and source executable packages
on explicit `deps exec`. Manifests cannot specify shell commands.

Publish a new version rather than replacing a published ZIP. Checksums protect
subsequent builds against changed bytes; they aren't signatures and don't
establish trust on the first download. Only use packages and registries you trust:
linked libraries and explicitly launched tools can execute native code.

## Test CLIDE

```sh
go test ./...
```

The CLI tests use temporary workspaces. The dependency test starts a local HTTP
registry and checks prebuilt linking, locked downloads, updates, source builds,
and executable packages. The tests skip if their required tools (`c++`, and
`ar` for the dependency test) aren't available.
