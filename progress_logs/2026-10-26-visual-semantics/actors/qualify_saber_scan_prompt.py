#!/usr/bin/env python3
"""Retain two settled pre-press views for direct Scan-prompt review; no inputs."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time

from read_saber_ghost import ScannerReader
from run_saber_ghost_restart import qualify_prompt_pair

p = argparse.ArgumentParser(description=__doc__)
p.add_argument("--pid", type=int, required=True)
p.add_argument("--guardian", type=lambda s: int(s, 0), required=True)
p.add_argument("--output", type=Path, required=True)
a = p.parse_args()
a.output.mkdir(exist_ok=False)
reader = ScannerReader(a.pid, a.guardian)
pairs, pose = [], None
for index in range(2):
    before = reader.sample(0, allowed_revisions=(0, 1, 2))
    path = a.output / f"{index:02d}.png"
    subprocess.run([sys.executable, "/run/tools/rpcs3ctl.py", "screenshot", str(path), "--full-screen"], check=True, stdout=subprocess.DEVNULL)
    after = reader.sample(0, allowed_revisions=(0, 1, 2))
    pair = dict(image=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest(), before=before, after=after)
    pairs.append(pair)
    # Preserve rejected before/after values before any refusal.
    (a.output / "pairs.json").write_text(json.dumps(pairs, indent=2) + "\n")
    current = qualify_prompt_pair(before, after)
    if pose is not None and current != pose:
        raise RuntimeError("pre-press pose changed between the two prompt originals")
    pose = current
    time.sleep(.5)
print(json.dumps(dict(status="settled native/source brackets; direct visual review required", images=[x["image"] for x in pairs])))
