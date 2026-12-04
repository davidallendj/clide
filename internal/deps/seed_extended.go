package deps

import (
	"archive/tar"
	"compress/bzip2"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type upstreamTar struct {
	url, sha, root string
}

const (
	boostVersion = "1.89.0"
	sslVersion   = "3.5.6"
	curlVersion  = "8.23.0"
	sdlVersion   = "3.4.22"
)

var (
	boostSource = upstreamTar{"https://archives.boost.io/release/1.89.0/source/boost_1_89_0.tar.bz2",
		"85a33fa22621b4f314f8e85e1a5e2a9363d22e4f4992925d4bb3bc631b5a0c7a", "boost_1_89_0/"}
	sslSource = upstreamTar{"https://codeload.github.com/openssl/openssl/tar.gz/refs/tags/openssl-3.5.6",
		"a572efd967f99e2dc8228c46ba45410948d5b9a343f1e0271b9960298982866b", "openssl-openssl-3.5.6/"}
	curlSource = upstreamTar{"https://curl.se/download/curl-8.23.0.tar.gz",
		"e3de77cfa6367083c776a26647fc9f633b538c06c3baa73d931a252ac8f72b49", "curl-8.23.0/"}
	sdlSource = upstreamTar{"https://codeload.github.com/libsdl-org/SDL/tar.gz/refs/tags/release-3.4.22",
		"57f2e10625fcc9190e3393d1c28dc9162e86c72414c50fff679d3e3c3519c349", "SDL-release-3.4.22/"}
)

type extendedSeeder struct {
	ctx         context.Context
	dir         string
	out, errOut io.Writer
}

func seedExtended(ctx context.Context, dir string, selected map[string]bool, out, errOut io.Writer) error {
	if (selected["openssl"] || selected["libcurl"] || selected["sdl"]) && runtime.GOOS != "linux" {
		return fmt.Errorf("seeding openssl, libcurl, and sdl currently requires a native Linux toolchain")
	}
	if selected["libcurl"] {
		selected["openssl"] = true
	}
	s := extendedSeeder{ctx, dir, out, errOut}
	for _, recipe := range []struct {
		name string
		seed func() error
	}{
		{"boost", s.boost}, {"openssl", s.openssl}, {"libcurl", s.curl}, {"sdl", s.sdl},
	} {
		if selected[recipe.name] {
			if err := recipe.seed(); err != nil {
				return fmt.Errorf("seed %s: %w", recipe.name, err)
			}
		}
	}
	return nil
}

// withSource verifies the whole upstream tarball before extracting any files or
// invoking its checked-in build tools.
func (s extendedSeeder) withSource(upstream upstreamTar, keep func(string) bool, build func(string) error) error {
	root, err := os.MkdirTemp("", "clide-upstream-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	archive, err := os.Create(filepath.Join(root, "upstream.tar"))
	if err != nil {
		return err
	}
	defer archive.Close()
	req, err := http.NewRequestWithContext(s.ctx, http.MethodGet, upstream.url, nil)
	if err != nil {
		return err
	}
	client := *registryHTTP
	client.Timeout = 5 * time.Minute
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return fmt.Errorf("upstream returned %s", resp.Status)
	}
	h := sha256.New()
	const maxDownload = 256 << 20
	n, err := io.Copy(io.MultiWriter(archive, h), io.LimitReader(resp.Body, maxDownload+1))
	resp.Body.Close()
	if err != nil {
		return err
	}
	if n > maxDownload {
		return fmt.Errorf("upstream archive exceeds download limit")
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != upstream.sha {
		return fmt.Errorf("upstream SHA-256 mismatch: %s", upstream.url)
	}
	if _, err := archive.Seek(0, io.SeekStart); err != nil {
		return err
	}
	var stream io.Reader = bzip2.NewReader(archive)
	if strings.HasSuffix(upstream.url, ".gz") || strings.Contains(upstream.url, "/tar.gz/") {
		gz, err := gzip.NewReader(archive)
		if err != nil {
			return err
		}
		defer gz.Close()
		stream = gz
	}
	dir := filepath.Join(root, "source")
	if err := os.Mkdir(dir, 0o755); err != nil {
		return err
	}
	t := tar.NewReader(stream)
	var total int64
	for {
		if err := s.ctx.Err(); err != nil {
			return err
		}
		entry, err := t.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		total += entry.Size
		if total > 1<<30 {
			return fmt.Errorf("upstream unpacked size exceeds limit")
		}
		name, ok := strings.CutPrefix(entry.Name, upstream.root)
		if !ok || !keep(name) || entry.Typeflag != tar.TypeReg {
			continue
		}
		if !validPath(name) {
			return fmt.Errorf("invalid upstream path %q", name)
		}
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if entry.Mode&0o111 != 0 {
			mode = 0o755
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		_, err = io.Copy(f, t)
		if err := errors.Join(err, f.Close()); err != nil {
			return err
		}
	}
	return build(dir)
}

func (s extendedSeeder) have(name, version string) (bool, error) {
	dest := filepath.Join(s.dir, name, version+".zip")
	if _, err := os.Lstat(dest); err == nil {
		fmt.Fprintln(s.out, "Already published:", name+"@"+version)
		return true, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	fmt.Fprintln(s.out, "Preparing:", name+"@"+version)
	return false, nil
}

func (s extendedSeeder) publish(m Manifest, files map[string][]byte) error {
	m.Schema = 1
	dest := filepath.Join(s.dir, m.Name, m.Version+".zip")
	if err := publishStarter(dest, m, files); err != nil {
		return err
	}
	fmt.Fprintln(s.out, "Published:", m.Name+"@"+m.Version)
	return nil
}

func (s extendedSeeder) run(dir, program string, args ...string) error {
	cmd := exec.CommandContext(s.ctx, program, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, s.out, s.errOut
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", program, err)
	}
	return nil
}

func collectFiles(files map[string][]byte, from, to string) error {
	return filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		relative, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err == nil {
			files[to+filepath.ToSlash(relative)] = body
		}
		return err
	})
}

func collectFile(files map[string][]byte, source, dest string) error {
	body, err := os.ReadFile(source)
	if err == nil {
		files[dest] = body
	}
	return err
}

func jobs() string {
	return strconv.Itoa(min(runtime.NumCPU(), 8))
}

func (s extendedSeeder) boost() error {
	if ok, err := s.have("boost", boostVersion); ok || err != nil {
		return err
	}
	return s.withSource(boostSource, func(name string) bool {
		return strings.HasPrefix(name, "boost/") || name == "LICENSE_1_0.txt"
	}, func(dir string) error {
		files := make(map[string][]byte)
		if err := collectFiles(files, filepath.Join(dir, "boost"), "include/boost/"); err != nil {
			return err
		}
		if err := collectFile(files, filepath.Join(dir, "LICENSE_1_0.txt"), "LICENSE_1_0.txt"); err != nil {
			return err
		}
		return s.publish(Manifest{
			Name: "boost", Version: boostVersion, Kind: HeaderOnly, IncludeDirs: []string{"include"},
		}, files)
	})
}

func staticManifest(name, version, library string, headers bool) Manifest {
	m := Manifest{Name: name, Version: version, Kind: StaticLibrary,
		Artifacts: []Artifact{{Target: HostTarget(""), Path: "lib/" + library}}}
	if headers {
		m.IncludeDirs = []string{"include"}
	}
	return m
}

func keepAll(string) bool { return true }

func (s extendedSeeder) openssl() error {
	ssl, err := s.have("openssl", sslVersion)
	if err != nil {
		return err
	}
	crypto, err := s.have("openssl-crypto", sslVersion)
	if err != nil || (ssl && crypto) {
		return err
	}
	return s.withSource(sslSource, keepAll, func(dir string) error {
		prefix := filepath.Join(dir, "_install")
		if err := s.run(dir, "perl", "Configure", "no-shared", "no-tests", "no-apps", "no-module",
			"--prefix="+prefix, "--libdir=lib", "--openssldir=/etc/ssl"); err != nil {
			return err
		}
		if err := s.run(dir, "make", "-j"+jobs(), "build_libs"); err != nil {
			return err
		}
		if err := s.run(dir, "make", "install_dev"); err != nil {
			return err
		}
		pack := func(name, archive string, headers bool) (map[string][]byte, error) {
			files := make(map[string][]byte)
			if err := collectFile(files, filepath.Join(dir, "LICENSE.txt"), "LICENSE.txt"); err != nil {
				return nil, err
			}
			if err := collectFile(files, filepath.Join(prefix, "lib", archive), "lib/"+archive); err != nil {
				return nil, err
			}
			if headers {
				if err := collectFiles(files, filepath.Join(prefix, "include"), "include/"); err != nil {
					return nil, err
				}
			}
			return files, nil
		}
		if !crypto {
			files, err := pack("openssl-crypto", "libcrypto.a", true)
			if err != nil {
				return err
			}
			m := staticManifest("openssl-crypto", sslVersion, "libcrypto.a", true)
			m.SystemLibraries = []string{"dl", "pthread"}
			if err := s.publish(m, files); err != nil {
				return err
			}
		}
		if !ssl {
			files, err := pack("openssl", "libssl.a", false)
			if err != nil {
				return err
			}
			m := staticManifest("openssl", sslVersion, "libssl.a", false)
			m.Dependencies = map[string]string{"openssl-crypto": sslVersion}
			return s.publish(m, files)
		}
		return nil
	})
}

func (s extendedSeeder) curl() error {
	if ok, err := s.have("libcurl", curlVersion); ok || err != nil {
		return err
	}
	return s.withSource(curlSource, keepAll, func(dir string) error {
		tls := filepath.Join(dir, "_openssl")
		for _, name := range []string{"openssl", "openssl-crypto"} {
			f, err := os.Open(filepath.Join(s.dir, name, sslVersion+".zip"))
			if err != nil {
				return err
			}
			data, err := readLimited(f, maxArchive)
			f.Close()
			if err != nil {
				return err
			}
			bundle, err := Inspect(data, name, sslVersion)
			if err != nil {
				return err
			}
			if err := bundle.Extract(filepath.Join(tls, name)); err != nil {
				return err
			}
		}
		prefix := filepath.Join(tls, "openssl-crypto")
		if err := os.Rename(filepath.Join(tls, "openssl/lib/libssl.a"), filepath.Join(prefix, "lib/libssl.a")); err != nil {
			return err
		}
		if err := s.run(dir, "./configure", "--disable-shared", "--enable-static",
			"--with-openssl="+prefix, "--with-ca-fallback", "--without-zlib", "--without-brotli",
			"--without-zstd", "--without-libpsl", "--without-libidn2", "--without-libssh2",
			"--without-libssh", "--without-nghttp2", "--without-nghttp3", "--without-librtmp",
			"--without-gssapi", "--disable-ldap", "--disable-ldaps", "--disable-rtsp",
			"--disable-manual"); err != nil {
			return err
		}
		if err := s.run(dir, "make", "-C", "lib", "-j"+jobs()); err != nil {
			return err
		}
		files := make(map[string][]byte)
		if err := collectFiles(files, filepath.Join(dir, "include", "curl"), "include/curl/"); err != nil {
			return err
		}
		if err := collectFile(files, filepath.Join(dir, "COPYING"), "COPYING"); err != nil {
			return err
		}
		if err := collectFile(files, filepath.Join(dir, "lib", ".libs", "libcurl.a"), "lib/libcurl.a"); err != nil {
			return err
		}
		m := staticManifest("libcurl", curlVersion, "libcurl.a", true)
		m.Dependencies = map[string]string{"openssl": sslVersion}
		m.SystemLibraries = []string{"pthread"}
		return s.publish(m, files)
	})
}

func (s extendedSeeder) sdl() error {
	if ok, err := s.have("sdl", sdlVersion); ok || err != nil {
		return err
	}
	return s.withSource(sdlSource, keepAll, func(dir string) error {
		build := filepath.Join(dir, "_build")
		prefix := filepath.Join(dir, "_install")
		if err := s.run(dir, "cmake", "-S", ".", "-B", build, "-DCMAKE_BUILD_TYPE=Release",
			"-DCMAKE_INSTALL_PREFIX="+prefix, "-DCMAKE_INSTALL_LIBDIR=lib",
			"-DSDL_SHARED=OFF", "-DSDL_STATIC=ON", "-DSDL_TEST_LIBRARY=OFF", "-DSDL_TESTS=OFF",
			"-DSDL_EXAMPLES=OFF", "-DSDL_UNIX_CONSOLE_BUILD=ON", "-DSDL_X11=OFF",
			"-DSDL_WAYLAND=OFF", "-DSDL_KMSDRM=OFF", "-DSDL_ALSA=OFF", "-DSDL_PULSEAUDIO=OFF",
			"-DSDL_PIPEWIRE=OFF", "-DSDL_JACK=OFF", "-DSDL_SNDIO=OFF", "-DSDL_IBUS=OFF",
			"-DSDL_LIBUDEV=OFF", "-DSDL_LIBURING=OFF", "-DSDL_HIDAPI_LIBUSB=OFF"); err != nil {
			return err
		}
		if err := s.run(dir, "cmake", "--build", build, "--parallel", jobs()); err != nil {
			return err
		}
		if err := s.run(dir, "cmake", "--install", build); err != nil {
			return err
		}
		files := make(map[string][]byte)
		if err := collectFiles(files, filepath.Join(prefix, "include"), "include/"); err != nil {
			return err
		}
		if err := collectFile(files, filepath.Join(dir, "LICENSE.txt"), "LICENSE.txt"); err != nil {
			return err
		}
		if err := collectFile(files, filepath.Join(prefix, "lib", "libSDL3.a"), "lib/libSDL3.a"); err != nil {
			return err
		}
		m := staticManifest("sdl", sdlVersion, "libSDL3.a", true)
		m.SystemLibraries = []string{"m", "dl", "pthread", "rt"}
		return s.publish(m, files)
	})
}
