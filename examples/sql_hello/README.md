# SQL greeting

SQLite runs an in-memory query and RapidJSON writes the result as JSON.
[Start the default registry](../README.md) first. Then, from the repository
root in another terminal:

```sh
cd examples/sql_hello
../../bin/clide deps add sqlite rapidjson
../../bin/clide deps list
../../bin/clide build
../../bin/clide run --no-build
```

Expected output: `{"message":"Hello from SQLite!"}`. No system SQLite
development package or manual linker flags are needed.
