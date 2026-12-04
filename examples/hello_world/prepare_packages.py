"""Publish the pinned demo packages to the example's local registry directory."""

import hashlib
import io
import json
import os
from pathlib import Path
import subprocess
import tarfile
import tempfile
from urllib.request import urlopen
from zipfile import ZIP_DEFLATED, ZipFile


PACKAGES = Path(__file__).resolve().parent / "packages"


def download(url, sha256):
    with urlopen(url, timeout=30) as response:
        data = response.read()
    if hashlib.sha256(data).hexdigest() != sha256:
        raise SystemExit(f"SHA-256 mismatch: {url}")
    return io.BytesIO(data)


def publish(manifest, files):
    name, version = manifest["name"], manifest["version"]
    archive = PACKAGES / name / f"{version}.zip"
    archive.parent.mkdir(parents=True, exist_ok=True)
    # Stage the archive in the same directory so the registry cannot see a partial ZIP.
    with tempfile.TemporaryDirectory(dir=archive.parent) as temp:
        path = Path(temp) / archive.name
        with ZipFile(path, "w", compression=ZIP_DEFLATED) as bundle:
            bundle.writestr("manifest.json", json.dumps(manifest, indent=2) + "\n")
            for name, data in sorted(files.items()):
                bundle.writestr(name, data)
        path.replace(archive)
    print(f"Published {archive.relative_to(PACKAGES.parent)}")


def publish_sqlite():
    target_os, arch = subprocess.check_output(
        ["go", "env", "GOHOSTOS", "GOHOSTARCH"], text=True
    ).split()
    source = download(
        "https://www.sqlite.org/2025/sqlite-amalgamation-3500400.zip",
        "1d3049dd0f830a025a53105fc79fd2ab9431aea99e137809d064d8ee8356b032",
    )
    with ZipFile(source) as upstream, tempfile.TemporaryDirectory() as temp:
        prefix = "sqlite-amalgamation-3500400/"
        header = upstream.read(prefix + "sqlite3.h")
        directory = Path(temp)
        (directory / "sqlite3.h").write_bytes(header)
        (directory / "sqlite3.c").write_bytes(upstream.read(prefix + "sqlite3.c"))
        # The demo doesn't need threading or loadable extensions.
        subprocess.run(
            [
                os.environ.get("CC", "cc"), "-O2", "-DSQLITE_THREADSAFE=0",
                "-DSQLITE_OMIT_LOAD_EXTENSION", "-c", "sqlite3.c", "-o", "sqlite3.o",
            ],
            cwd=directory,
            check=True,
        )
        subprocess.run(
            [os.environ.get("AR", "ar"), "rcs", "libsqlite3.a", "sqlite3.o"],
            cwd=directory,
            check=True,
        )
        publish(
            {
                "schema": 1,
                "name": "sqlite",
                "version": "3.50.4",
                "kind": "static-library",
                "include_dirs": ["include"],
                "artifacts": [
                    {"os": target_os, "arch": arch, "abi": "default", "path": "lib/libsqlite3.a"}
                ],
            },
            {
                "include/sqlite3.h": header,
                "lib/libsqlite3.a": (directory / "libsqlite3.a").read_bytes(),
            },
        )


def publish_rapidjson():
    source = download(
        "https://codeload.github.com/Tencent/rapidjson/tar.gz/refs/tags/v1.1.0",
        "bf7ced29704a1e696fbccf2a2b4ea068e7774fa37f6d7dd4039d0787f8bed98e",
    )
    files = {}
    root = "rapidjson-1.1.0/"
    with tarfile.open(fileobj=source, mode="r:gz") as upstream:
        for entry in upstream:
            name = entry.name.removeprefix(root)
            if entry.isfile() and (name == "license.txt" or name.startswith("include/rapidjson/")):
                with upstream.extractfile(entry) as member:
                    files[name] = member.read()
    publish(
        {
            "schema": 1,
            "name": "rapidjson",
            "version": "1.1.0",
            "kind": "header-only",
            "include_dirs": ["include"],
        },
        files,
    )


if __name__ == "__main__":
    for path, prepare in [
        ("sqlite/3.50.4.zip", publish_sqlite),
        ("rapidjson/1.1.0.zip", publish_rapidjson),
    ]:
        if (PACKAGES / path).is_file():
            print(f"Already published packages/{path}")
        else:
            prepare()
