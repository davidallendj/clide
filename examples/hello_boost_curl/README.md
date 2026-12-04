# Hello World with Boost and libcurl

libcurl fetches a text file from a local HTTP server, and Boost trims the
leading and trailing whitespace. OpenSSL and libcrypto arrive transitively
through libcurl; don't add either one manually.

From the repository root, build CLIDE and start a registry:

```sh
go build -o ./clide .
./clide registry seed --dir ./packages boost libcurl
./clide registry serve --dir ./packages
```

This seed builds native Linux static libraries and can take several minutes.
See the [publisher requirements](../../README.md#seed-boost-libcurl-openssl-and-sdl).

In a second terminal from the repository root, serve the bundled text file:

```sh
python3 -m http.server 8091 --bind 127.0.0.1 --directory examples/hello_boost_curl/www
```

Then, from the repository root in another terminal:

```sh
cd examples/hello_boost_curl
../../clide deps add boost
../../clide deps add libcurl
../../clide deps list
../../clide build
../../clide run --no-build
```

Expected output: `Hello, world!`
