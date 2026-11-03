#!/usr/bin/env python3
"""Validate current Go names on an independent native copy of the pinned source."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import shlex
import subprocess
import tarfile
import time


LOCAL = Path("progress_logs/2026-10-26-visual-semantics")
NATIVE = Path("/tmp/d1-visual-semantics-20261026")
NAS = Path("/mnt/srv/tmp/d1-visual-semantics-20261026")
SOURCE = NATIVE / "spawn-group-naming-check-source"
OUTPUT = NAS / "infrastructure/spawn-group-naming-check-001"
GO = "/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/go"
MANIFEST = NATIVE / "spawn-group-naming-overlay.json"
REMOTE_SCRIPT = NATIVE / "check_spawn_group_rename.py"
PATCH_HASH = "a6d610d3b40e63640eefe544cb1616fc475867ae2f91130de20057d1ca7eedfc"
TESTS = "^(TestCrotasSharedSliceRetainsEncounterSpawnAcrossRetry|TestCheckpointWithoutNamedSpawnPreservesDefault|TestEarnedDirectorCheckpointControlsInitialAdmission|TestCaydeStashRecoveryUsesIndependentEarnedSpawnGroups|TestCaydeStashSpawnOverrideWaitsForActualSpireAdmission|TestTheArchiveVaultCheckpointUsesIndependentResidentSpawn|TestTheArchiveVaultSpawnRequiresCurrentEarnedDefense|TestEyeGateLordCheckpointSpawnUsesCurrentResidentDefault|TestSpeakerCompleteInstalledSource)$"


def sha(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def manifest():
    return [{"path": str(path.relative_to(SOURCE)), "bytes": path.stat().st_size, "sha256": sha(path)}
            for path in sorted(SOURCE.rglob("*")) if path.is_file()]


def prepare(resume=False):
    if resume:
        assert SOURCE.is_dir() and OUTPUT.is_dir() and not any(OUTPUT.iterdir())
        baseline = json.loads((NAS / "infrastructure/baseline-manifest.json").read_text())
        assert {row["path"]: row for row in manifest()} == {row["path"]: row for row in baseline["files"]}
        print(json.dumps({"resumed_unmodified_baseline_files": len(baseline["files"])}), flush=True)
        return
    assert not SOURCE.exists() and not OUTPUT.exists(), "Preserve all prior attempts"
    SOURCE.mkdir(mode=0o700)
    OUTPUT.mkdir(mode=0o700)
    baseline = json.loads((NAS / "infrastructure/baseline-manifest.json").read_text())
    with tarfile.open(NAS / "infrastructure/source-snapshot.tar") as archive:
        assert all(member.isfile() or member.isdir() for member in archive.getmembers())
        archive.extractall(SOURCE, filter="data")
    assert {row["path"]: row for row in manifest()} == {row["path"]: row for row in baseline["files"]}
    print(json.dumps({"baseline_exact_files": len(baseline["files"]), "source": str(SOURCE)}), flush=True)


def check():
    overlay = json.loads(MANIFEST.read_text())
    expected = {row["path"]: row for row in overlay["files"]}
    removed = []
    for path in SOURCE.rglob("*.go"):
        relative = str(path.relative_to(SOURCE))
        if relative not in expected:
            path.unlink()
            removed.append(relative)
    assert not [path for path, row in expected.items() if sha(SOURCE / path) != row["sha256"]]
    for row in overlay["rename_files"]:
        if row["path"].endswith(".go"):
            assert sha(SOURCE / row["path"]) == row["current_after_sha256"]
    receipt = {"status": "running", "source": str(SOURCE), "overlay": overlay,
               "removed_baseline_go_files_absent_from_current_overlay": removed,
               "go": GO, "gomaxprocs": 2, "parallelism": 2,
               "scope": "Exact current Go/go.mod/go.sum overlay on separately extracted pinned c3fa assets. No serving binary or native launch.",
               "steps": []}
    before = manifest()
    full = OUTPUT / "source-manifest.json"
    full.write_text(json.dumps(before, indent=2) + "\n")
    receipt.update(source_manifest=str(full), source_manifest_sha256=sha(full))
    env = dict(os.environ, GOMAXPROCS="2", GOTOOLCHAIN="local",
               GOTMPDIR=str(NATIVE / "spawn-group-naming-check-temp"),
               GOCACHE="/home/nickgregory/.cache/go-build")
    Path(env["GOTMPDIR"]).mkdir(exist_ok=True)

    def save():
        (OUTPUT / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")

    def run(name, args, tests=False):
        log = OUTPUT / (name + ".log")
        start = time.monotonic()
        with log.open("w") as stream:
            result = subprocess.run(args, cwd=SOURCE, env=env, stdout=stream, stderr=subprocess.STDOUT)
        step = {"name": name, "command": args, "exit": result.returncode,
                "seconds": round(time.monotonic() - start, 3), "log": str(log), "log_sha256": sha(log)}
        if tests:
            events = []
            for line in log.read_text().splitlines():
                try:
                    events.append(json.loads(line))
                except json.JSONDecodeError:
                    pass
            step["passed_tests"] = [row["Test"] for row in events if row.get("Action") == "pass" and row.get("Test")]
            step["failed_tests"] = [row["Test"] for row in events if row.get("Action") == "fail" and row.get("Test")]
        receipt["steps"].append(step)
        save()
        print(json.dumps({key: step[key] for key in ("name", "exit", "seconds", "log")}), flush=True)
        assert result.returncode == 0, "Original failed check retained: " + name
        if tests:
            assert step["passed_tests"], "Empty test selection"

    save()
    try:
        run("focused-checkpoint-spawn", [GO, "test", "-json", "-p", "2", "./v2/internal/bap", "-run", TESTS, "-count=1"], tests=True)
        census_files = sorted({row["path"] for row in overlay["rename_files"] if row["path"].endswith(".go")} | {
            "v2/internal/investment/character.go", "v2/internal/bap/inventory_actions.go",
            "v2/internal/bap/announcements.go"})
        paths = OUTPUT / "census-files.json"
        paths.write_text(json.dumps(census_files) + "\n")
        run("current-go-ast", [GO, "run", "-p", "2", "./tools/source-symbol-inventory", "--root", str(SOURCE),
                                "--files", str(paths), "--output-dir", str(OUTPUT / "current-ast")])
        assert before == manifest(), "Source changed during validation"
        receipt.update(status="passed", source_unchanged_during_checks=True)
        save()
    except Exception as error:
        receipt.update(status="failed", error=str(error))
        save()
        raise


def local(resume=False):
    patch = LOCAL / "environment/spawn-group-rename.patch"
    assert sha(patch) == PATCH_HASH
    names = subprocess.check_output(["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard"]).decode().split("\0")
    paths = sorted({path for path in names if path in {"go.mod", "go.sum"} or
                    path.endswith(".go") and path.startswith(("internal/", "v2/", "tools/"))})
    rows = [{"path": path, "bytes": Path(path).stat().st_size, "sha256": sha(Path(path))} for path in paths]
    rename = json.loads((LOCAL / "environment/spawn-group-rename-files.json").read_text())
    overlay = {"files": rows, "rename_files": rename["files"], "rename_patch_sha256": PATCH_HASH,
               "baseline_digest": "c3faedefcc58f0a0f5ae0cef5f372ff08af4d67a7598bc02b76adf0d3bbd1659"}
    for row in rename["files"]:
        assert sha(Path(row["path"])) == row["current_after_sha256"]
    ssh = ["ssh", "-o", "BatchMode=yes", "epyc2"]
    subprocess.run(["scp", "-q", str(Path(__file__)), "epyc2:" + str(REMOTE_SCRIPT)], check=True)
    subprocess.run(ssh + [shlex.join(["python3", str(REMOTE_SCRIPT), "--resume-prepare" if resume else "--prepare"])], check=True)
    subprocess.run(ssh + [shlex.join(["python3", "-c", "import sys;open('" + str(MANIFEST) + "','wb').write(sys.stdin.buffer.read())"])],
                   input=json.dumps(overlay).encode(), check=True)
    process = subprocess.Popen(ssh + ["tar", "-xf", "-", "-C", str(SOURCE)], stdin=subprocess.PIPE)
    with tarfile.open(fileobj=process.stdin, mode="w|") as archive:
        for path in paths:
            archive.add(path, arcname=path, recursive=False)
    process.stdin.close()
    assert process.wait() == 0
    assert all(sha(Path(row["path"])) == row["sha256"] for row in rows), "Local source changed while streaming"
    subprocess.run(ssh + [shlex.join(["python3", str(REMOTE_SCRIPT), "--check"])], check=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--prepare", action="store_true")
    parser.add_argument("--check", action="store_true")
    parser.add_argument("--resume-prepare", action="store_true")
    parser.add_argument("--resume", action="store_true")
    args = parser.parse_args()
    prepare(args.resume_prepare) if args.prepare or args.resume_prepare else check() if args.check else local(args.resume)
