#!/usr/bin/env python3
"""Prepare the approved two-cell ItemOrder control while owned runtime is stopped."""

import argparse
import hashlib
import json
import os
import shutil
import sqlite3
import subprocess
from pathlib import Path

from prepare_native_channel_trial_002 import BASELINE, ROOT, sha, stopped, table_hashes


CASE = ROOT / "evidence/cases/eq-reference-item-order-001"
NATIVE = "/run/evidence/cases/eq-reference-item-order-001"
SOURCE = ROOT / "evidence/server/variant2-run002-final-closed-20261027/server.sqlite"
SOURCE_SHA = "bb93b3d62e277b987bdd565d5c9cd06e447ece7d7ba4ffe578ca3379e927be39"
SERVER_SHA = "dcf251a1c3f6d25590f24f067c2ebceafafebe9df61ae89effa3145f9393489f"
PAIR = {
    "60000019d457b335": (95, 36372, 40, 57),
    "60000019d4579372": (93, 36366, 57, 40),
}


def verify_pair(connection, phase):
    if connection.execute("SELECT next_item_order FROM character_inventory_state WHERE character_id=?", ("titan-light8",)).fetchone() != (59,):
        raise RuntimeError("independent header must remain 59")
    for key, (slot, kind, original, changed) in PAIR.items():
        expected_order = changed if phase == "B" else original
        row = connection.execute(
            "SELECT r.slot,r.raw_bap_kind,r.meta0,r.meta1,r.meta2,i.bucket,i.container,i.stack_count,i.locked "
            "FROM selected_item_references r JOIN items i ON i.runtime_key_hex=r.runtime_key_hex "
            "WHERE r.character_id=? AND r.runtime_key_hex=? AND i.owner_account_id=?",
            ("titan-light8", key, "local-account")).fetchone()
        if row != (slot, kind, 1, expected_order, 0, "primary", "backpack", 1, 0):
            raise RuntimeError("exact owned pair differs: " + key)


def reference_rows(connection):
    columns = [row[1] for row in connection.execute("PRAGMA table_info(selected_item_references)")]
    rows = {row[columns.index("runtime_key_hex")]: dict(zip(columns, row))
            for row in connection.execute("SELECT * FROM selected_item_references")}
    return rows


def prepare():
    states = stopped()
    if CASE.exists():
        raise RuntimeError("case destination exists; inspect before retry")
    for relative, expected in BASELINE.items():
        if sha(ROOT / relative) != expected:
            raise RuntimeError("restored original differs: " + relative)
    if sha(SOURCE) != SOURCE_SHA or sha(ROOT / "bin/d1-v2-server") != SERVER_SHA:
        raise RuntimeError("source DB or unmodified baseline server differs")
    if sha(ROOT / "bin/rpcn34/rpcs3") != "fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a":
        raise RuntimeError("custom RPCS3 differs")
    elf = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
    if sha(elf) != "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c":
        raise RuntimeError("game ELF differs")
    for suffix in ("-wal", "-shm"):
        if Path(str(ROOT / "server/server.sqlite") + suffix).exists() or Path(str(SOURCE) + suffix).exists():
            raise RuntimeError("closed source/original has a DB sidecar")
    original_config = (ROOT / "client/rpcs3/config.yml").read_bytes()
    if original_config.count(b"  Renderer: Cubeb\n") != 1:
        raise RuntimeError("one-line quoted Null prerequisite unavailable")
    trial_config = original_config.replace(b"  Renderer: Cubeb\n", b'  Renderer: "Null"\n')
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    verify_pair(source, "A")
    if source.execute("PRAGMA integrity_check").fetchone() != ("ok",) or source.execute("PRAGMA foreign_key_check").fetchall():
        raise RuntimeError("closed source integrity or foreign keys fail")
    source_hashes = table_hashes(source)
    original_rows = reference_rows(source)
    CASE.mkdir()
    for relative in ("start-server.sh", "start-game.sh", "client/rpcs3/config.yml"):
        shutil.copy2(ROOT / relative, CASE / ("original-" + Path(relative).name))
    phases = {}
    for phase in ("A", "B", "A2"):
        out = CASE / ("phase-" + phase)
        out.mkdir()
        db_path = out / "server.sqlite"
        db_path.touch(mode=0o600)
        connection = sqlite3.connect(db_path)
        source.backup(connection)
        if table_hashes(connection) != source_hashes:
            raise RuntimeError("clone differs before preparation")
        if phase == "B":
            connection.execute("BEGIN IMMEDIATE")
            verify_pair(connection, "A")
            for key, (slot, kind, original, changed) in PAIR.items():
                cursor = connection.execute(
                    "UPDATE selected_item_references SET meta1=? WHERE character_id=? AND runtime_key_hex=? "
                    "AND slot=? AND raw_bap_kind=? AND meta0=1 AND meta1=? AND meta2=0",
                    (changed, "titan-light8", key, slot, kind, original))
                if cursor.rowcount != 1:
                    raise RuntimeError("two-cell compare-and-set failed")
            verify_pair(connection, "B")
            connection.commit()
        verify_pair(connection, phase)
        rows = reference_rows(connection)
        changes = [{"key": key, "column": column, "before": old[column], "after": rows[key][column]}
                   for key, old in original_rows.items() for column in old if old[column] != rows[key][column]]
        expected_changes = [{"key": key, "column": "meta1", "before": original, "after": changed}
                            for key, (_, _, original, changed) in PAIR.items()] if phase == "B" else []
        if sorted(changes, key=lambda row: row["key"]) != sorted(expected_changes, key=lambda row: row["key"]) or set(rows) != set(original_rows):
            raise RuntimeError("unexpected prepared reference state")
        prepared_hashes = table_hashes(connection)
        changed_tables = [name for name in prepared_hashes if prepared_hashes[name] != source_hashes[name]]
        if changed_tables != (["selected_item_references"] if phase == "B" else []):
            raise RuntimeError("unexpected prepared table changes")
        if connection.execute("PRAGMA integrity_check").fetchone() != ("ok",) or connection.execute("PRAGMA foreign_key_check").fetchall():
            raise RuntimeError("prepared DB integrity or foreign keys fail")
        connection.close()
        native = NATIVE + "/phase-" + phase
        launcher = f'''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp
export SQLITE_TMPDIR=/tmp
python3 - <<'CHECK'
import hashlib
from pathlib import Path
for name,wanted in {{'{native}/server.sqlite':'{sha(db_path)}','/run/bin/d1-v2-server':'{SERVER_SHA}'}}.items():
    if hashlib.sha256(Path(name).read_bytes()).hexdigest()!=wanted:
        raise SystemExit('exact order trial input differs: '+name)
CHECK
TRACE_DIR={native}/traces
mkdir -- "$TRACE_DIR"
python3 /run/configure_addresses.py 172.30.233.11 172.30.233.12
cd /run/server
exec /run/bin/d1-v2-server serve -insecure-local-auth -db {native}/server.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.30.233.10:10000 -bap-activity 172.30.233.10:30001 -stun 172.30.233.11:3478,172.30.233.11:3074 -stun-alternate-ip 172.30.233.12 -world-udp 172.30.233.10:3074 -content-base-url http://172.30.233.10:8080/retail/v1 -trace-dir "$TRACE_DIR" -seed tower-solo-gold -metrics "" -changelog-git-dir ""
'''
        game = f'''#!/bin/bash
set -euo pipefail
export XDG_CONFIG_HOME=/run/client
export DISPLAY=:99
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
cd /run
test ! -e {native}/client-stdout.log
python3 tools/rpcs3ctl.py status
python3 tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf --wait-pine 30 --log {native}/client-stdout.log
'''
        (out / "start-server.sh").write_text(launcher)
        (out / "start-game.sh").write_text(game)
        for name in ("start-server.sh", "start-game.sh"):
            subprocess.run(["bash", "-n", str(out / name)], check=True)
        phases[phase] = {"database_sha256": sha(db_path), "table_hashes": prepared_hashes,
                         "prepared_cell_changes": changes, "launcher_sha256": sha(out / "start-server.sh"),
                         "game_launcher_sha256": sha(out / "start-game.sh")}
    source.close()
    if phases["A"]["database_sha256"] != phases["A2"]["database_sha256"] or sha(SOURCE) != SOURCE_SHA:
        raise RuntimeError("A/A2 clone bytes or immutable source changed")
    record = {"status": "Three stopped clones prepared; only B has the exact two ItemOrder cells changed.",
              "containers": states, "original_hashes": BASELINE, "source_db_sha256": SOURCE_SHA,
              "source_table_hashes": source_hashes, "phases": phases, "server_sha256": SERVER_SHA,
              "trial_config_sha256": hashlib.sha256(trial_config).hexdigest(),
              "no_private_server_hook_or_request": True, "native_input_sent": False}
    (CASE / "setup-receipt.json").write_text(json.dumps(record, indent=2) + "\n")
    (ROOT / "client/rpcs3/config.yml").write_bytes(trial_config)
    for path in [CASE, *CASE.rglob("*")]:
        os.chown(path, 1000, 1000)
    print(json.dumps({"status": record["status"], "phases": {key: {k: v[k] for k in ("database_sha256", "prepared_cell_changes")} for key, v in phases.items()}}, indent=2))


def activate(phase):
    stopped()
    setup = json.loads((CASE / "setup-receipt.json").read_text())
    out = CASE / ("phase-" + phase)
    if (out / "activation-receipt.json").exists() or (out / "traces").exists():
        raise RuntimeError("phase already activated; no blind restart")
    if phase != "A":
        prior = "A" if phase == "B" else "B"
        closure = json.loads((CASE / ("phase-" + prior) / "closure.json").read_text())
        if not closure["native_reference_qualified"] or not closure["qualified_pair_readable"]:
            raise RuntimeError("prior actual native/readable pair gate is unqualified")
    if sha(out / "server.sqlite") != setup["phases"][phase]["database_sha256"]:
        raise RuntimeError("prepared phase DB changed")
    if sha(ROOT / "client/rpcs3/config.yml") != setup["trial_config_sha256"]:
        raise RuntimeError("held trial config differs")
    temporary = ROOT / ("start-server.order001-" + phase + ".tmp")
    with temporary.open("xb") as stream:
        stream.write((out / "start-server.sh").read_bytes())
    temporary.chmod(0o755)
    temporary.replace(ROOT / "start-server.sh")
    record = {"phase": phase, "launcher_sha256": sha(ROOT / "start-server.sh"), "native_input_sent": False}
    (out / "activation-receipt.json").write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps(record))


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("action", choices=("prepare", "activate"))
    parser.add_argument("--phase", choices=("A", "B", "A2"))
    args = parser.parse_args()
    if args.action == "prepare":
        prepare()
    elif args.phase:
        activate(args.phase)
    else:
        parser.error("activate requires --phase")
