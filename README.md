# Command-Line IDE

CLIDE is a opininated C++ project management tool written in Go that gives developers 
IDE-like functionality on the command-line. It is meant to feel like using something 
like Rust's cargo or go tools, but with it's own spin. CLIDE is currently just experimental,
hobby project with no future ambitious plans to replace current work flows.

## Why make a tool like this?

CLIDE takes the approach of using tools with more modern languages, like Go, and apply it to the C++ space. Managing projects with CMake can be arduious and pretty much require you to learn another language before even getting started! 

## Who is this for?

This tool is for developers who embrace signficantly simplifying their workflow in exchange for some control over how their project is built and structured. Remember, CLIDE is intentionally opinionated to allow for a typical C++ workflow to simplified.

## who is this NOT for?

This tool is NOT for developers who already have existing projects that cannot fit this model or require signficant changes to do so. 

## How to Build

Clone the repository and build CLIDE like any other basic Go project:

```go
git clone https://github.com/davidallendj/clide
cd clide
go mod tidy && go build
```

## Quick Start with a Typical Workflow

First, initialize a repository with the `clide init` command. This will create the necessary files needed to manage your projects. You can also generate a default config file with the `config` subcommand.

```bash
repo_path=path/to/my/repo
clide init ${repo_path}
clide config ./config.yaml
```

Then, use the `clide new` with arguments to create a new project along with some other files as well.

```bash
clide new project MyCppProject ${repo_path}     # creates a new project
clide new class MyClass                         # creates "MyClass.hpp" and "MyClass.cpp"
clide new header MyClass2                   # creates "MyClass2.hpp"
clide new source MyClass2                   # creates "MyClass2.cpp"
```

The `clide new project ...` command with create a new project with a couple of template file and directories.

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

