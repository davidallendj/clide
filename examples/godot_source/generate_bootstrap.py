"""Dispatch Godot 4.5.1's upstream startup asset generators."""

import sys
from pathlib import Path

from core.extension import make_interface_dumper
from core import core_builders
from main import main_builders


mode, source, output = sys.argv[1:]
builders = {
    "interface": make_interface_dumper.run,
    "icon": main_builders.make_app_icon,
    "splash": main_builders.make_splash,
    "authors": core_builders.make_authors_header,
    "donors": core_builders.make_donors_header,
    "license": core_builders.make_license_header,
}
inputs = [source, "LICENSE.txt"] if mode == "license" else [source]
if mode == "rd-shader":
    from glsl_builders import build_rd_header

    build_rd_header(output, source)
elif mode == "platform":
    sys.path.append(str(Path(__file__).resolve().parent / "platform"))
    from platform_builders import register_platform_apis_builder

    class EmptyPlatformAPIs:
        def read(self):
            return []

    register_platform_apis_builder([output], [EmptyPlatformAPIs()], None)
else:
    builders[mode]([output], inputs, None)
