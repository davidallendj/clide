"""Build and publish the two demo packages for the local CLIDE registry."""

import hashlib
import io
import json
import os
from pathlib import Path
import subprocess
import tempfile
from urllib.request import urlopen
from zipfile import ZIP_DEFLATED, ZipFile


PACKAGES = Path(__file__).resolve().parent / "packages"
FMT_VERSION = "12.1.0"
COLONY_VERSION = "0.1.0"  # Demo package version for this untagged upstream snapshot.
COLONY_COMMIT = "812eca4bb2843b4443d75f183bdae61a39a14832"


def upstream(repo, ref, expected_sha256):
    url = f"https://codeload.github.com/{repo}/zip/{ref}"
    with urlopen(url, timeout=30) as response:
        data = response.read()
    if hashlib.sha256(data).hexdigest() != expected_sha256:
        raise SystemExit(f"SHA-256 mismatch: {url}")
    return ZipFile(io.BytesIO(data))


def publish(archive, kind, files, **settings):
    manifest = {
        "schema": 1,
        "name": archive.parent.name,
        "version": archive.stem,
        "kind": kind,
        "include_dirs": ["include"],
        **settings,
    }
    archive.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=archive.parent) as temp:
        path = Path(temp) / archive.name
        with ZipFile(path, "w", compression=ZIP_DEFLATED) as bundle:
            bundle.writestr("manifest.json", json.dumps(manifest, indent=2) + "\n")
            for name, data in sorted(files.items()):
                bundle.writestr(name, data)
        path.replace(archive)
    print(f"Published {archive.relative_to(PACKAGES.parent)}")


def prepare_fmt(archive):
    with upstream(
        "fmtlib/fmt",
        FMT_VERSION,
        "e6a2b43c6ec4779fb53b15b705f7c20b4eb9d5ae35784d610ac6daec30737019",
    ) as source:
        root = f"fmt-{FMT_VERSION}/"
        files = {"LICENSE": source.read(root + "LICENSE")}
        for name in source.namelist():
            if name.startswith(root + "include/fmt/") and name.endswith(".h"):
                files[name[len(root):]] = source.read(name)
        with tempfile.TemporaryDirectory() as temp:
            directory = Path(temp)
            (directory / "include/fmt").mkdir(parents=True)
            for name, data in files.items():
                (directory / name).write_bytes(data)
            for file in ("format", "os"):
                (directory / f"{file}.cc").write_bytes(source.read(root + f"src/{file}.cc"))
                subprocess.run(
                    [os.environ.get("CXX", "c++"), "-std=c++17", "-O2", "-I", "include",
                     "-c", f"{file}.cc", "-o", f"{file}.o"],
                    cwd=directory,
                    check=True,
                )
            subprocess.run(
                [os.environ.get("AR", "ar"), "rcs", "libfmt.a", "format.o", "os.o"],
                cwd=directory,
                check=True,
            )
            files["lib/libfmt.a"] = (directory / "libfmt.a").read_bytes()
    target_os, arch = subprocess.check_output(
        ["go", "env", "GOHOSTOS", "GOHOSTARCH"], text=True
    ).split()
    publish(archive, "static-library", files, artifacts=[
        {"os": target_os, "arch": arch, "abi": "default", "path": "lib/libfmt.a"},
    ])


def prepare_colony(archive):
    with upstream(
        "mattreecebentley/plf_colony",
        COLONY_COMMIT,
        "6316b11ca494aaadf4da5d747451cc40350d4cfb715a58c5dac26d38ca4f74b2",
    ) as source:
        root = f"plf_colony-{COLONY_COMMIT}/"
        files = {"LICENSE.md": source.read(root + "LICENSE.md")}
        for header in ("plf_colony.h", "plf_tools.h", "plf_tools_undef.h"):
            files[f"include/{header}"] = source.read(root + header)
    publish(archive, "header-only", files)


if __name__ == "__main__":
    for name, version, prepare in [
        ("fmt", FMT_VERSION, prepare_fmt),
        ("plf-colony", COLONY_VERSION, prepare_colony),
    ]:
        archive = PACKAGES / name / f"{version}.zip"
        if archive.is_file():
            print(f"Already published {archive.relative_to(PACKAGES.parent)}")
        else:
            prepare(archive)
