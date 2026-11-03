#!/usr/bin/env python3
"""Save one exclusive original through rpcs3ctl and refresh a disposable preview."""
import argparse
from pathlib import Path
import subprocess
import sys

from PIL import Image

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("name")
args = parser.parse_args()
if not args.name.replace("-", "").replace("_", "").isalnum():
    parser.error("bounded alphanumeric frame name required")
root = Path("/run/evidence/fixture/b9-restriction-hud001/screens")
target = root / (args.name + ".png")
if target.exists():
    raise RuntimeError("refuse existing original")
subprocess.run([sys.executable, "/run/tools/rpcs3ctl.py", "screenshot", str(target),
                "--full-screen"], check=True)
with Image.open(target) as original:
    preview = original.convert("RGB")
    preview.thumbnail((960, 540))
    preview.save(root / "preview-current.jpg", quality=76)
