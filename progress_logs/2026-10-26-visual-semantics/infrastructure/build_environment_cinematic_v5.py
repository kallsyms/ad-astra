#!/usr/bin/env python3
"""Validate the reviewed private cinematic overlay without launching it."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time


SOURCE = Path("/tmp/d1-visual-semantics-20261026/environment-source")
TASK = Path("/home/nickgregory/d1-visual-semantics-20261026/environment")
OUTPUT = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/cinematic-v5-build")
APPROVAL = Path("/tmp/d1-visual-semantics-20261026/cinematic-v5-approved-source.json")
GO = "/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/go"
BINARY = TASK / "bin/d1-v2-server-environment-cinematic-v5"


def sha(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def manifest():
    return [{"path": str(path.relative_to(SOURCE)), "bytes": path.stat().st_size, "sha256": sha(path)}
            for path in sorted(SOURCE.rglob("*")) if path.is_file()]


def main():
    approved = json.loads(APPROVAL.read_text())
    assert len(approved["files"]) == 3
    for row in approved["files"]:
        path = Path(row["source"])
        assert path.is_relative_to(SOURCE)
        assert sha(path) == row["sha256"], "reviewed source mismatch: " + str(path)
    OUTPUT.mkdir(mode=0o700)
    assert not BINARY.exists(), "preserve any existing variant output"
    before = manifest()
    source_manifest = OUTPUT / "source-manifest.json"
    source_manifest.write_text(json.dumps(before, indent=2) + "\n")
    temp = Path("/tmp/d1-visual-semantics-20261026/environment-v5-build-temp")
    temp.mkdir(exist_ok=True)
    environment = dict(os.environ, GOMAXPROCS="2", GOTOOLCHAIN="local", GOTMPDIR=str(temp),
                       GOCACHE="/home/nickgregory/.cache/go-build")
    receipt = {"source": str(SOURCE), "approved_source": approved, "source_files": len(before),
               "source_manifest": str(source_manifest), "source_manifest_sha256": sha(source_manifest),
               "go": GO, "gomaxprocs": 2, "build_parallelism": 2, "steps": [],
               "no_launch": True, "status": "running"}

    def save():
        (OUTPUT / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")

    def run(name, arguments, tests=False):
        log = OUTPUT / (name + ".log")
        started = time.monotonic()
        with log.open("w") as stream:
            result = subprocess.run([GO] + arguments, cwd=SOURCE, env=environment,
                                    stdout=stream, stderr=subprocess.STDOUT)
        record = {"name": name, "command": [GO] + arguments, "exit": result.returncode,
                  "seconds": round(time.monotonic() - started, 3),
                  "log": str(log), "log_sha256": sha(log)}
        if tests:
            events = []
            for line in log.read_text().splitlines():
                try:
                    events.append(json.loads(line))
                except json.JSONDecodeError:
                    continue
            record["passed_tests"] = sorted({event["Test"] for event in events
                                             if event.get("Action") == "pass" and event.get("Test")})
        receipt["steps"].append(record)
        save()
        print(json.dumps({key: value for key, value in record.items() if key not in {"command", "passed_tests"}}), flush=True)
        assert result.returncode == 0, name + " failed; preserve this attempt"
        if tests:
            assert record["passed_tests"], "refuse a successful empty test selection"

    save()
    try:
        run("private-focused-tests", ["test", "-json", "-p", "2", "./v2/internal/bap", "-run",
             "^(TestEnvironmentGuardianMovie|TestVisualProbe|TestEnvironmentTowerPerformance|TestEnvironmentTrialWorldTime)", "-count=1"], tests=True)
        run("guardian-cinematic-startup-tests", ["test", "-json", "-p", "2", "./v2/internal/bap", "-run",
             "^(TestGuardianObservedMoviesSurviveReplacement|TestGuardianStartupCombinedAndSeparateFeedback|TestGuardianIntroRetirementWaitsForMovieWrite|TestGuardianSuccessorWaitsForRetirementReceipt|TestGuardianShipCinematicWaitsForMatchingContentAndDoesNotRestart)$", "-count=1"], tests=True)
        run("build", ["build", "-p", "2", "-o", str(BINARY), "./v2/cmd/d1-v2-server"])
        assert manifest() == before, "source changed while testing/building"
        receipt.update(status="passed", source_unchanged=True, binary=str(BINARY),
                       binary_sha256=sha(BINARY), binary_bytes=BINARY.stat().st_size)
        save()
        print(json.dumps({key: receipt[key] for key in ["status", "binary", "binary_sha256", "source_unchanged"]}), flush=True)
    except Exception as error:
        receipt.update(status="failed", error=str(error))
        save()
        raise


if __name__ == "__main__":
    main()
