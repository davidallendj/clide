# Build a greeting CLI from scratch

[Start the default registry](README.md) on port 8089. In a second terminal,
start from the repository root. Use a fresh directory so none of the file
creation commands can overwrite an existing project:

```sh
export PATH="$PWD/bin:$PATH"
cd "$(mktemp -d)"
clide init
clide new project greet
clide status
clide configure --project greet --registry http://127.0.0.1:8089
cd greet
clide deps add cli11 fmt 'nlohmann-json@^3.12.0'
clide deps list
```

## Generate and edit files

```sh
clide new class Greeter
clide new header Defaults
clide new source Usage
```

`new class` creates `include/Greeter.hpp` and `src/Greeter.cpp`, with the
include already wired up. `new header` creates `include/Defaults.hpp`, and
`new source` creates `src/Usage.cpp`. Fill them in with your editor or paste
these commands into the fresh project:

```sh
cat > include/Greeter.hpp <<'CPP'
#pragma once
#include <string>

class Greeter {
public:
    std::string message(const std::string& name) const;
};
CPP
cat > src/Greeter.cpp <<'CPP'
#include "Greeter.hpp"
#include <fmt/format.h>

std::string Greeter::message(const std::string& name) const {
    return fmt::format("Hello, {}!", name);
}
CPP
cat > include/Defaults.hpp <<'CPP'
#pragma once

inline constexpr auto default_name = "world";
const char* usage_description();
CPP
cat > src/Usage.cpp <<'CPP'
#include "Defaults.hpp"

const char* usage_description() { return "Print a JSON greeting"; }
CPP
cat > src/main.cpp <<'CPP'
#include "Defaults.hpp"
#include "Greeter.hpp"
#include <CLI/CLI.hpp>
#include <nlohmann/json.hpp>
#include <iostream>

int main(int argc, char** argv) {
    CLI::App app{usage_description()};
    std::string name = default_name;
    app.add_option("-n,--name", name, "Who to greet");
    CLI11_PARSE(app, argc, argv);
    nlohmann::json greeting{{"message", Greeter{}.message(name)}};
    std::cout << greeting.dump() << '\n';
}
CPP
```

You don't register source files in a build script. CLIDE builds C++ sources
recursively under `src/` and adds `include/` to the compiler's search path.
Use your normal editor and file tools to rename, move, or delete files; update
their `#include` statements as needed.

## Configure, build, and run

```sh
clide configure --std c++20 --compile-flag=-Wall --compile-flag=-g
clide configure --link-flag=-pthread
cat clide.yaml
clide build
clide build
clide run --no-build -- --name CLIDE
```

The second build should say `Up to date`. The program prints
`{"message":"Hello, CLIDE!"}`. `--` passes the remaining arguments to the
program. Without `--no-build`, `clide run` checks for build changes first.
`-pthread` is an example linker setting on Unix with GCC or Clang; this
program doesn't need it.

Edit the greeting in `src/Greeter.cpp` and run `clide build` again. CLIDE
recompiles that source and relinks the executable, reusing the other objects.
If you edit `include/Defaults.hpp`, the sources that include it are tracked too.

Each supplied flag list replaces that whole saved list; omitting the other list
leaves it alone. An empty value clears the list:

```sh
clide configure --compile-flag=-Wall
clide configure --compile-flag= --link-flag=
clide configure
clide clean
clide build
```

`clean` removes the executable, not the object cache. The final build recreates
the executable; clearing compile flags also invalidates objects compiled with
the old flags. To see `clean` reuse objects, repeat `clean` and `build` without
changing any flags.
