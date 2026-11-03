#!/usr/bin/env python3
"""Seal the unqualified A gate and restore only this stopped owned trial."""

import hashlib
import json
import os
import shutil
import sqlite3
import subprocess
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-native-dye-channel-roster-001"
PHASE = CASE / "phase-A"


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def copy_new(source, target):
    with target.open("xb") as out:
        out.write(source.read_bytes())
    shutil.copystat(source, target)


def table_hashes(connection):
    result = {}
    names = [row[0] for row in connection.execute(
        "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")]
    for name in names:
        quoted = '"' + name.replace('"', '""') + '"'
        rows = [json.dumps(list(row), sort_keys=True, default=lambda value: {"hex": value.hex()})
                for row in connection.execute("SELECT * FROM " + quoted)]
        result[name] = hashlib.sha256(json.dumps(sorted(rows)).encode()).hexdigest()
    return result


def main():
    setup = json.loads((CASE / "setup-receipt.json").read_text())
    states = {}
    for suffix in ("server", "client"):
        name = "d1-visual-semantics-equipment-20261026-" + suffix
        state = json.loads(subprocess.check_output(["docker", "inspect", name]))[0]["State"]
        if state["Running"] or state["Pid"]:
            raise RuntimeError("both owned containers must be stopped")
        states[name] = state
    if (CASE / "restoration-receipt.json").exists():
        raise RuntimeError("restoration receipt exists; inspect before retry")
    config = ROOT / "client/rpcs3/config.yml"
    launcher = ROOT / "start-server.sh"
    old_request = ROOT / "server/visual-probe/equipment-lock-request.json"
    disabled = Path(setup["original_private_request_disabled_as"])
    request = ROOT / "server/visual-probe/equipment-roster-channel-request.json"
    journal = ROOT / "server/visual-probe/equipment-roster-channel-journal.jsonl"
    checks = {
        config: setup["trial_config_sha256"],
        launcher: setup["phases"]["A"]["launcher_sha256"],
        CASE / "original-config.yml": setup["original_hashes"]["client/rpcs3/config.yml"],
        CASE / "original-start-server.sh": setup["original_hashes"]["start-server.sh"],
        ROOT / "start-game.sh": setup["original_hashes"]["start-game.sh"],
        ROOT / "server/server.sqlite": setup["original_hashes"]["server/server.sqlite"],
        disabled: setup["original_hashes"]["server/visual-probe/equipment-lock-request.json"],
    }
    for path, expected in checks.items():
        if sha(path) != expected:
            raise RuntimeError("exact stopped restoration binding changed: " + str(path))
    if old_request.exists() or json.loads(request.read_text())["case_id"] != "eq-native-dye-channel-001-a":
        raise RuntimeError("unexpected private request state")
    records = [json.loads(line) for line in journal.read_text().splitlines()]
    if len(records) != 2 or [row["status"] for row in records] != ["planned", "written"]:
        raise RuntimeError("expected exactly one completed A roster response")
    if records[-1]["returned_card_sha256"] != "a1e51f938a2a2e8f6519ceb497eb2cca62917ac435cec6f8d4c60566b439c5c1":
        raise RuntimeError("actual A body differs")
    for name in ("server.closed.sqlite", "decrypted_bap.frozen.jsonl", "RPCS3.closed.log", "trial-config.closed.yml", "server.closed.log"):
        if (PHASE / name).exists():
            raise RuntimeError("phase seal destination exists: " + name)
    for name in ("private-request.closed.json", "private-journal.closed.jsonl"):
        if (CASE / name).exists():
            raise RuntimeError("request seal destination exists")
    for target in (config, launcher):
        if target.with_name(target.name + ".restore-channel-001.tmp").exists():
            raise RuntimeError("restoration temporary path exists")
    source = sqlite3.connect("file:" + str(PHASE / "server.sqlite") + "?mode=ro", uri=True)
    closed = sqlite3.connect(PHASE / "server.closed.sqlite")
    source.backup(closed)
    if closed.execute("PRAGMA integrity_check").fetchone()[0] != "ok":
        raise RuntimeError("closed database failed integrity check")
    actual_tables = table_hashes(closed)
    closed.close()
    source.close()
    os.chmod(PHASE / "server.closed.sqlite", 0o600)
    changed = [name for name, value in actual_tables.items() if setup["source_table_hashes"][name] != value]
    (PHASE / "closed-table-hashes.json").write_text(json.dumps({
        "source_table_hashes": setup["source_table_hashes"], "closed_table_hashes": actual_tables,
        "changed_tables_from_source": changed}, indent=2)+"\n")
    copy_new(PHASE / "traces/decrypted_bap.jsonl", PHASE / "decrypted_bap.frozen.jsonl")
    os.chmod(PHASE / "decrypted_bap.frozen.jsonl", 0o444)
    copy_new(ROOT / "client/rpcs3/RPCS3.log", PHASE / "RPCS3.closed.log")
    copy_new(config, PHASE / "trial-config.closed.yml")
    with (PHASE / "server.closed.log").open("xb") as stream:
        subprocess.run(["docker", "logs", "--since", states["d1-visual-semantics-equipment-20261026-server"]["StartedAt"],
                        "d1-visual-semantics-equipment-20261026-server"],
                       stdout=stream, stderr=subprocess.STDOUT, check=True)
    copy_new(request, CASE / "private-request.closed.json")
    copy_new(journal, CASE / "private-journal.closed.jsonl")
    request.unlink()
    journal.unlink()
    disabled.rename(old_request)
    for source_name, target, mode in (
        ("original-config.yml", config, 0o644),
        ("original-start-server.sh", launcher, 0o755),
    ):
        temporary = target.with_name(target.name + ".restore-channel-001.tmp")
        copy_new(CASE / source_name, temporary)
        os.chmod(temporary, mode)
        temporary.replace(target)
    restored = {}
    for relative, expected in setup["original_hashes"].items():
        path = ROOT / relative
        restored[relative] = sha(path)
        if restored[relative] != expected:
            raise RuntimeError("restored original hash differs: " + relative)
    unused = {}
    for phase in ("B", "A2"):
        out = CASE / ("phase-" + phase)
        unused[phase] = {"never_activated": not (out / "activation-receipt.json").exists(),
                         "no_native_trace": not (out / "traces").exists(),
                         "prepared_db_exactly_held": sha(out / "server.sqlite") == setup["phases"][phase]["database_sha256"]}
        if not all(unused[phase].values()):
            raise RuntimeError("unexpected unused-phase activity")
    record = {
        "status": "Both owned containers stopped; A white sensitivity gate absent. B/A2 never activated. Original setup restored exactly.",
        "containers": states, "native_pid_stopped": 104, "restored_hashes": restored,
        "A_trace_sha256": sha(PHASE / "decrypted_bap.frozen.jsonl"),
        "A_trace_bytes": (PHASE / "decrypted_bap.frozen.jsonl").stat().st_size,
        "A_closed_db_sha256": sha(PHASE / "server.closed.sqlite"),
        "A_changed_tables_from_source": changed, "unused_phases": unused,
        "candidate_request_and_journal_removed_after_sealing": not request.exists() and not journal.exists(),
        "source_scope": "No Channel permutation was sent. The diagnostic native-only prepared A was the sole response; no item/visual/talent DB preparation occurred.",
    }
    (CASE / "restoration-receipt.json").write_text(json.dumps(record, indent=2)+"\n")
    print(json.dumps(record, indent=2))


if __name__ == "__main__":
    main()
