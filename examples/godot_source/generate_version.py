"""Adapt SCons value nodes to Godot 4.5.1's upstream version builders."""

import sys
from pathlib import Path

import methods
from core import core_builders


class Value:
    def __init__(self, value):
        self.value = value

    def read(self):
        return self.value


mode, output = sys.argv[1:]
if mode == "header":
    info = methods.get_version_info(silent=True)
    if (info["major"], info["minor"], info["patch"], info["status"]) != (4, 5, 1, "stable"):
        raise SystemExit("This adapter expects Godot 4.5.1-stable")
    info["build"] = "clide_probe"
    core_builders.version_info_builder([output], [Value(info)], None)
elif mode == "source":
    core_builders.version_hash_builder([output], [Value({
        "git_hash": "f62fdbde15035c5576dad93e586201f4d41ef0cb",
        "git_timestamp": 0,
    })], None)
else:
    raise SystemExit(f"Unknown generator mode: {mode}")
