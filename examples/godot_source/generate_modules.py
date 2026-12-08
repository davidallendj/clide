"""Run Godot's module registration builders without SCons."""

import json
import sys
from pathlib import Path

from modules import modules_builders
from core import core_builders
from core.object import make_virtuals
from core.extension import make_wrappers


class Value:
    def __init__(self, value):
        self.value = value

    def read(self):
        return self.value


mode, manifest, output = sys.argv[1:]
builders = {
    "enabled": modules_builders.modules_enabled_builder,
    "registration": modules_builders.register_module_types_builder,
}
if mode == "classes":
    core_builders.disabled_class_builder([output], [Value([])], None)
elif mode == "virtuals":
    make_virtuals.run([output], [], None)
elif mode == "wrappers":
    make_wrappers.run([output], [], None)
elif mode == "script-key":
    # Use the upstream default: no custom export encryption key.
    core_builders.encryption_key_builder([output], [Value(None)], None)
elif mode == "certificates":
    core_builders.make_certs_header([output], [manifest, Value(True), ""], None)
else:
    modules = json.loads(Path(manifest).read_text())
    builders[mode]([output], [Value(modules)], None)
