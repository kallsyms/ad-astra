#!/usr/bin/env python3
"""Retain008's missing-fixture failure; rerun that unchanged test and build."""

import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

SOURCE = Path("/tmp/d1-visual-semantics-20261026/environment-personal-respawn-source")
FIRST = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/personal-respawn-build-008")
ROOT = FIRST.with_name("personal-respawn-build-008-002")
GO = "/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/go"
BINARY = Path("/home/nickgregory/d1-visual-semantics-20261026/environment/bin/d1-v2-server-environment-personal-respawn008")
FIXTURE = "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl"
FIXTURE_SHA = "f2c98a8cb8e38ae4b87e1236e587d40cf514a71d3223fce2994ede1d78e52099"


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def manifest():
    rows = []
    for path in sorted(SOURCE.rglob("*")):
        if path.is_symlink():
            raise RuntimeError("source symlink")
        if path.is_file():
            rows.append({"path": str(path.relative_to(SOURCE)), "bytes": path.stat().st_size, "sha256": sha(path)})
    return rows


if ROOT.exists() or BINARY.exists():
    raise SystemExit("refusing existing resumed outputs")
original_receipt = json.loads((FIRST / "receipt.json").read_text())
assert original_receipt["status"].startswith("FAILED")
assert [step["exit"] for step in original_receipt["steps"]] == [0, 0, 1]
assert sha(SOURCE / FIXTURE) == FIXTURE_SHA
expected = {row["path"]: row["sha256"] for row in json.loads((FIRST / "source-before.json").read_text())}
expected[FIXTURE] = FIXTURE_SHA
before = manifest()
assert len(before) == 3502
assert {row["path"]: row["sha256"] for row in before} == expected
failed = [json.loads(line) for line in (FIRST / "existing-checks.jsonl").read_text().splitlines()]
assert [event["Test"] for event in failed if event.get("Action") == "fail" and "Test" in event] == ["TestRestorationLocalInitializationPreservesOwnershipAndGlobals"]
ROOT.mkdir()
(ROOT / "source-before.json").write_text(json.dumps(before, indent=2) + "\n")
receipt = {"status": "running", "source": str(SOURCE), "gomaxprocs": 2, "package_parallelism": 2,
           "prior_failed_receipt": str(FIRST / "receipt.json"), "prior_receipt_sha256": sha(FIRST / "receipt.json"),
           "unchanged_code_delta": original_receipt["delta"], "reuse_passed_steps": original_receipt["steps"][:2],
           "existing_passed_before": [event["Test"] for event in failed if event.get("Action") == "pass" and "Test" in event],
           "added_nonserving_test_fixture": {"path": FIXTURE, "bytes": (SOURCE / FIXTURE).stat().st_size,
                                             "sha256": FIXTURE_SHA, "tracked_git_blob": "aa4701f4658a8a28e0220ed0c71ceb66be331e4f"},
           "source_before_sha256": sha(ROOT / "source-before.json"), "steps": []}
environment = dict(os.environ, GOMAXPROCS="2", GOCACHE="/home/nickgregory/.cache/go-build",
                   TMPDIR="/tmp/d1-visual-semantics-20261026/personal-respawn-build-tmp-008",
                   GOTMPDIR="/tmp/d1-visual-semantics-20261026/personal-respawn-build-tmp-008")


def save():
    (ROOT / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")


def run(name, argv):
    start = time.time()
    log = ROOT / (name + ".jsonl")
    with log.open("xb") as output:
        result = subprocess.run(argv, cwd=SOURCE, env=environment, stdout=output,
                                stderr=subprocess.STDOUT, check=False)
    step = {"name": name, "argv": argv, "exit": result.returncode, "start_unix": start,
            "end_unix": time.time(), "log": str(log), "log_sha256": sha(log)}
    receipt["steps"].append(step)
    save()
    print(json.dumps(step), flush=True)
    if result.returncode:
        raise RuntimeError(name + " failed")


try:
    run("unchanged-restoration-test", [GO, "test", "-json", "-p", "2", "./v2/internal/bap", "-run",
                                       "^TestRestorationLocalInitializationPreservesOwnershipAndGlobals$", "-count=1"])
    run("build", [GO, "build", "-p", "2", "-o", str(BINARY), "./v2/cmd/d1-v2-server"])
    after = manifest()
    assert after == before
    (ROOT / "source-after.json").write_text(json.dumps(after, indent=2) + "\n")
    receipt.update(status="PASS", source_files=len(after), source_after_sha256=sha(ROOT / "source-after.json"),
                   binary=str(BINARY), binary_bytes=BINARY.stat().st_size, binary_sha256=sha(BINARY),
                   native_proof=str(FIRST / "pristine-native-proof.json"),
                   native_proof_sha256=sha(FIRST / "pristine-native-proof.json"))
except Exception as error:
    receipt.update(status="FAILED; no dependent step launched", error_type=type(error).__name__, error=str(error))
    save()
    raise
save()
print(json.dumps({"status": receipt["status"], "receipt": str(ROOT / "receipt.json"),
                  "receipt_sha256": sha(ROOT / "receipt.json"), "binary_sha256": receipt["binary_sha256"]}), flush=True)
