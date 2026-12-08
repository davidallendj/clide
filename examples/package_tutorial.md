# Publish and manage packages

This exercise uses a separate registry on port 8090, so it doesn't change
your starter catalog. It needs Python 3 for making ZIPs and a native C++
compiler for building the package tool. From the repository root:

```sh
go build -o ./bin/clide .
export PATH="$PWD/bin:$PATH"
demo="$(mktemp -d)"
cd "$demo"
mkdir packages
pwd
clide registry serve --dir packages --listen 127.0.0.1:8090
```

In another terminal, start from the repository root, add CLIDE to `PATH` and
change to the temporary directory printed by `pwd` in the first terminal:

```sh
export PATH="$PWD/bin:$PATH"
cd /path/printed/by/pwd
```

## Publish a header and a tool

Save this small publisher as `publish.py` in that temporary directory:

```python
import json
import sys
from pathlib import Path
from zipfile import ZipFile


def publish(name, version, kind, files, **metadata):
    folder = Path(__file__).resolve().parent / "packages" / name
    folder.mkdir(parents=True, exist_ok=True)
    manifest = dict(schema=1, name=name, version=version, kind=kind, **metadata)
    with ZipFile(folder / f"{version}.zip", "x") as archive:
        archive.writestr("manifest.json", json.dumps(manifest, indent=2))
        for path, contents in files.items():
            archive.writestr(path, contents)


version = sys.argv[1]
publish("demo-greeting", version, "header-only", {
    "include/demo_greeting.hpp":
        f'#pragma once\ninline constexpr auto greeting = "Greeting {version}";\n',
}, include_dirs=["include"])

if version == "1.0.0":
    publish("demo-tool", "1.0.0", "executable", {
        "src/main.cpp": """#include <demo_greeting.hpp>
#include <iostream>
int main() { std::cout << greeting << '\\n'; }
""",
    }, build={"driver": "clide", "sources": ["src/main.cpp"]},
       dependencies={"demo-greeting": "^1.0.0"})
```

The manifest tells CLIDE how to expose headers or build the tool, and the
registry serves the ZIPs directly. Existing versions aren't overwritten.

```sh
python3 publish.py 1.0.0
clide init
clide new project consumer
cd consumer
clide configure --registry http://127.0.0.1:8090
clide deps add demo-tool@1.0.0
clide deps list
clide deps exec demo-tool
```

The list shows `demo-greeting@1.0.0` as **transitive**. The tool prints
`Greeting 1.0.0`. `deps exec` builds and launches this source-based tool
explicitly; it isn't linked into your project's executable.

## Update and remove

```sh
python3 ../publish.py 1.1.0
clide deps exec demo-tool
clide deps update demo-tool
clide deps list
clide deps exec demo-tool
cat clide.lock
clide deps remove demo-tool
clide deps list
```

Publishing a release doesn't change your lockfile. The first run still prints
`Greeting 1.0.0`; after the explicit update it prints `Greeting 1.1.0`.
The tool itself remains pinned at `1.0.0`. Removing it also removes the
header's pin because nothing else needs it. Downloaded archives may remain
in `.clide-deps/`.
