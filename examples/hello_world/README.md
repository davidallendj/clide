# Hello World with SQLite and RapidJSON

The example starts with no dependencies installed. SQLite returns the greeting
from an in-memory database, and RapidJSON formats the result.

From the CLIDE repository root, build CLIDE and start the local registry:

```sh
go build -o ./bin/clide .
cd examples/hello_world
python3 prepare_packages.py
../../bin/clide registry serve --dir packages
```

The publisher needs Python 3.9+, internet access, Go, `cc`, and `ar`. It checks
the upstream download hashes, builds a static SQLite library for the host, and
packages RapidJSON's headers. The demo SQLite build disables threading and
loadable extensions. None of this package preparation uses CMake.

In a second terminal, from the repository root:

```sh
cd examples/hello_world
../../bin/clide deps add sqlite@3.50.4 rapidjson@1.1.0
../../bin/clide deps list
../../bin/clide build
../../bin/clide run --no-build
```

Expected output:

```json
{"message":"Hello, world!"}
```

CLIDE uses the local registry URL already in `clide.yaml`. You don't need
`clide init`, system SQLite or RapidJSON development packages, or manual
compiler or linker flags. The generated `packages/` directory is ignored;
keep those ZIPs while using the example rather than republishing the same
versions with a different toolchain. Re-running the publisher skips ZIPs
that are already present.
