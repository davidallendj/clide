# Godot source-build probe

This is a partial CLIDE-only Godot source build. **It does not produce a
runnable engine.** CLIDE builds version and compression probes and eighteen
static archives from Godot 4.5.1 sources without SCons. The recipe targets
Linux x86-64 and includes a preprocessed assembly source. It does not need
the registry. To run the complete editor or a scene with CLIDE today, use
the [prebuilt editor walkthrough](../godot/).

From the CLIDE repository root, with Git, Python 3 and a C++ compiler:

```sh
go build -o ./bin/clide .
export PATH="$PWD/bin:$PATH"
recipe="$PWD/examples/godot_source"
work="$(mktemp -d)"
git clone --depth 1 --branch 4.5.1-stable https://github.com/godotengine/godot.git "$work/godot"
cd "$work/godot"
test "$(git rev-parse HEAD)" = f62fdbde15035c5576dad93e586201f4d41ef0cb
cp "$recipe"/{clide.yaml,generate_version.py,clide_version_probe.cpp,generate_modules.py,modules.json,generate_bootstrap.py,clide_compression_probe.cpp} .
clide build --target godot-version
clide run --target godot-version --no-build
clide build --target godot-version
```

Expected output includes `Godot Engine v4.5.1.stable.clide_probe`. The last
build should report `Up to date`. Generated files stay under `build/generated`;
the input dependencies in `clide.yaml` order and invalidate the generators.

## Compile module implementations and registration

```sh
clide build --target godot-module-registration
nm -C build/targets/godot-module-registration/libgodot-module-registration.a
clide build --target godot-module-registration
```

CLIDE compiles the selected module sources into `libgodot-script-modules.a`.
It also calls the upstream module builders and compiles the generated
registration code into its own archive. `nm` on the registration archive
shows `initialize_modules` as a defined symbol and the GDScript and fallback
text server initialization functions as references supplied by the dependency
archive. The list in `modules.json` is a starting selection, not a confirmed
complete runtime profile.

## Compile the Linux entry point

```sh
clide build --target godot-linux-entry
```

This compiles Godot's entry point and the common Linux/BSD platform sources
into a static archive. The recipe uses the upstream disabled-class,
virtual-call, and certificate generators. It doesn't yet link the entry
point into a runnable engine.

## Compile startup, core runtime, and Unix drivers

```sh
clide build --target godot-bootstrap
clide build --target godot-core-runtime
clide build --target godot-unix-drivers
clide build
```

The bootstrap archive includes the actual `Main` implementation, timer
synchronization and performance sources. CLIDE generates the startup icon,
splash, and extension interface dump with Godot's upstream generators.
The core-runtime archive includes the selected configuration, OS, and error
sources, plus the version source; it uses the generated author, donor, and
license headers. This is a subset of Godot core, not the whole library.
The Unix driver archive includes the platform implementations for file and
directory access, pipes, networking, logging, and POSIX threads.

```sh
clide build --target godot-core-math
clide build --target godot-core-io
clide build --target godot-core-types
clide build --target godot-core-support
```

These targets compile Godot's math, I/O, object, variant, string, input,
extension, debugger, and crypto code. The I/O target also builds the bundled
compression archive. The core support target uses Godot's minimal bundled
Mbed TLS configuration, not the optional full TLS module. Building these
archives does not resolve their references to the rest of the engine.

## Verify bundled compression libraries

To verify a bundled-library link separately from the engine:

```sh
clide run --target godot-compression-probe
```

This builds Godot's bundled zlib, minizip, and Zstandard archive from source,
including Zstandard's x86-64 assembly, then verifies zlib and Zstandard
compression round trips. It does not exercise minizip at runtime.

## Compile text server and platform registration

```sh
clide build --target godot-text-server
clide build --target godot-platform-apis
```

These compile the text server and its extension interface, and generate the
platform API registration code for the profile with no platform-specific APIs.
A diagnostic link with these archives resolved the previously missing text
server extension symbols. The link still fails on other subsystems.

## Compile scene, server, and PNG driver sources

```sh
clide build --target godot-scene-main
clide build --target godot-scene-loading
clide build --target godot-server-interfaces
clide build --target godot-png-drivers
clide build --target godot-renderer-dummy
```

The scene archive covers `Node`, `SceneTree`, `Window`, `Viewport`, and
the other `scene/main` sources. The scene-loading archive adds class
registration, packed scenes, and text resource loading. The server archive
covers the top-level interfaces and class registration, not all server
implementations. Registration needs two rendered-device shader headers even
for this partial headless profile; CLIDE generates them using the upstream
GLSL builder. The PNG driver target adds
Godot's driver registration, PNG loader and saver, and bundled libpng with
its x86-64 code, using the bundled zlib from the compression archive.
The dummy renderer target compiles Godot's headless storage implementations;
it is not a substitute for the rendering server and does not drive a display.

## What remains

### Headless profile

This recipe follows Godot 4.5.1's export-template options for disabling 3D
nodes, advanced GUI, both physics servers, both navigation servers, and XR.
These defines apply across C++ targets, not just to registration sources.
The physics and XR server translation units selected by upstream only when
their features are enabled are omitted. These are **not** desktop editor
settings: Godot's upstream build rejects most of these options for editor
builds.

Headless does not mean that scene classes or rendering interfaces disappear.
The profile keeps basic scene and GUI types, GDScript, and the fallback text
server. In this upstream revision, server registration also includes
RenderingDevice classes without a feature guard, so their shader headers
and link dependencies still need to be accounted for. Disabling desktop
backends alone does not remove them.

The headless runner still needs scene and remaining server implementations, additional
drivers, their generated files and bundled libraries, and the final engine
link target. A diagnostic link of the current archives can help identify
remaining symbols, but it isn't a supported build target. The acceptance
test is a clean source build followed by running a scene headlessly. Until
then, the archives demonstrate that CLIDE can build these parts from source,
not that they form a complete engine.
