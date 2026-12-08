import sys
from pathlib import Path

version = int(Path(sys.argv[1]).read_text())
Path(sys.argv[2]).write_text(f"#define BUILD_VERSION {version}\n")
