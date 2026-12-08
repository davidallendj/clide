# CLIDE — Command-Line IDE

CLIDE is an opinionated command-line tool for small C++ projects. It scaffolds a
project, saves its build settings, and invokes the C++ compiler directly.
You don't need CMake to build or run a project with CLIDE.

To build CLIDE locally, run `make build` or `go build -o ./bin/clide .`
from the repository root. Both put the CLI at `./bin/clide`.

## What CLIDE is good for

Use CLIDE for small, convention-based C++ projects: command-line tools, demos,
learning projects, or team projects that share a package registry. It gets you
from an empty directory to a running executable without writing CMake or
Makefiles. Add packaged libraries by name, and keep exact versions in a
lockfile so teammates can install the same releases.

CLIDE isn't a drop-in replacement for existing CMake projects. Its project
layout assumes one executable, a native toolchain, and one version per package.
Use a more flexible build system for complex multi-target builds,
cross-compilation, or dependencies that need custom build steps on the client.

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
- `clide build` compiles `.cpp`, `.cc`, and `.cxx` files under `src/` and
  links one executable at `build/<name>` (`.exe` on Windows). After an edit it
  reuses objects whose source files, compiler-reported headers, and compile
  settings are unchanged. It relinks only when needed and prints `Up to date`
  when the executable can be reused. A failed build leaves the last successful
  executable in place.
- `clide run -- arg1 --example` builds and runs the executable from the project
  root, passing along arguments after `--`. `clide run --no-build` skips compilation.
- `clide clean` removes only the executable CLIDE produces.

The build cache lives in `build/.clide-cache/`. Delete that directory to force
recompilation, or remove the entire `build/` directory for a fresh build.
Do this after replacing a manually linked system library in place: CLIDE
tracks package archives and objects, but doesn't resolve `-l` flags to watch
system libraries.

## Configuration

On Linux, `clide configure --kind shared-library` changes the output to
`build/lib<name>.so`. CLIDE compiles the project and source-built dependencies
as position-independent code; prebuilt static archives must already be
position-independent if linked into the shared library. Use a host program
to load it instead of `clide run`. `clide configure --kind executable`
restores the default. The generated CMake scaffold is not updated by this
setting.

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

### Seed a starter registry

New projects don't install any dependencies by default. To make common
libraries available in a local registry, run:

```sh
clide registry seed --dir ./packages
clide registry serve --dir ./packages
```

The seed command downloads pinned upstream archives and verifies their SHA-256
hashes. It builds fmt and SQLite as native static libraries for the registry
host (`default` ABI), packages the other libraries as headers, and leaves
existing releases untouched. Seeding needs internet access; building the two
static libraries also requires `c++`, `cc`, and `ar` (or `CXX`, `CC`, and `AR`
overrides). To seed only selected packages, pass their names, for example
`clide registry seed --dir ./packages fmt cli11`.

| Package | Version | Use |
| --- | --- | --- |
| `fmt` | 12.1.0 | String formatting |
| `sqlite` | 3.50.4 | Embedded SQL (starter build omits threading and extensions) |
| `nlohmann-json` | 3.12.0 | JSON |
| `rapidjson` | 1.1.1 | JSON; CLIDE version for a pinned post-1.1.0 upstream snapshot |
| `cli11` | 2.6.1 | Command-line argument parsing |
| `eigen` | 3.4.0 | Linear algebra |
| `plf-colony` | 0.1.0 | Container; this is a CLIDE version for a pinned upstream commit |

In your project, configure the registry URL and add what you need:

```sh
clide configure --registry http://127.0.0.1:8080
clide deps add cli11
```

### Seed Boost, libcurl, OpenSSL, and SDL

These larger packages are opt-in. Prepare them before starting (or while
running) the registry:

```sh
clide registry seed --dir ./packages boost libcurl sdl
```

| Package | Version | What's included |
| --- | --- | --- |
| `boost` | 1.89.0 | Boost headers and license. Use header-only components; separately compiled Boost libraries aren't bundled. |
| `libcurl` | 8.23.0 | Static libcurl with HTTP(S) and OpenSSL, without optional HTTP/2, HTTP/3, SSH, or compression libraries. |
| `openssl` | 3.5.6 | Static `libssl`, which depends on `openssl-crypto` for `libcrypto` and the public headers. |
| `sdl` | 3.4.22 | Static SDL3, configured for Linux headless/console use; X11, Wayland, and desktop audio backends aren't enabled. |

Boost's upstream archive is large. The other three recipes currently build
for native Linux; allow several minutes. They require a C/C++ toolchain,
`make`, and standard build tools; OpenSSL also needs Perl and SDL needs
CMake **on the registry publisher only**. `libcurl` automatically seeds
OpenSSL. To publish OpenSSL without curl, use `clide registry seed openssl`.
Clients still build their projects with `clide build`, without calling CMake.

For example, `clide deps add libcurl` pins `libcurl`, `openssl`, and
`openssl-crypto`, in that link order. `clide deps list` marks the latter two
as transitive unless you also request them directly.

### Use common system libraries

The default starter catalog also publishes recipes for these libraries. To
publish only the system recipes, run:

```sh
clide registry seed --dir ./packages qt6-widgets gtk4 zlib libpng libxml2 libuv
```

| CLIDE package | `pkg-config` module | Use |
| --- | --- | --- |
| `qt6-widgets` | `Qt6Widgets` | Qt 6 desktop widgets |
| `gtk4` | `gtk4` | GTK 4 desktop widgets |
| `zlib` | `zlib` | Compression |
| `libpng` | `libpng` | PNG image I/O |
| `libxml2` | `libxml-2.0` | XML parsing |
| `libuv` | `libuv` | Event loops and asynchronous I/O |

Install the development package and `pkg-config` on the client before
building. For example, after installing zlib's headers, run `clide deps add
zlib`. The registry package contains only a recipe: CLIDE asks local
`pkg-config` for the compile and link flags. It doesn't install or redistribute
SDKs, shared libraries, or GUI plugins. The lockfile pins the recipe, **not**
the installed SDK version. Changes to the reported version or flags invalidate
the relevant build cache.

### More examples

The [GDPM walkthrough](examples/gdpm/) uses additional default packages:
`cxxopts`, `argparse`, `csv2`, `indicators`, `tabulate`, `doctest`, and the
system recipes `libzip`, `readline`, `sqlite-system`, and `libcurl-system`.

See the [examples guide](examples/README.md) for a shared registry setup and
walkthroughs for the CLI11 greeting CLI and SQLite query.

- [Boost and libcurl](examples/hello_boost_curl/): fetch a local text file,
  trim it with Boost, and see OpenSSL resolve transitively.
- [Qt 6 Widgets](examples/hello_qt/): display a greeting in a Qt window.
- [GTK 4](examples/hello_gtk/): display a greeting in a GTK window.

For another local-registry example, see
[Hello World with fmt and PLF Colony](examples/hello_fmt_colony/).

### Try SQLite and RapidJSON

The [Hello World example](examples/hello_world/) queries SQLite and uses
RapidJSON to print `{"message":"Hello, world!"}`. From this repository:

```sh
go build -o ./bin/clide .
python3 examples/hello_world/prepare_packages.py
./bin/clide registry serve --dir examples/hello_world/packages
```

Then, in a second terminal from the repository root:

```sh
cd examples/hello_world
../../bin/clide deps add sqlite@3.50.4 rapidjson@1.1.0
../../bin/clide build
../../bin/clide run --no-build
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

- `add` accepts one or more packages, for example
  `clide deps add fmt cli11 'nlohmann-json@^3.12.0'`. CLIDE resolves them
  together and only updates the project config and lockfile if the whole
  batch succeeds. Each package name can appear only once per command.
  Each package accepts an exact stable version (`1.2.3`), a caret range (`^1.2.3`),
  or any stable version (`*`, also the default when the version is omitted).
  A caret range keeps the first nonzero component fixed: `^1.2.3` stays on
  major version 1, and `^0.2.3` stays on minor version 2 within major version 0.
- `update [name]` selects the newest compatible release in the requested range
  for one or all dependencies, including their transitive requirements. Use
  `add name@new-range` to change the range.
- `deps exec <name> -- <args>` explicitly launches a locked executable package.
  Executable packages aren't linked into the project or run automatically.

Keep `clide.yaml` and `clide.lock` together in version control. The first stores
your requested versions; the second records exact releases, selected artifacts,
SHA-256 checksums, registry URL, and target. `build` uses the lockfile without
upgrading. It can fetch missing archives and can work offline once those archives
are cached. The project-local `.clide-deps/` cache is disposable; `deps remove`
removes the pin and link inputs, not cached archives. Run `clide deps update`
after changing the registry or ABI or moving the project to a different target.
Only direct requests go in `clide.yaml`. The lockfile records the full graph.
CLIDE picks one version per package across all requests, reports conflicting
requirements or cycles, and removes packages that are no longer reachable
when you remove a dependency.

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

A manifest can declare other packages with the same version syntax as
`clide deps add`, for example `"dependencies": {"openssl": "3.5.6"}`.
CLIDE exposes their public headers and links package archives with dependents
before their dependencies. `"system_libraries": ["pthread", "dl"]` declares
bare host library names, not commands or arbitrary linker flags. CLIDE
adds these after the package archives; it doesn't install system libraries.
Executable dependencies are explicit tools, not linkable packages.

For a host-installed library, use `"kind": "system-library"` and list its
`pkg-config` module names, for example `"pkg_config": ["libxml-2.0"]`.
System-library packages don't declare build steps, headers, or artifacts.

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
transitive static linking, and executable packages. Resolver tests also cover
version backtracking and cycle detection. The tests skip if their required tools (`c++`, and
`ar` for the dependency test) aren't available.
