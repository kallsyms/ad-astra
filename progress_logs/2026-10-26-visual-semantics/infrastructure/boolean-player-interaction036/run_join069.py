"""Validate the exact three-path production admission correction on EPYC."""

import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

ROOT = Path("/tmp/d1-tower-fireteam-mode069")
SOURCE = ROOT / "source069"
EVIDENCE = ROOT / "evidence"
environment = dict(os.environ, GOMAXPROCS="2")
commands = [
    ("tower-fireteam", ["go", "test", "-p", "2", "./v2/internal/bap", "-run", "^Test.*(Tower|Fireteam)", "-count=1", "-json"]),
    ("race", ["go", "test", "-race", "-p", "2", "./v2/internal/bap", "-run", "^TestSharedTower(ReservedFireteamModeZeroAdmission|ModeZeroDoesNotAuthorizeOtherRoutes)$", "-count=1", "-json"]),
    ("staticcheck", ["go", "run", "honnef.co/go/tools/cmd/staticcheck@v0.8.1", "./v2/internal/bap"]),
    ("build", ["go", "build", "-p", "2", "-o", str(ROOT / "server069"), "./v2/cmd/d1-v2-server"]),
]
results = []
for name, command in commands:
    log = EVIDENCE / (name + "069.log")
    started = time.time()
    with log.open("xb") as stream:
        process = subprocess.run(command, cwd=SOURCE, env=environment,
                                 stdout=stream, stderr=subprocess.STDOUT)
    row = {"name": name, "command": command, "exit": process.returncode,
           "seconds": time.time() - started,
           "log_sha256": hashlib.sha256(log.read_bytes()).hexdigest()}
    if name in ("tower-fireteam", "race"):
        events = [json.loads(line) for line in log.read_text().splitlines() if line.startswith("{")]
        row["top_level_passes"] = sum(event.get("Action") == "pass" and bool(event.get("Test"))
                                      and "/" not in event["Test"] for event in events)
        row["all_test_passes"] = sum(event.get("Action") == "pass" and bool(event.get("Test")) for event in events)
        row["failures"] = [event.get("Test", "package") for event in events if event.get("Action") == "fail"]
    results.append(row)
    (EVIDENCE / "execution069.json").write_text(json.dumps(results, indent=2) + "\n")
    print(json.dumps(row), flush=True)
    if process.returncode:
        raise SystemExit(process.returncode)
binary = ROOT / "server069"
print(json.dumps({"binary_sha256": hashlib.sha256(binary.read_bytes()).hexdigest(),
                  "binary_bytes": binary.stat().st_size}), flush=True)
