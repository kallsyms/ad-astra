"""Bounded private cold-S01 validation on the exact physical EPYC snapshot."""

import hashlib
import json
import os
from pathlib import Path
import subprocess
import time


ROOT = Path("/tmp/d1-paired-boolean070")
SOURCE = ROOT / "source070"
EVIDENCE = ROOT / "evidence"
environment = dict(os.environ, GOMAXPROCS="2")
results = []
commands = [
    ("focused", ["go", "test", "-p", "2", "./v2/internal/bap", "-run", "^(TestPairedBoolean067|TestSharedTowerReservedFireteamModeZeroAdmission)", "-count=1", "-v"]),
    ("race", ["go", "test", "-race", "-p", "2", "./v2/internal/bap", "-run", "^(TestPairedBoolean067|TestSharedTowerReservedFireteamModeZeroAdmission)", "-count=1", "-v"]),
    ("staticcheck", ["go", "run", "honnef.co/go/tools/cmd/staticcheck@v0.8.1", "./v2/internal/bap"]),
    ("build", ["go", "build", "-p", "2", "-o", str(ROOT / "server070"), "./v2/cmd/d1-v2-server"]),
]
for name, command in commands:
    phase_environment = dict(environment)
    if name == "build":
        phase_environment["CGO_ENABLED"] = "0"
    if name in ("focused", "race"):
        output = EVIDENCE / (name + "-bodies")
        output.mkdir()
        phase_environment["D1_PAIRED_BOOLEAN_OUTPUT"] = str(output)
    started = time.time()
    log = EVIDENCE / (name + ".log")
    with log.open("xb") as stream:
        completed = subprocess.run(command, cwd=SOURCE, env=phase_environment,
                                   stdout=stream, stderr=subprocess.STDOUT)
    result = {"name": name, "command": command, "exit": completed.returncode,
              "seconds": time.time() - started,
              "log_sha256": hashlib.sha256(log.read_bytes()).hexdigest()}
    results.append(result)
    print(json.dumps(result), flush=True)
    (EVIDENCE / "execution070.json").write_text(json.dumps(results, indent=2) + "\n")
    if completed.returncode:
        raise SystemExit(completed.returncode)
binary = ROOT / "server070"
print(json.dumps({"binary_bytes": binary.stat().st_size,
                  "binary_sha256": hashlib.sha256(binary.read_bytes()).hexdigest()}), flush=True)
