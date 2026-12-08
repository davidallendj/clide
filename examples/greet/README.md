# Greeting CLI

[Start the default registry](../README.md) first. Then, from the repository
root in another terminal:

```sh
cd examples/greet
../../bin/clide deps add cli11 fmt nlohmann-json
../../bin/clide build
../../bin/clide run --no-build -- --name CLIDE
```

Expected output: `{"message":"Hello, CLIDE!"}`.

Try `../../bin/clide run --no-build -- --help` for CLI11's generated help.
Running `../../bin/clide build` again without changes should print `Up to date`.

Want to build it yourself using `clide new class`, `new header`, and
`new source`? Follow the [workspace tutorial](../workspace_tutorial.md).
