#!/usr/bin/env python3
"""Install the exact private cold012 delta and sequentially check/native-decode/build."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import time

ROOT = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/personal-respawn-build-012")
SOURCE = Path("/tmp/d1-visual-semantics-20261026/environment-personal-respawn-cold-source")
INPUT = Path("/tmp/d1-visual-semantics-20261026/personal-respawn-review-012")
BASE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/personal-respawn-build-008-002/source-after.json")
GO = Path("/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/go")
BINARY = Path("/home/nickgregory/d1-visual-semantics-20261026/environment/bin/d1-v2-server-environment-personal-respawn012")
DELTA = [
    ('personal-respawn-initial-012.go.txt', 'v2/internal/bap/environment_personal_respawn_initial.go',
     'e3c8eae317970947414773a060e8fceb570a0f86d6304603a83f58c5cbba3df1'),
    ('personal-respawn-initial-012-test.go.txt', 'v2/internal/bap/environment_personal_respawn_initial_test.go',
     '4fe0b798d2c1b1c8dbc29802aca5e3797a2157dd08ebaa3f34ed50a60bba2aa9'),
    ('personal-respawn-initial-core-012.go.txt', 'v2/internal/bap/selected_account_core.go',
     'e70a6672776bee62937d706bd5e3f1ba0b7866dc5a04f45020fa76ed60d06ede'),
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
assert sha(BASE) == "e095c0ff9094be97c58bdff69c8364293960aca6e291f89fb8a48c8e886b3a51"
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
    assert len(before) == 3504
    (ROOT / "source-before.json").write_text(json.dumps(before, indent=2) + "\n")
    receipt["source_before_sha256"] = sha(ROOT / "source-before.json")
    temp = Path("/tmp/d1-visual-semantics-20261026/personal-respawn-build-tmp-012")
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
                           "-run", "^TestEnvironmentPersonalRespawnInitial", "-count=1"])
    run("pristine-native", ["python3", str(INPUT / "personal-respawn-initial-pristine-012.py"),
                            "--log", str(ROOT / "focused-checks.jsonl"),
                            "--output", str(ROOT / "pristine-native-proof.json")])
    run("existing-checks", [str(GO), "test", "-json", "-p", "2", "./v2/internal/bap", "-run",
                            "^(TestVisualProbe|TestEnvironmentTrialWorldTime|TestGeneratedTowerAdmissionOwnsIdentityAndLifetime$|TestRestorationDirectorAndReturnToTower$|TestGlobalActivityVariablesAndWorldRoleAreIndependent$|TestActivityGlobals|TestSelectedAccountPublication|TestRestorationLocalInitializationPreservesOwnershipAndGlobals$)",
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
