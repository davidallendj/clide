# Mixed C and C++ targets

This example needs Python 3 and a native C/C++ toolchain (`cc`, `c++`, `ar`).
No registry or external build system is needed for the example.

```sh
go build -o ./bin/clide .
cd examples/mixed_targets
../../bin/clide build --target greet
../../bin/clide run --target greet --no-build
../../bin/clide build
../../bin/clide run --target check --no-build
```

The first build generates `version.h`, compiles the C static library, and
links the C++ CLI. Expect `Hello from version 1`. The unqualified build also
builds the separate test executable. Run `clide build` again to see all
targets up to date, then change `version.txt` to `2` and rebuild.

`clide.yaml` specifies explicit source groups and compiler flags, static
library dependencies, and generators. `generate` opts a target into named
generators; generators can depend on each other through declared input files.
The generator command receives a staging path in place of `{output}` and
must write its single output there. List scripts and data files in `inputs`
so changes invalidate the generator cache. Generator commands are local
project code: only build projects you trust. Registry manifests don't gain
this ability.

Named targets use `build/targets/<name>/`; the convention-based project
layout still works when `targets` is omitted. Use `clide run --target NAME`
for an executable target, and `clide clean --target NAME` to remove just
that output while keeping its cached objects.
