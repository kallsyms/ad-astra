#!/usr/bin/env python3
"""Run one bounded offline codec overlay against retained initial-load traces."""
from pathlib import Path
import hashlib
import json
import os
import subprocess
import time

BASE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001")
ROOT = BASE / "initial-load-retained016"
SOURCE = Path("/tmp/d1-visual-semantics-20261026/environment-object-timer-source")
FILM_SOURCE = Path("/tmp/d1-visual-semantics-20261026/environment-cinematic203-source")
FILES = ["activity_global_definition.go", "selected_account_core.go",
         "single_film_cinematic.go", "hero_return.go", "crotas_end.go"]


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


film_manifest = json.loads((BASE / "cinematic203-earned019/source-after019.json").read_text())
film_manifest = {row["path"]: row["sha256"] for row in film_manifest}
timer_manifest = json.loads((BASE / "object-timer-build006/source-after009.json").read_text())
source_rows = []
for name in FILES:
    relative = "v2/internal/bap/" + name
    current = SOURCE / relative
    original_film = FILM_SOURCE / relative
    wanted_timer = timer_manifest[relative]
    if isinstance(wanted_timer, dict):
        wanted_timer = wanted_timer["sha256"]
    actual = sha(current)
    assert actual == sha(original_film) == film_manifest[relative] == wanted_timer, relative
    destination = ROOT / (name + ".txt")
    destination.write_bytes(current.read_bytes())
    source_rows.append(dict(path=relative, sha256=actual, both_frozen_manifests_match=True))

overlay_target = SOURCE / "v2/internal/bap/environment_initial_load_retained016_test.go"
assert not overlay_target.exists()
overlay = ROOT / "overlay016.json"
overlay.write_text(json.dumps({"Replace": {str(overlay_target): str(ROOT / "initial-load-retained016-test.go.txt")}}, indent=2) + "\n")
environment = os.environ.copy()
environment.update(GOMAXPROCS="2", GOTOOLCHAIN="local",
                   GOCACHE="/tmp/d1-visual-semantics-20261026/go-native-cache",
                   GOTMPDIR="/tmp/d1-visual-semantics-20261026/go-tmp-initial-load016")
Path(environment["GOTMPDIR"]).mkdir(exist_ok=True)
go = "/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/go"
command = [go, "test", "-overlay", str(overlay), "-p", "2", "-count=1",
           "-run", "^TestEnvironmentInitialLoadRetained016$", "-v", "./v2/internal/bap"]
started = time.time()
result = subprocess.run(command, cwd=SOURCE, env=environment, capture_output=True, text=True, timeout=180)
(ROOT / "decode.stdout").write_text(result.stdout)
(ROOT / "decode.stderr").write_text(result.stderr)
for row in source_rows:
    assert sha(SOURCE / row["path"]) == row["sha256"], row["path"]
assert not overlay_target.exists()
receipt = dict(started=started, ended=time.time(), command=command, exit_code=result.returncode,
               stdout=result.stdout, stderr=result.stderr, GOMAXPROCS=2,
               scope="One offline retained-trace codec test through Go overlay. No server/emulator/build, production source, fixture, or request mutation.",
               frozen_source_files=source_rows, source_files_held_after=True,
               overlay_target_created=False, test_sha256=sha(ROOT / "initial-load-retained016-test.go.txt"))
if result.returncode == 0:
    receipt["decoded_loads_sha256"] = sha(ROOT / "decoded-loads016.json")
(ROOT / "decode-receipt016.json").write_text(json.dumps(receipt, indent=2) + "\n")
print(json.dumps(receipt))
assert result.returncode == 0
