# Build GDPM with CLIDE

This walkthrough builds a static core library, the `gdpm` CLI, and the
upstream doctest executable on Linux. Start the [default registry](../README.md)
on port 8089. On the build machine, install `pkg-config`, a C++20-capable GCC
with a standard library that provides `<format>`, and the development packages
for SQLite, libcurl, libzip, and Readline. On Debian/Ubuntu those library
packages are `libsqlite3-dev`, `libcurl4-openssl-dev`, `libzip-dev`, and
`libreadline-dev`.

From the CLIDE repository root, in a second terminal:

```sh
export PATH="$PWD/bin:$PATH"
template="$PWD/examples/gdpm/clide.yaml"
cd "$(mktemp -d)"
git clone https://github.com/davidallendj/gdpm.git
cd gdpm
git checkout 1f068c49106f3d3fe0ef73c4bac8634ea1a78e8e
cp "$template" clide.yaml
clide deps add fmt rapidjson cxxopts argparse csv2 indicators tabulate \
  libzip readline sqlite-system libcurl-system doctest
clide build --target gdpm
clide run --target gdpm --no-build -- --help
clide build
clide run --target gdpm-tests --no-build -- '--test-suite=Test example plugin'
```

The registry provides the four header-only submodules at GDPM's pinned
revisions, so you don't need to initialize the upstream submodules.
`-fpermissive` matches GDPM's existing build flags for declarations that GCC
otherwise rejects.
The system recipes supply flags from local development packages, not copies
of the shared libraries. Use `sqlite-system` rather than the starter `sqlite`
package, whose demo build disables threading.

GDPM uses SQLite's C API directly, so this executable doesn't link SQLiteCpp.
The test command selects an existing, assertion-free smoke test to verify
that the test binary starts and discovers tests without network or package operations.
Other upstream tests may contact remote services or write local state.
Dependencies are currently project-wide, so doctest is available to all
targets but only included by the test sources. The Doxygen theme is only
for documentation.

`clide clean --target gdpm-tests` removes just the test executable. The
core archive and cached objects stay available for the next build.
