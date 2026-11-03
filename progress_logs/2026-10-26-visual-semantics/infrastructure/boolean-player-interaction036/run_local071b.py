"""Validate explicit local-bound native mission admission on exact EPYC trees."""

import hashlib
import json
import os
from pathlib import Path
import subprocess
import time


ROOT = Path("/tmp/d1-mission-local-lease071")
EVIDENCE = ROOT / "evidence"
environment = dict(os.environ, GOMAXPROCS="2")
commands = [
    ("expected-before", "source-before071b", ["go", "test", "-p", "2", "./v2/internal/bap", "-run", "^TestMissionGroupLocalBoundBareGuestRetainsPrimaryBeforeAuxiliary$", "-count=1", "-json"]),
    ("focused", "source071b", ["go", "test", "-p", "2", "./v2/internal/bap", "-run", "^(TestMissionGroup.*(BareGuest|NativeBareGuest)|TestGeneratedMission|TestSharedTowerReservedFireteamModeZeroAdmission)", "-count=1", "-json"]),
    ("race", "source071b", ["go", "test", "-race", "-p", "2", "./v2/internal/bap", "-run", "^TestMissionGroup(LocalBoundBareGuest|NativeBareGuest)", "-count=1", "-json"]),
    ("staticcheck", "source071b", ["go", "run", "honnef.co/go/tools/cmd/staticcheck@v0.8.1", "./v2/internal/bap"]),
    ("build", "source071b", ["go", "build", "-p", "2", "-o", str(ROOT / "server071"), "./v2/cmd/d1-v2-server"]),
]
results = []
for name, tree, command in commands:
    started = time.time()
    phase_environment = dict(environment)
    if name == "build":
        phase_environment["CGO_ENABLED"] = "0"
    log = EVIDENCE / (name + "071b.log")
    with log.open("xb") as stream:
        process = subprocess.run(command, cwd=ROOT / tree, env=phase_environment,
                                 stdout=stream, stderr=subprocess.STDOUT)
    events = []
    if name in ("expected-before", "focused", "race"):
        events = [json.loads(line) for line in log.read_text().splitlines() if line.startswith("{")]
    row = {"name": name, "tree": tree, "command": command, "exit": process.returncode,
           "seconds": time.time() - started, "log_sha256": hashlib.sha256(log.read_bytes()).hexdigest(),
           "top_level_passes": sum(e.get("Action") == "pass" and bool(e.get("Test")) and "/" not in e["Test"] for e in events),
           "test_passes_including_subtests": sum(e.get("Action") == "pass" and bool(e.get("Test")) for e in events),
           "failures": [e.get("Test", "package") for e in events if e.get("Action") == "fail"]}
    results.append(row)
    (EVIDENCE / "execution071b.json").write_text(json.dumps(results, indent=2) + "\n")
    print(json.dumps(row), flush=True)
    if name == "expected-before":
        assert process.returncode != 0 and "replacement mission does not match retired primary ownership" in log.read_text()
    elif process.returncode:
        raise SystemExit(process.returncode)
binary = ROOT / "server071"
print(json.dumps({"binary_bytes": binary.stat().st_size,
                  "binary_sha256": hashlib.sha256(binary.read_bytes()).hexdigest()}), flush=True)
