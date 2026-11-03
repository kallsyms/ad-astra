#!/usr/bin/env python3
"""Install the exact private008 delta and sequentially check/native-decode/build."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import time

ROOT = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/personal-respawn-build-008")
SOURCE = Path("/tmp/d1-visual-semantics-20261026/environment-personal-respawn-source")
INPUT = Path("/tmp/d1-visual-semantics-20261026/personal-respawn-review-008")
BASE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/environment-personal-respawn-source-008/source-manifest.json")
GO = Path("/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/go")
BINARY = Path("/home/nickgregory/d1-visual-semantics-20261026/environment/bin/d1-v2-server-environment-personal-respawn008")
DELTA = [
    ("personal-respawn-key-008.go.txt", "v2/internal/bap/environment_personal_respawn.go",
     "401cf788f8d9a77f42c3475938ff0e6a7b87699038858636c5aca897b9564cf4"),
    ("personal-respawn-key-008-test.go.txt", "v2/internal/bap/environment_personal_respawn_test.go",
     "3eb781786b1a4993e99af1fe52254a8abc25c3bb76166e7494b9261694674e00"),
    ("personal-respawn-probe-fixture-008.go.txt", "v2/internal/bap/visual_semantics_probe_fixture.go",
     "886f0a4ebdfe3e899ac02151d10afb2b6dd1c2d6f72223d9dffa355794945e42"),
]


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def manifest():
    result = []
    for path in sorted(SOURCE.rglob("*")):
        if path.is_symlink():
            raise RuntimeError("unexpected source symlink")
        if path.is_file():
            result.append({"path": str(path.relative_to(SOURCE)), "bytes": path.stat().st_size,
                           "sha256": sha(path)})
    return result


if ROOT.exists() or BINARY.exists():
    raise SystemExit("refusing existing output directory or binary")
assert sha(BASE) == "5c8f46943dca718b1cf15c5f64c350ab27526015f6bde6a0dd4cf486826b7bcc"
baseline = json.loads(BASE.read_text())
assert manifest() == baseline
for name, _, expected in DELTA:
    assert sha(INPUT / name) == expected
ROOT.mkdir(parents=True)
receipt = {"status": "running", "source": str(SOURCE), "base_manifest": str(BASE),
           "base_manifest_sha256": sha(BASE), "base_files": len(baseline),
           "gomaxprocs": 2, "package_parallelism": 2, "steps": [], "delta": []}


def save():
    (ROOT / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")


try:
    for name, relative, expected in DELTA:
        target = SOURCE / relative
        before = sha(target) if target.exists() else None
        shutil.copyfile(INPUT / name, target)
        assert sha(target) == expected
        receipt["delta"].append({"source": name, "target": relative, "before_sha256": before,
                                 "sha256": expected})
    before = manifest()
    expected = {row["path"]: row["sha256"] for row in baseline}
    expected.update({relative: digest for _, relative, digest in DELTA})
    assert {row["path"]: row["sha256"] for row in before} == expected
    assert len(before) == 3501
    (ROOT / "source-before.json").write_text(json.dumps(before, indent=2) + "\n")
    receipt["source_before_sha256"] = sha(ROOT / "source-before.json")
    temp = Path("/tmp/d1-visual-semantics-20261026/personal-respawn-build-tmp-008")
    temp.mkdir(exist_ok=True)
    environment = dict(os.environ, GOMAXPROCS="2", GOCACHE="/home/nickgregory/.cache/go-build",
                       TMPDIR=str(temp), GOTMPDIR=str(temp), PYTHONDONTWRITEBYTECODE="1")

    def run(name, argv):
        start = time.time()
        log = ROOT / (name + ".jsonl")
        with log.open("xb") as output:
            result = subprocess.run(argv, cwd=SOURCE, env=environment, stdout=output,
                                    stderr=subprocess.STDOUT, check=False)
        step = {"name": name, "argv": [str(value) for value in argv], "exit": result.returncode,
                "start_unix": start, "end_unix": time.time(), "log": str(log), "log_sha256": sha(log)}
        receipt["steps"].append(step)
        save()
        print(json.dumps(step), flush=True)
        if result.returncode:
            raise RuntimeError(name + " failed")

    run("focused-checks", [str(GO), "test", "-json", "-p", "2", "./v2/internal/bap",
                           "-run", "^TestEnvironmentPersonalRespawn", "-count=1"])
    run("pristine-native", ["python3", str(INPUT / "personal-respawn-pristine-008.py"),
                            "--log", str(ROOT / "focused-checks.jsonl"),
                            "--output", str(ROOT / "pristine-native-proof.json")])
    run("existing-checks", [str(GO), "test", "-json", "-p", "2", "./v2/internal/bap", "-run",
                            "^(TestVisualProbe|TestEnvironmentTrialWorldTime|TestGlobalActivityVariablesAndWorldRoleAreIndependent$|TestActivityGlobals|TestSelectedAccountPublication|TestRestorationLocalInitializationPreservesOwnershipAndGlobals$)",
                            "-count=1"])
    run("build", [str(GO), "build", "-p", "2", "-o", str(BINARY), "./v2/cmd/d1-v2-server"])
    after = manifest()
    assert after == before
    (ROOT / "source-after.json").write_text(json.dumps(after, indent=2) + "\n")
    receipt.update(status="PASS", source_after_sha256=sha(ROOT / "source-after.json"),
                   source_files=len(after), binary=str(BINARY), binary_bytes=BINARY.stat().st_size,
                   binary_sha256=sha(BINARY), native_proof_sha256=sha(ROOT / "pristine-native-proof.json"))
except Exception as error:
    receipt.update(status="FAILED; no dependent step launched", error_type=type(error).__name__,
                   error=str(error))
    save()
    raise
save()
print(json.dumps({"status": receipt["status"], "receipt": str(ROOT / "receipt.json"),
                  "receipt_sha256": sha(ROOT / "receipt.json"), "binary_sha256": receipt["binary_sha256"]}), flush=True)
