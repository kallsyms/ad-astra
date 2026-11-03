#!/usr/bin/env python3
"""Prepare stopped, isolated roster-only palette fixtures on the owned host."""

import hashlib
import json
import os
import sqlite3
import subprocess
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-item-dye-roster-001"
SOURCE = ROOT / "evidence/server/variant2-run002-final-closed-20261027/server.sqlite"
SOURCE_SHA = "bb93b3d62e277b987bdd565d5c9cd06e447ece7d7ba4ffe578ca3379e927be39"
BASELINE_SHA = "7080bb5617cf4c69f7b0d225585fc02cfa285912e4e21a089061a1e5aba7febe"
SERVER_SHA = "f40c003a0daf440e32fcbfad958cab11d549bf76e6755e0f4b7ddf81a8fc0333"
KEY = "60000019d457a789"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def stopped_containers():
    for suffix in ("server", "client"):
        name = "d1-visual-semantics-equipment-20261026-" + suffix
        state = json.loads(subprocess.check_output(
            ["docker", "inspect", "--format", "{{json .State}}", name], text=True))
        if state["Running"] or state["Pid"] != 0:
            raise RuntimeError("owned containers must be stopped before fixture preparation")


def readonly(path):
    connection = sqlite3.connect("file:" + str(path) + "?immutable=1&mode=ro", uri=True)
    connection.row_factory = sqlite3.Row
    return connection


def table_hashes(connection):
    result = {}
    names = [row[0] for row in connection.execute(
        "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")]
    for name in names:
        quoted = '"' + name.replace('"', '""') + '"'
        rows = [list(row) for row in connection.execute("SELECT * FROM " + quoted)]
        encoded = json.dumps(rows, sort_keys=True, default=lambda value: {"hex": value.hex()})
        result[name] = hashlib.sha256(encoded.encode()).hexdigest()
    return result


def main():
    stopped_containers()
    if digest(SOURCE) != SOURCE_SHA or digest(ROOT / "server/server.sqlite") != BASELINE_SHA:
        raise RuntimeError("closed fixture or restored original baseline differs")
    if digest(ROOT / "bin/d1-v2-server-item-probe") != SERVER_SHA:
        raise RuntimeError("exact existing private serving binary required")
    source = readonly(SOURCE)
    if source.execute("PRAGMA integrity_check").fetchone()[0] != "ok":
        raise RuntimeError("closed source DB integrity failed")
    item = dict(source.execute("SELECT * FROM items WHERE id=?", (KEY,)).fetchone())
    expected = ("local-account", "titan-light8", 248874959, 32979, "chest", "equipped", 1)
    actual = tuple(item[name] for name in (
        "owner_account_id", "character_id", "public_hash", "raw_bap_kind", "bucket", "container", "stack_count"))
    if actual != expected:
        raise RuntimeError("exact owned equipped Scoutmail required")
    shader = source.execute(
        "SELECT raw_bap_kind FROM items WHERE character_id=? AND bucket='shader' AND container='equipped'",
        ("titan-light8",)).fetchall()
    if len(shader) != 1 or shader[0][0] != 36208:
        raise RuntimeError("held Default Shader required")
    if source.execute("SELECT state_json FROM item_visual_state WHERE item_id=?", (KEY,)).fetchone():
        raise RuntimeError("original instance override must be absent")
    CASE.mkdir(parents=True, exist_ok=False)
    original_tables = table_hashes(source)
    phases = []
    for phase, color in (("A", 567), ("B", 3805), ("A2", 567)):
        folder = CASE / phase
        folder.mkdir()
        database = folder / "server.sqlite"
        database.touch(mode=0o600, exist_ok=False)
        destination = sqlite3.connect(database)
        source.backup(destination)
        state_json = json.dumps([{"channel": 0, "color": color}], separators=(",", ":"))
        destination.execute("INSERT INTO item_visual_state(item_id,state_json) VALUES(?,?)", (KEY, state_json))
        destination.commit()
        hashes = table_hashes(destination)
        destination.close()
        changed = [name for name in original_tables if hashes[name] != original_tables[name]]
        if changed != ["item_visual_state"]:
            raise RuntimeError("fixture changed an unrelated source table")
        native = "/run/evidence/cases/eq-item-dye-roster-001/" + phase
        launcher = f'''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp
export SQLITE_TMPDIR=/tmp
python3 - <<'CHECK'
import hashlib
from pathlib import Path
expected = {{'{native}/server.sqlite': '{digest(database)}', '/run/bin/d1-v2-server-item-probe': '{SERVER_SHA}'}}
for name, wanted in expected.items():
    if hashlib.sha256(Path(name).read_bytes()).hexdigest() != wanted:
        raise SystemExit('exact isolated trial input changed: ' + name)
CHECK
TRACE_DIR={native}/traces
mkdir -- "$TRACE_DIR"
python3 /run/configure_addresses.py 172.30.233.11 172.30.233.12
cd /run/server
exec /run/bin/d1-v2-server-item-probe serve -insecure-local-auth -db {native}/server.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.30.233.10:10000 -bap-activity 172.30.233.10:30001 -stun 172.30.233.11:3478,172.30.233.11:3074 -stun-alternate-ip 172.30.233.12 -world-udp 172.30.233.10:3074 -content-base-url http://172.30.233.10:8080/retail/v1 -trace-dir "$TRACE_DIR" -seed tower-solo-gold -metrics "" -changelog-git-dir ""
'''
        (folder / "start-server.sh").write_text(launcher)
        phases.append({"phase": phase, "database": str(database), "database_sha256": digest(database),
                       "override_json": state_json, "table_hashes": hashes, "launcher_sha256": digest(folder / "start-server.sh")})
    source.close()
    for name in ("start-server.sh", "start-game.sh"):
        data = (ROOT / name).read_bytes()
        (CASE / ("original-" + name)).write_bytes(data)
    config = ROOT / "client/rpcs3/config.yml"
    original_config = config.read_bytes()
    (CASE / "original-config.yml").write_bytes(original_config)
    if digest(config) != "d78e67d488a75198211511011599833fafbc5a125ecb423e77ad509767d99834":
        raise RuntimeError("exact restored original config required")
    if original_config.count(b"  Renderer: Cubeb\n") != 1:
        raise RuntimeError("exact single audio field required")
    config.write_bytes(original_config.replace(b"  Renderer: Cubeb\n", b'  Renderer: "Null"\n'))
    request = ROOT / "server/visual-probe/equipment-lock-request.json"
    disabled_request = None
    if request.exists():
        disabled_request = {"original": str(request), "sha256": digest(request)}
        request.rename(request.with_name("equipment-lock-request.disabled-dye-roster-001.json"))
    receipt = {"source": str(SOURCE), "source_sha256": SOURCE_SHA,
               "original_baseline_held_sha256": digest(ROOT / "server/server.sqlite"),
               "original_table_hashes": original_tables, "phases": phases,
               "original_config_sha256": hashlib.sha256(original_config).hexdigest(),
               "trial_config_sha256": digest(config), "disabled_stale_private_request": disabled_request,
               "publication_completed": False, "native_input_sent": False}
    (CASE / "setup-receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"case": str(CASE), "prepared": [row["phase"] for row in phases],
                      "original_baseline_held": True, "native_input_sent": False}))


if __name__ == "__main__":
    main()
