# Command-Line IDE

CLIDE is a opininated C/C++ project management tool written in Go that gives developers 
IDE-like functionality on the command-line. It is meant to feel like using something 
like Rust's cargo or go tools, but with it's own spin. CLIDE is currently just experimental,
hobby project with no future ambitious plans to replace current work flows.

## How to Build

Clone the repository and build CLIDE like any other basic Go project:

```go
git clone https://github.com/davidallendj/clide
cd clide
go mod tidy && go build
```

## How to Use

First, initialize a repository with the `clide init` command. This will create the necessary
files needed to manage your projects:

```bash
clide init ${repo_path}
```

Then, use the `clide new` with arguments to create a new project:

```bash
clide new project MyCppProject ${repo_path}
```

This will create a new C++ project with a basic template with the following:

```bash
*TODO: Put a tree of the output of `clide create`*
```

Create new header and source files using the `clide new` command as well to have them managed tracked:

```bash
clide new header --name MyCppHeader --project MyCppProject
clide new source --name MyCppHeader --project MyCppProject
```

The first command will create a new header file in the `include` directory of the project specified.
If no project is specified, CLIDE will try to add the the files to the last project used.

Finally, try building your project into an executable. If no project is specified, CLIDE will try to
build all projects found.

```bash
clide build                             # builds all projects
clide build --project MyCppProject    # only build MyCppProject
```

