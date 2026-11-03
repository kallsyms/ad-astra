#!/usr/bin/env python3
"""Build the approved one-line spawn variant and separate offline helper."""

import hashlib
import json
import os
from pathlib import Path
import subprocess
import tarfile
import time


TASK = Path("/home/nickgregory/d1-visual-semantics-20261026/environment")
NATIVE = Path("/tmp/d1-visual-semantics-20261026")
NAS = Path("/mnt/srv/tmp/d1-visual-semantics-20261026")
SOURCE = NATIVE / "environment-spawn-source"
OUTPUT = NAS / "environment/trial-001/spawn-group-build-001"
GO = "/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/go"
HELPER_INPUT = NATIVE / "spawn-group-fixture.go.txt"
PATCH = NATIVE / "spawn-group-variant.patch"
HELPER = "v2/cmd/environment-crota-spawn-fixture/main.go"
SERVING = "v2/internal/bap/crotas_end.go"
HELPER_HASH = "9e2814f4758c168def348b1eef831fbf5b2cfb6193a64a64ccfa409c7279f074"
PATCH_HASH = "cecd7f90cf88a15ee38926eaa27fa9068146000ee13b93580f3e8be3c05de85a"
A_HASH = "eeb62d0a8bb06b079dc9c40d475321a8fab7807ed27566dfafc10a2c32e6b136"
B_HASH = "2191304c74e71e2cf53475d632961e443080eb962f48cb50ea2c72100ab2b713"
BINARY = TASK / "bin/d1-v2-server-environment-spawn-hall"
HELPER_BINARY = TASK / "bin/environment-crota-spawn-fixture"


def sha(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def manifest():
    return [{"path": str(path.relative_to(SOURCE)), "bytes": path.stat().st_size, "sha256": sha(path)}
            for path in sorted(SOURCE.rglob("*")) if path.is_file()]


def main():
    assert not SOURCE.exists() and not OUTPUT.exists(), "Preserve previous source/build attempts"
    assert not BINARY.exists() and not HELPER_BINARY.exists(), "Preserve prior binaries"
    assert sha(HELPER_INPUT) == HELPER_HASH and sha(PATCH) == PATCH_HASH
    baseline_path = NAS / "infrastructure/baseline-manifest.json"
    baseline = json.loads(baseline_path.read_text())
    assert baseline["source_digest"] == "c3faedefcc58f0a0f5ae0cef5f372ff08af4d67a7598bc02b76adf0d3bbd1659"
    archive_path = NAS / "infrastructure/source-snapshot.tar"
    OUTPUT.mkdir(mode=0o700)
    SOURCE.mkdir(mode=0o700)
    with tarfile.open(archive_path) as archive:
        assert all(member.isfile() or member.isdir() for member in archive.getmembers())
        archive.extractall(SOURCE, filter="data")
    expected = {row["path"]: row for row in baseline["files"]}
    extracted = {row["path"]: row for row in manifest()}
    assert extracted == expected, "Extracted source does not match the exact baseline manifest"
    assert sha(SOURCE / SERVING) == A_HASH
    (SOURCE / HELPER).parent.mkdir(parents=True)
    (SOURCE / HELPER).write_bytes(HELPER_INPUT.read_bytes())
    before = manifest()
    assert len(before) == len(expected) + 1
    environment = dict(os.environ, GOMAXPROCS="2", GOTOOLCHAIN="local",
                       GOTMPDIR=str(NATIVE / "environment-spawn-build-temp"),
                       GOCACHE="/home/nickgregory/.cache/go-build")
    Path(environment["GOTMPDIR"]).mkdir(exist_ok=True)
    receipt = {"source": str(SOURCE), "baseline_digest": baseline["source_digest"],
               "baseline_manifest_sha256": sha(baseline_path), "archive_sha256": sha(archive_path),
               "baseline_files_exactly_verified": len(expected), "helper_source": HELPER,
               "helper_sha256": HELPER_HASH, "patch_sha256": PATCH_HASH, "serving_file": SERVING,
               "A_source_sha256": A_HASH, "B_source_sha256": B_HASH,
               "go": GO, "gomaxprocs": 2, "parallelism": 2, "no_launch_or_helper_execution": True,
               "steps": [], "status": "running"}

    def save():
        (OUTPUT / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")

    def run(name, command, tests=False):
        path = OUTPUT / (name + ".log")
        started = time.monotonic()
        with path.open("w") as stream:
            result = subprocess.run(command, cwd=SOURCE, env=environment,
                                    stdout=stream, stderr=subprocess.STDOUT)
        record = {"name": name, "command": command, "exit": result.returncode,
                  "seconds": round(time.monotonic() - started, 3),
                  "log": str(path), "log_sha256": sha(path)}
        if tests:
            events = []
            for line in path.read_text().splitlines():
                try:
                    events.append(json.loads(line))
                except json.JSONDecodeError:
                    pass
            record["passed_tests"] = sorted({row["Test"] for row in events if row.get("Action") == "pass" and row.get("Test")})
            record["failed_tests"] = sorted({row["Test"] for row in events if row.get("Action") == "fail" and row.get("Test")})
        receipt["steps"].append(record)
        save()
        print(json.dumps({key: value for key, value in record.items() if key not in {"command", "passed_tests", "failed_tests"}}), flush=True)
        assert result.returncode == 0, name + " failed; original attempt retained"
        if tests:
            assert record["passed_tests"], "Empty test selection"

    save()
    try:
        run("A-full-shared-slice", [GO, "test", "-json", "-p", "2", "./v2/internal/bap",
            "-run", "^TestCrotasSharedSliceRetainsEncounterSpawnAcrossRetry$", "-count=1"], tests=True)
        run("apply-reviewed-serving-patch", ["patch", "-p1", "--batch", "--forward", "-i", str(PATCH)])
        assert sha(SOURCE / SERVING) == B_HASH and sha(SOURCE / HELPER) == HELPER_HASH
        altered = manifest()
        changed = [row["path"] for row in altered if row != next(old for old in before if old["path"] == row["path"])]
        assert changed == [SERVING], changed
        source_manifest = OUTPUT / "source-manifest.json"
        source_manifest.write_text(json.dumps(altered, indent=2) + "\n")
        receipt.update(source_manifest=str(source_manifest), source_manifest_sha256=sha(source_manifest),
                       serving_delta_files=changed, additional_nonserving_source_files=[HELPER])
        save()
        run("B-checkpoint-admission", [GO, "test", "-json", "-p", "2", "./v2/internal/bap", "-run",
            "^(TestEarnedDirectorCheckpointControlsInitialAdmission|TestCrotasCheckpointUsesRaidRosterAndFreshAuthority|TestCrotasSoloRecoveryRequiresAdmittedMembership|TestCrotasReconnectAcceptsFreshObservationsWithoutResettingProgress|TestCheckpointWithoutNamedSpawnPreservesDefault)$", "-count=1"], tests=True)
        run("B-unchanged-hall-finale", [GO, "test", "-json", "-p", "2", "./v2/internal/bap",
            "-run", "^TestCrotasSharedSliceRetainsEncounterSpawnAcrossRetry$/(hall|finale)$", "-count=1"], tests=True)
        receipt["intentional_test_limit"] = "Production Council expected hash differs intentionally in B; its assertion was not edited. A passed the full original test; B only ran unchanged hall/finale subcases."
        run("build-server-B", [GO, "build", "-p", "2", "-o", str(BINARY), "./v2/cmd/d1-v2-server"])
        run("build-offline-helper", [GO, "build", "-p", "2", "-o", str(HELPER_BINARY), "./v2/cmd/environment-crota-spawn-fixture"])
        assert manifest() == altered, "Source changed during checks/build"
        receipt.update(status="passed", source_unchanged_during_build=True,
                       binary=str(BINARY), binary_sha256=sha(BINARY), binary_bytes=BINARY.stat().st_size,
                       helper_binary=str(HELPER_BINARY), helper_binary_sha256=sha(HELPER_BINARY),
                       helper_binary_bytes=HELPER_BINARY.stat().st_size)
        save()
        print(json.dumps({key: receipt[key] for key in ["status", "binary", "binary_sha256", "helper_binary_sha256"]}), flush=True)
    except Exception as error:
        receipt.update(status="failed", error=str(error))
        save()
        raise


if __name__ == "__main__":
    main()
