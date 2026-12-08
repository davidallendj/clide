# Hello World with fmt and PLF Colony

This example stores a greeting in a `plf::colony` and prints it with
`fmt::print`. It starts with neither dependency configured.

From the repository root, prepare the packages and start the registry:

```sh
go build -o ./bin/clide .
python3 examples/hello_fmt_colony/prepare_packages.py
./bin/clide registry serve --dir examples/hello_fmt_colony/packages --listen 127.0.0.1:8081
```

The publisher needs Python 3, internet access, Go, a native C++ compiler
(`CXX` or `c++`), and `ar`. It verifies both upstream download hashes, builds
fmt 12.1.0 as a static library for your machine, and packages PLF Colony as a
header-only dependency. `plf-colony@0.1.0` is the demo's version for a pinned
upstream commit, not an upstream release. Package ZIPs stay local.

In a second terminal, from the repository root:

```sh
cd examples/hello_fmt_colony
../../bin/clide deps add fmt@12.1.0 plf-colony@0.1.0
../../bin/clide deps list
../../bin/clide build
../../bin/clide run --no-build
```

Expected output: `Hello, world!`

No CMake or manual linker flags are needed. The example is already configured
to use port 8081, so it can run alongside the SQLite example on port 8080.
