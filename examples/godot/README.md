# Run Godot with CLIDE

This example installs a pinned official **Godot 4.5.1 editor** as a CLIDE
executable package and opens a tiny Godot project. It targets **Linux
x86-64** and needs Python 3.8+ and internet access to prepare the package.
It doesn't build the engine from source or use SCons.

In terminal 1, from the repository root:

```sh
go build -o ./bin/clide .
python3 examples/godot/prepare_package.py
./bin/clide registry serve --dir examples/godot/packages --listen 127.0.0.1:8089
```

The script checks the official release ZIP's SHA-256 and packages the executable
with its license notices. Stop any other registry using port 8089 first.
Both the server and client should use the newly built CLIDE; older builds cap
package ZIPs at 64 MiB, below the size of this package.

In terminal 2, also starting at the repository root:

```sh
cd examples/godot
../../bin/clide deps add godot@4.5.1
../../bin/clide deps exec godot -- --headless --path . --quit-after 1
```

Expected output includes `Hello from Godot!`. In a desktop session with a
working OpenGL driver, open the project in the editor:

```sh
../../bin/clide deps exec godot -- --editor --path .
```

Press **F5** to run the scene. Edit `hello.gd` to experiment. Godot loads
`project.godot` directly; there is no `clide build` step for this GDScript
example. CLIDE can build Linux shared libraries, but this example does not
yet package `godot-cpp`, build a GDExtension, or build the engine from source.
