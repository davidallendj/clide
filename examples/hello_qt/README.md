# Hello World with Qt 6 Widgets

Install the Qt 6 development package and `pkg-config` on the **client**.
For example, Debian/Ubuntu users can install `qt6-base-dev` and `pkg-config`;
Arch users can install `qt6-base` and `pkgconf`. A desktop session is required
for the interactive window. Verify SDK discovery with
`pkg-config --modversion Qt6Widgets`.

From the repository root, build CLIDE and start a registry:

```sh
go build -o ./bin/clide .
./bin/clide registry seed --dir ./packages qt6-widgets
./bin/clide registry serve --dir ./packages
```

In a second terminal from the repository root:

```sh
cd examples/hello_qt
../../bin/clide deps add qt6-widgets
../../bin/clide build
../../bin/clide run --no-build
```

A window titled **CLIDE + Qt** displays `Hello, world!`. With Qt's offscreen
platform plugin installed, you can also create the widget without a display:

```sh
QT_QPA_PLATFORM=offscreen ../../bin/clide run --no-build -- --smoke-test
```

This example uses Qt Widgets without `Q_OBJECT`, `.ui`, or `.qrc` files, so it
doesn't need Qt's `moc`, `uic`, or `rcc`. CLIDE does not run those generators.
