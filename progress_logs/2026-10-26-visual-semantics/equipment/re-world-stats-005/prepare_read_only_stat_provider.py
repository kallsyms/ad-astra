#!/usr/bin/env python3
"""Prepare or restore the approved unchanged owned-weapon provider source canary.

This helper never starts a process. Every check must pass before activation;
the separate verify operation is required before dependent Docker/game starts.
"""

import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess

from prepare_native_channel_trial_002 import BASELINE, ROOT, sha, stopped, table_hashes


CASE = ROOT / "evidence/cases/eq-world-stat-provider-source-002"
NATIVE = "/run/evidence/cases/eq-world-stat-provider-source-002"
SOURCE = ROOT / "evidence/server/variant2-run002-final-closed-20261027/server.sqlite"
SOURCE_SHA = "bb93b3d62e277b987bdd565d5c9cd06e447ece7d7ba4ffe578ca3379e927be39"
SERVER_SHA = "dcf251a1c3f6d25590f24f067c2ebceafafebe9df61ae89effa3145f9393489f"
TALENT_SHA = "18cc4d834a3a9abb2cd243d848f7db76108c7a00dd31684d4325b837f5b4f17b"
CHANGED = ("client/rpcs3/config.yml", "start-server.sh", "start-game.sh")


def schema_rows(connection):
    return connection.execute(
        "SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name,tbl_name"
    ).fetchall()


def require_held_item(connection):
    row = connection.execute(
        "SELECT i.owner_account_id,i.character_id,i.raw_bap_kind,i.bucket,i.container,"
        "i.power_level,i.stack_count,t.state_json FROM items i "
        "JOIN item_talent_state t ON t.item_id=i.id WHERE i.runtime_key_hex=?",
        ("60000019d4484597",),
    ).fetchone()
    if row is None or row[:7] != ("local-account", "titan-light8", 36375, "primary", "equipped", 2, 1):
        raise RuntimeError("exact unchanged owned Marshal tuple is unavailable")
    if hashlib.sha256(row[7].encode()).hexdigest() != TALENT_SHA:
        raise RuntimeError("complete unchanged Marshal talent state differs")
    character = connection.execute(
        "SELECT runtime_key_hex,level,light,power FROM characters WHERE id=?",
        ("titan-light8",),
    ).fetchone()
    if character != ("200000000ef35ec8", 20, 1, 1):
        raise RuntimeError("exact prepared Titan identity/level/Light tuple differs")


def copy_new(source, target):
    target.parent.mkdir(parents=True, exist_ok=True)
    with target.open("xb") as stream:
        stream.write(source.read_bytes())
    shutil.copystat(source, target)


def atomic_install(source, target):
    temporary = target.with_name(target.name + ".stat-provider-source-002.tmp")
    with temporary.open("xb") as stream:
        stream.write(source.read_bytes())
    shutil.copystat(source, temporary)
    temporary.replace(target)


def prepare():
    states = stopped()
    if CASE.exists():
        raise RuntimeError("unique canary output already exists; do not restart or overwrite")
    for relative, expected in BASELINE.items():
        if sha(ROOT / relative) != expected:
            raise RuntimeError("original baseline differs: " + relative)
    if sha(SOURCE) != SOURCE_SHA or sha(ROOT / "bin/d1-v2-server") != SERVER_SHA:
        raise RuntimeError("immutable source DB or ordinary baseline binary differs")
    for path in (SOURCE, ROOT / "server/server.sqlite"):
        if any(Path(str(path) + suffix).exists() for suffix in ("-wal", "-shm")):
            raise RuntimeError("closed source/original has SQLite sidecars")
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    require_held_item(source)
    source_tables = table_hashes(source)
    source_schema = schema_rows(source)
    config = (ROOT / "client/rpcs3/config.yml").read_bytes()
    if config.count(b"  Renderer: Cubeb\n") != 1:
        raise RuntimeError("one-line disclosed quoted Null prerequisite unavailable")
    CASE.mkdir()
    for relative in BASELINE:
        copy_new(ROOT / relative, CASE / "original-inputs" / relative)
    database_path = CASE / "server.sqlite"
    destination = sqlite3.connect(database_path)
    source.backup(destination)
    require_held_item(destination)
    if table_hashes(destination) != source_tables or schema_rows(destination) != source_schema:
        raise RuntimeError("SQLite backup changed source rows or schema")
    if destination.execute("PRAGMA integrity_check").fetchone() != ("ok",):
        raise RuntimeError("backup integrity check failed")
    if destination.execute("PRAGMA foreign_key_check").fetchall():
        raise RuntimeError("backup foreign-key check failed")
    destination.close()
    source.close()
    if sha(SOURCE) != SOURCE_SHA:
        raise RuntimeError("immutable source changed during backup")
    trial_config = config.replace(b"  Renderer: Cubeb\n", b'  Renderer: "Null"\n')
    (CASE / "config.yml").write_bytes(trial_config)
    launcher = f'''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp
export SQLITE_TMPDIR=/tmp
python3 - <<'CHECK'
import hashlib
from pathlib import Path
for name,wanted in {{'{NATIVE}/server.sqlite':'{sha(database_path)}','/run/bin/d1-v2-server':'{SERVER_SHA}'}}.items():
    if hashlib.sha256(Path(name).read_bytes()).hexdigest()!=wanted:
        raise SystemExit('exact unchanged canary input differs: '+name)
CHECK
TRACE_DIR={NATIVE}/traces
mkdir -- "$TRACE_DIR"
python3 /run/configure_addresses.py 172.30.233.11 172.30.233.12
cd /run/server
exec /run/bin/d1-v2-server serve -insecure-local-auth -db {NATIVE}/server.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.30.233.10:10000 -bap-activity 172.30.233.10:30001 -stun 172.30.233.11:3478,172.30.233.11:3074 -stun-alternate-ip 172.30.233.12 -world-udp 172.30.233.10:3074 -content-base-url http://172.30.233.10:8080/retail/v1 -trace-dir "$TRACE_DIR" -seed tower-solo-gold -metrics "" -changelog-git-dir ""
'''
    game = f'''#!/bin/bash
set -euo pipefail
export XDG_CONFIG_HOME=/run/client
export DISPLAY=:99
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
cd /run
test ! -e {NATIVE}/client-stdout.log
python3 tools/rpcs3ctl.py status
python3 tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf --wait-pine 30 --log {NATIVE}/client-stdout.log
'''
    for name, text in (("start-server.sh", launcher), ("start-game.sh", game)):
        path = CASE / name
        path.write_text(text)
        path.chmod(0o755)
        subprocess.run(["bash", "-n", str(path)], check=True)
    activated = {"client/rpcs3/config.yml": sha(CASE / "config.yml"),
                 "start-server.sh": sha(CASE / "start-server.sh"),
                 "start-game.sh": sha(CASE / "start-game.sh")}
    record = {"status": "All stopped preflight and backup checks passed; no native input or field mutation.",
              "containers": states, "original_hashes": BASELINE, "activated_hashes": activated,
              "source_db_sha256": SOURCE_SHA, "prepared_db_sha256": sha(database_path),
              "backup_row_hashes": source_tables, "backup_schema_equal": True,
              "backup_all_rows_equal": True, "backup_byte_equality_assumed": False,
              "server_sha256": SERVER_SHA, "talent_state_sha256": TALENT_SHA,
              "no_private_hook_or_request": True, "stat_field_changed": False}
    (CASE / "setup-receipt.json").write_text(json.dumps(record, indent=2) + "\n")
    atomic_install(CASE / "config.yml", ROOT / "client/rpcs3/config.yml")
    for name in ("start-server.sh", "start-game.sh"):
        atomic_install(CASE / name, ROOT / name)
    for path in [CASE, *CASE.rglob("*")]:
        os.chown(path, 1000, 1000)
    verify()


def verify():
    stopped()
    setup = json.loads((CASE / "setup-receipt.json").read_text())
    for relative, expected in setup["activated_hashes"].items():
        if sha(ROOT / relative) != expected:
            raise RuntimeError("dependent start refused: activated input differs " + relative)
    if sha(CASE / "server.sqlite") != setup["prepared_db_sha256"] or (CASE / "traces").exists():
        raise RuntimeError("dependent start refused: pristine clone/unique trace gate failed")
    if sha(SOURCE) != SOURCE_SHA:
        raise RuntimeError("dependent start refused: immutable original source differs")
    print(json.dumps({"ready_for_single_owned_start": True, "case": str(CASE),
                      "row_and_schema_equal": True, "no_stat_mutation": True}, indent=2))


def restore():
    states = stopped()
    setup = json.loads((CASE / "setup-receipt.json").read_text())
    for relative, expected in setup["activated_hashes"].items():
        if sha(ROOT / relative) != expected:
            raise RuntimeError("restore refuses an unexpected external edit: " + relative)
    for relative in CHANGED:
        atomic_install(CASE / "original-inputs" / relative, ROOT / relative)
    for relative, expected in BASELINE.items():
        if sha(ROOT / relative) != expected:
            raise RuntimeError("exact original restoration failed: " + relative)
    if sha(SOURCE) != SOURCE_SHA:
        raise RuntimeError("immutable source hash changed")
    record = {"containers": states, "original_hashes": BASELINE,
              "source_db_sha256": SOURCE_SHA, "status": "Stopped and exactly restored."}
    with (CASE / "restoration-receipt.json").open("x") as stream:
        stream.write(json.dumps(record, indent=2) + "\n")
    print(json.dumps(record, indent=2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("action", choices=("prepare", "verify", "restore"))
    arguments = parser.parse_args()
    {"prepare": prepare, "verify": verify, "restore": restore}[arguments.action]()
