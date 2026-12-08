# CLIDE examples

From the repository root, build CLIDE and start the default registry on port
8089. The first seed downloads the catalog and needs Go, `cc`, `c++`, and `ar`.

```sh
go build -o ./bin/clide .
./bin/clide registry seed --dir ./packages
./bin/clide registry serve --dir ./packages --listen 127.0.0.1:8089
```

Leave the registry running and follow one of these walkthroughs in a second
terminal. Both projects already point to port 8089 and start without dependencies.

- [Greeting CLI](greet/): CLI11, fmt, and nlohmann/json.
- [SQL greeting](sql_hello/): SQLite and RapidJSON.

## Learn the workflow

- [Mixed C/C++ targets](mixed_targets/): a generated header, a C static
  library, a C++ command, and an independent test executable.

- [Build GDPM](gdpm/): build an existing C++20 project using registry packages
  and Linux development libraries.
- [Run Godot](godot/): package the official Linux editor and launch a demo scene.
- [Godot source-build probe](godot_source/): run upstream code generators
  without SCons and compile their output with CLIDE.

- [Build a greeting CLI from scratch](workspace_tutorial.md): create a
  workspace, scaffold C++ files, configure flags, and try incremental builds.
- [Publish and manage packages](package_tutorial.md): publish two versions,
  update and remove dependencies, inspect transitive pins, and run a package tool.
- [Boost and libcurl](hello_boost_curl/): link a registry library that pulls in
  OpenSSL transitively.
- [Qt](hello_qt/) and [GTK](hello_gtk/): build with locally installed SDKs.
