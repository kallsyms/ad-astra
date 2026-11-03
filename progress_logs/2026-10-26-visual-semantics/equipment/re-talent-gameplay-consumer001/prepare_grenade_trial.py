"""Prepare/restore the owned grenade trial without starting either process."""

import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess
import sys

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path.insert(0, str(ROOT))
from prepare_native_channel_trial_002 import BASELINE, stopped, table_hashes

CASE = ROOT / "evidence/cases/eq-selected-grenade-001/trial-001"
NATIVE = "/run/evidence/cases/eq-selected-grenade-001/trial-001"
REQUEST = CASE.parent / "request.json"
STAGING = ROOT / "evidence/grenade-probe-staging-001"
ORIGINAL = ROOT / "evidence/server/variant2-run002-final-closed-20261027/server.sqlite"
ORIGINAL_SHA = "bb93b3d62e277b987bdd565d5c9cd06e447ece7d7ba4ffe578ca3379e927be39"
SOURCE = ROOT / "evidence/attack-lair-baseline-002/server.sqlite"
SOURCE_SHA = "a1d4f6f8c46a679a55ced1456831ebcfd252e8885290f94a1316102263f6efcf"
BINARY = ROOT / "bin/d1-v2-server-grenade-probe"
BINARY_SHA = "c6c432a1351fe1f4cc74086e5907d4482a640594d208cc20310fede12180d173"
CHANGED = ("start-server.sh", "start-game.sh", "client/rpcs3/config.yml")


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def write_new(path, data):
    with path.open("xb") as file:
        file.write(data)


def install(source, target):
    owner = target.stat()
    temporary = target.with_name(target.name + ".grenade-trial.tmp")
    write_new(temporary, source.read_bytes())
    shutil.copystat(source, temporary)
    os.chown(temporary, owner.st_uid, owner.st_gid)
    temporary.replace(target)


def originals():
    stopped()
    for relative, expected in BASELINE.items():
        if sha(ROOT / relative) != expected:
            raise RuntimeError("restored original differs: " + relative)
    for path, expected in ((ORIGINAL, ORIGINAL_SHA), (SOURCE, SOURCE_SHA), (BINARY, BINARY_SHA)):
        if sha(path) != expected:
            raise RuntimeError("immutable source or approved binary differs: " + str(path))
    for path in (ORIGINAL, SOURCE):
        sidecars = [Path(str(path) + suffix) for suffix in ("-wal", "-shm")]
        if not any(file.exists() for file in sidecars):
            continue
        # Preserve the retained baseline's already closed, empty WAL and SHM.
        # Immutable reads are allowed only for this exact file/sidecar tuple;
        # no checkpoint, deletion or nonempty WAL is accepted.
        if path != SOURCE or not all(file.exists() for file in sidecars) or \
                sidecars[0].stat().st_size != 0 or sidecars[1].stat().st_size != 32768 or \
                sha(sidecars[1]) != "fd4c9fda9cd3f9ae7c962b0ddf37232294d55580e1aa165aa06129b8549389eb":
            raise RuntimeError("closed source has unqualified SQLite sidecars")
        opened = subprocess.run(["lsof", str(path), *(str(file) for file in sidecars)],
                                capture_output=True, text=True)
        if opened.returncode != 1 or opened.stdout:
            raise RuntimeError("retained immutable source has a live or unqualified opener")


def schema(connection):
    return connection.execute("SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name,tbl_name").fetchall()


def expected_talents():
    nodes = [0] * 36
    for node in (0, 9, 12, 15, 24):
        nodes[node] = 1
    return {"itemLevel": 0, "requiredLevel": 0, "qualityLevel": 0,
            "grid": 132, "progression": 109, "xp": [5000, 0, 0], "nodes": nodes,
            "rolls": [0] * 8,
            "abilities": [[15, 0, 0], [-1, -1, -1], [9, 0, 0], [0, 0, 0], [12, 0, 0]]}


def prepare():
    originals()
    if CASE.exists() or REQUEST.exists() or (CASE.parent / "probe-receipts.jsonl").exists():
        raise RuntimeError("unique trial/request/receipt destination already exists")
    history_receipt = json.loads((SOURCE.parent / "receipt.json").read_text())
    if history_receipt["source_db_sha256"] != ORIGINAL_SHA or history_receipt["baseline_db_sha256"] != SOURCE_SHA:
        raise RuntimeError("retained history-71 preparation provenance differs")
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    before_tables, before_schema = table_hashes(source), schema(source)
    identity = source.execute("SELECT account_id,runtime_key_hex,class,level,light FROM characters WHERE id='titan-light8'").fetchone()
    item = source.execute("SELECT id,owner_account_id,character_id,raw_bap_kind,public_hash,bucket,container,stack_count,power_level FROM items WHERE runtime_key_hex='60000019d42416a9'").fetchone()
    if identity != ("local-account", "200000000ef35ec8", "titan", 20, 1) or item != (
            "60000019d42416a9", "local-account", "titan-light8", 33478, 2455559914, "subclass", "equipped", 1, 0):
        raise RuntimeError("exact prepared character/subclass identity differs")
    raw = source.execute("SELECT state_json FROM item_talent_state WHERE item_id=?", (item[0],)).fetchone()[0]
    before = json.loads(raw)
    if before != expected_talents():
        raise RuntimeError("complete closed Striker talent state differs")
    after = copy.deepcopy(before)
    after["xp"][0] = 31000
    after["nodes"][16] = 1
    next_raw = json.dumps(after, separators=(",", ":"))
    CASE.mkdir(parents=True)
    (CASE / "client").mkdir()
    (CASE / "original-inputs").mkdir()
    for relative in CHANGED:
        target = CASE / "original-inputs" / Path(relative).name
        write_new(target, (ROOT / relative).read_bytes())
        shutil.copystat(ROOT / relative, target)
    shutil.copytree(STAGING, CASE / "source", ignore=shutil.ignore_patterns("__pycache__"))
    database = CASE / "server.sqlite"
    database.touch(exist_ok=False)
    target = sqlite3.connect(database, isolation_level=None)
    source.backup(target)
    if table_hashes(target) != before_tables or schema(target) != before_schema:
        raise RuntimeError("SQLite backup did not preserve all rows and schema")
    target.execute("BEGIN IMMEDIATE")
    try:
        count = target.execute("UPDATE item_talent_state SET state_json=? WHERE item_id=? AND state_json=?",
                               (next_raw, item[0], raw)).rowcount
        if count != 1:
            raise RuntimeError("exact prerequisite compare-and-set failed")
        after_tables = table_hashes(target)
        changed_tables = [name for name in before_tables if before_tables[name] != after_tables[name]]
        if changed_tables != ["item_talent_state"] or schema(target) != before_schema:
            raise RuntimeError("unrelated table/schema changed")
        source_others = source.execute("SELECT * FROM item_talent_state WHERE item_id<>? ORDER BY item_id", (item[0],)).fetchall()
        target_others = target.execute("SELECT * FROM item_talent_state WHERE item_id<>? ORDER BY item_id", (item[0],)).fetchall()
        if source_others != target_others:
            raise RuntimeError("another item's talents changed")
        if target.execute("PRAGMA integrity_check").fetchone() != ("ok",) or target.execute("PRAGMA foreign_key_check").fetchall():
            raise RuntimeError("prepared database integrity or foreign keys failed")
        target.commit()
    except BaseException:
        target.rollback()
        raise
    target.close()
    source.close()
    if sha(SOURCE) != SOURCE_SHA or sha(ORIGINAL) != ORIGINAL_SHA:
        raise RuntimeError("immutable sources changed")
    write_new(CASE / "before-talents.json", (raw + "\n").encode())
    write_new(CASE / "prepared-talents.json", (next_raw + "\n").encode())
    config = (ROOT / "client/rpcs3/config.yml").read_bytes()
    if config.count(b"  Renderer: Cubeb\n") != 1:
        raise RuntimeError("qualified one-field audio assistance transform differs")
    write_new(CASE / "config.yml", config.replace(b"  Renderer: Cubeb\n", b'  Renderer: "Null"\n'))
    database_sha = sha(database)
    server = f'''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp
export SQLITE_TMPDIR=/tmp
python3 - <<'CHECK'
import hashlib
from pathlib import Path
for path,expected in {{'{NATIVE}/server.sqlite':'{database_sha}','/run/bin/d1-v2-server-grenade-probe':'{BINARY_SHA}'}}.items():
    if hashlib.sha256(Path(path).read_bytes()).hexdigest()!=expected:
        raise SystemExit('exact grenade input differs: '+path)
CHECK
TRACE_DIR={NATIVE}/traces
mkdir -- "$TRACE_DIR"
python3 /run/configure_addresses.py 172.30.233.11 172.30.233.12
cd /run/server
exec /run/bin/d1-v2-server-grenade-probe serve -insecure-local-auth -db {NATIVE}/server.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.30.233.10:10000 -bap-activity 172.30.233.10:30001 -stun 172.30.233.11:3478,172.30.233.11:3074 -stun-alternate-ip 172.30.233.12 -world-udp 172.30.233.10:3074 -content-base-url http://172.30.233.10:8080/retail/v1 -trace-dir "$TRACE_DIR" -seed tower-solo-gold -metrics "" -changelog-git-dir ""
'''
    game = f'''#!/bin/bash
set -euo pipefail
export XDG_CONFIG_HOME=/run/client
export DISPLAY=:99
export RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
cd /run
test ! -e {NATIVE}/client-stdout.log
python3 /run/tools/rpcs3ctl.py status
python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf --wait-pine 30 --log {NATIVE}/client-stdout.log
'''
    for name, text in (("start-server.sh", server), ("start-game.sh", game)):
        write_new(CASE / name, text.encode())
        (CASE / name).chmod(0o755)
        subprocess.run(["bash", "-n", str(CASE / name)], check=True)
    active = {"start-server.sh": sha(CASE / "start-server.sh"),
              "start-game.sh": sha(CASE / "start-game.sh"), "client/rpcs3/config.yml": sha(CASE / "config.yml")}
    receipt = {"original_hashes": BASELINE, "active_hashes": active, "binary_sha256": BINARY_SHA,
               "source_db_sha256": SOURCE_SHA, "original_pre_history_db_sha256": ORIGINAL_SHA,
               "prepared_db_sha256": database_sha, "history71_preparation": history_receipt,
               "only_new_preparation_deltas": [{"path": "/xp/0", "before": 5000, "after": 31000},
                                               {"path": "/nodes/16", "before": 0, "after": 1}],
               "all_other_rows_and_schema_held": True, "backup_byte_identity_assumed": False,
               "before_tables": before_tables, "prepared_tables": after_tables,
               "scope": "Disclosed unearned, stopped prerequisite setup only. No publication, purchase, throw, target or cooldown write."}
    write_new(CASE / "preparation-receipt.json", (json.dumps(receipt, indent=2) + "\n").encode())
    for relative in CHANGED:
        install(CASE / Path(relative).name, ROOT / relative)
    for path in (CASE.parent, CASE, *CASE.rglob("*")):
        os.chown(path, 1000, 1000)
    verify()


def verify():
    stopped()
    receipt = json.loads((CASE / "preparation-receipt.json").read_text())
    for relative, expected in receipt["active_hashes"].items():
        if sha(ROOT / relative) != expected:
            raise RuntimeError("dependent start refused: " + relative)
    if sha(BINARY) != BINARY_SHA or sha(SOURCE) != SOURCE_SHA or sha(CASE / "server.sqlite") != receipt["prepared_db_sha256"]:
        raise RuntimeError("dependent start refused: binary or stopped database differs")
    if REQUEST.exists() or (CASE / "traces").exists():
        raise RuntimeError("dependent start refused: existing request or trace")
    print(json.dumps({"prepared": True, "case": str(CASE), "binary_sha256": BINARY_SHA,
                      "processes_started": False}, indent=2))


def restore():
    stopped()
    receipt = json.loads((CASE / "preparation-receipt.json").read_text())
    for relative, expected in receipt["active_hashes"].items():
        if sha(ROOT / relative) != expected:
            raise RuntimeError("refuse unexpected active input: " + relative)
    if REQUEST.exists():
        closed = CASE / "closed-final-request.json"
        if closed.exists():
            raise RuntimeError("closed request already exists")
        REQUEST.rename(closed)
    for relative in CHANGED:
        install(CASE / "original-inputs" / Path(relative).name, ROOT / relative)
    originals()
    write_new(CASE / "restoration-receipt.json", (json.dumps({"original_hashes": BASELINE,
              "source_db_sha256": SOURCE_SHA, "request_removed_from_active_path": not REQUEST.exists(),
              "status": "Both owned containers stopped; all five global baseline hashes restore."}, indent=2) + "\n").encode())


if __name__ == "__main__":
    if os.geteuid() != 0:
        raise RuntimeError("run the entire owned preparation/restore through the qualified sudo-n host path")
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("prepare", "verify", "restore"))
    {"prepare": prepare, "verify": verify, "restore": restore}[parser.parse_args().action]()
