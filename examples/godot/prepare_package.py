"""Publish a pinned official Godot editor for native Linux x86-64."""

import hashlib
import json
import platform
import shutil
import tempfile
from pathlib import Path
from urllib.request import urlopen
from zipfile import ZIP_DEFLATED, ZipFile

VERSION = "4.5.1"
TAG = VERSION + "-stable"
BINARY = f"Godot_v{TAG}_linux.x86_64"
ROOT = Path(__file__).resolve().parent


def download(url, path, expected):
    digest = hashlib.sha256()
    with urlopen(url, timeout=60) as source, path.open("wb") as dest:
        while chunk := source.read(1 << 20):
            dest.write(chunk)
            digest.update(chunk)
    if digest.hexdigest() != expected:
        raise SystemExit(f"SHA-256 mismatch: {url}")


def main():
    if platform.system() != "Linux" or platform.machine() != "x86_64":
        raise SystemExit("This example packages the Linux x86-64 editor only.")
    dest = ROOT / "packages" / "godot" / f"{VERSION}.zip"
    if dest.exists():
        print(f"Already published: {dest}")
        return
    dest.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=dest.parent) as temp:
        scratch = Path(temp)
        upstream = scratch / "official.zip"
        download(
            f"https://github.com/godotengine/godot-builds/releases/download/{TAG}/{BINARY}.zip",
            upstream, "02ec53d1cc7dbb9cc6355393c61b9ab43d1244751a124f10248a4802830788cd",
        )
        manifest = {
            "schema": 1, "name": "godot", "version": VERSION, "kind": "executable",
            "artifacts": [{"os": "linux", "arch": "amd64", "abi": "default", "path": "bin/godot"}],
        }
        staged = scratch / "godot.zip"
        with ZipFile(staged, "w", compression=ZIP_DEFLATED) as out, ZipFile(upstream) as src:
            out.writestr("manifest.json", json.dumps(manifest, indent=2) + "\n")
            with src.open(BINARY) as source, out.open("bin/godot", "w") as binary:
                shutil.copyfileobj(source, binary)
            for name, sha in (
                ("LICENSE.txt", "b0435e3b3e4e55238f05f4b306f30524a1b2e20147810d436eaa554fa6855c80"),
                ("COPYRIGHT.txt", "2039020f520ebd55592070ede2ef38dfbc28a6550140008da004143872789e5d"),
            ):
                path = scratch / name
                download(f"https://raw.githubusercontent.com/godotengine/godot/{TAG}/{name}", path, sha)
                out.write(path, name)
        staged.rename(dest)
    print(f"Published: {dest}")


if __name__ == "__main__":
    main()
