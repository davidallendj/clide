# Hello World with GTK 4

Install GTK 4 development files and `pkg-config` on the **client**.
For example, Debian/Ubuntu users can install `libgtk-4-dev` and `pkg-config`;
Arch users can install `gtk4` and `pkgconf`. Verify SDK discovery with
`pkg-config --modversion gtk4`.

From the repository root, build CLIDE and start a registry:

```sh
go build -o ./bin/clide .
./bin/clide registry seed --dir ./packages gtk4
./bin/clide registry serve --dir ./packages
```

In a second terminal from the repository root:

```sh
cd examples/hello_gtk
../../bin/clide deps add gtk4
../../bin/clide build
../../bin/clide run --no-build
```

In a desktop session, a window titled **CLIDE + GTK** displays `Hello, world!`.
To verify linking without a display, run:

```sh
../../bin/clide run --no-build -- --smoke-test
```

That prints the installed GTK version. The example uses GTK's C API from C++;
it doesn't require gtkmm or code generation.
