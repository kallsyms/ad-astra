#!/usr/bin/env python3
"""Seal the stopped owned material trial and restore its exact original setup."""

import hashlib
import json
import os
import shutil
import sqlite3
import subprocess
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-material-input-recovery-002"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def copy_new(source, target):
    with target.open("xb") as stream:
        stream.write(source.read_bytes())
    shutil.copystat(source, target)


def main():
    setup = json.loads((CASE / "setup-receipt.json").read_text())
    states = {}
    for suffix in ("server", "client"):
        name = "d1-visual-semantics-equipment-20261026-" + suffix
        state = json.loads(subprocess.check_output(["docker", "inspect", name]))[0]["State"]
        if state["Running"] or state["Pid"]:
            raise RuntimeError("owned containers must both be stopped")
        states[name] = state
    config = ROOT / "client/rpcs3/config.yml"
    launcher = ROOT / "start-server.sh"
    original_db = ROOT / "server/server.sqlite"
    request = Path(setup["original_request_path"])
    disabled = Path(setup["disabled_request_path"])
    checks = {
        config: setup["trial_config_sha256"],
        launcher: setup["server_launcher_sha256"],
        CASE / "original-config.yml": setup["original_config_sha256"],
        CASE / "original-start-server.sh": setup["exact_input_hashes"][str(launcher)],
        original_db: setup["exact_input_hashes"][str(original_db)],
        ROOT / "start-game.sh": setup["exact_input_hashes"][str(ROOT / "start-game.sh")],
        disabled: setup["original_request_sha256"],
    }
    for path, expected in checks.items():
        if digest(path) != expected:
            raise RuntimeError("stopped restoration binding changed: " + str(path))
    if json.loads(request.read_text())["case_id"] != "eq-mat-A2-002":
        raise RuntimeError("unexpected last private request")
    for suffix in ("-wal", "-shm"):
        if Path(str(original_db) + suffix).exists():
            raise RuntimeError("original database has an unexpected sidecar")
    destinations = [CASE / name for name in (
        "server.closed.sqlite", "decrypted_bap.frozen.jsonl", "RPCS3.closed.log",
        "trial-config.closed.yml", "server.closed.log", "final-private-request.json",
        "restoration-receipt.json")]
    if any(path.exists() for path in destinations):
        raise RuntimeError("seal destination exists; inspect before any retry")
    for target in (config, launcher):
        if target.with_name(target.name + ".restore-material-002.tmp").exists():
            raise RuntimeError("restoration temporary path exists")

    source = sqlite3.connect("file:" + str(CASE / "server.sqlite") + "?mode=ro", uri=True)
    closed = sqlite3.connect(CASE / "server.closed.sqlite")
    source.backup(closed)
    if closed.execute("PRAGMA integrity_check").fetchone()[0] != "ok":
        raise RuntimeError("closed backup failed integrity check")
    closed.close()
    source.close()
    os.chmod(CASE / "server.closed.sqlite", 0o600)
    copy_new(CASE / "traces/decrypted_bap.jsonl", CASE / "decrypted_bap.frozen.jsonl")
    os.chmod(CASE / "decrypted_bap.frozen.jsonl", 0o444)
    copy_new(ROOT / "client/rpcs3/RPCS3.log", CASE / "RPCS3.closed.log")
    copy_new(config, CASE / "trial-config.closed.yml")
    server_state = states["d1-visual-semantics-equipment-20261026-server"]
    with (CASE / "server.closed.log").open("xb") as stream:
        subprocess.run(["docker", "logs", "--since", server_state["StartedAt"],
                        "d1-visual-semantics-equipment-20261026-server"],
                       stdout=stream, stderr=subprocess.STDOUT, check=True)
    copy_new(request, CASE / "final-private-request.json")
    request.unlink()
    disabled.rename(request)
    for source_name, target, mode in (
        ("original-config.yml", config, 0o644),
        ("original-start-server.sh", launcher, 0o755),
    ):
        temporary = target.with_name(target.name + ".restore-material-002.tmp")
        copy_new(CASE / source_name, temporary)
        os.chmod(temporary, mode)
        os.replace(temporary, target)
    restored = {str(path): digest(path) for path in (config, launcher, original_db, request,
                                                     ROOT / "start-game.sh")}
    for path, expected in checks.items():
        if path in (config, launcher):
            expected = digest(CASE / ("original-config.yml" if path == config else "original-start-server.sh"))
        elif path == disabled:
            path = request
        if digest(path) != expected:
            raise RuntimeError("restored exact hash mismatch: " + str(path))
    record = {
        "status": "Both owned containers stopped; original global DB/config/launcher/expired request restored.",
        "containers": states,
        "restored_hashes": restored,
        "closed_case_db_sha256": digest(CASE / "server.closed.sqlite"),
        "closed_trace_sha256": digest(CASE / "decrypted_bap.frozen.jsonl"),
        "closed_trace_bytes": (CASE / "decrypted_bap.frozen.jsonl").stat().st_size,
        "runtime_native_pid_stopped": 52,
        "material_publications": 3,
        "prepared_clone_retained": "The stopped case clone retains the disclosed pre-baseline XP[0] 12138 fixture; no item database mutation was made during A/B/A2.",
        "next_runtime": "No new launch. Root independently reviews the sealed 0/1/0 evidence first.",
    }
    with (CASE / "restoration-receipt.json").open("x") as stream:
        stream.write(json.dumps(record, indent=2) + "\n")
    print(json.dumps(record, indent=2))


if __name__ == "__main__":
    main()
