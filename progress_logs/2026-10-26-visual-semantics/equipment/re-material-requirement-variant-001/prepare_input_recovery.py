#!/usr/bin/env python3
"""Prepare this reviewed material-cost trial on its stopped owned host."""

import hashlib
import json
import os
import sqlite3
import subprocess
import time
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-material-input-recovery-002"
SOURCE = ROOT / "evidence/server/variant2-run002-final-closed-20261027/server.sqlite"
SOURCE_SHA = "bb93b3d62e277b987bdd565d5c9cd06e447ece7d7ba4ffe578ca3379e927be39"
ORIGINAL_DB_SHA = "7080bb5617cf4c69f7b0d225585fc02cfa285912e4e21a089061a1e5aba7febe"
SERVER_SHA = "6d088618883d08bfb2dc46a6e4f783846462620168574940d54e759bc7df0528"
OLD_SERVER_SHA = "f40c003a0daf440e32fcbfad958cab11d549bf76e6755e0f4b7ddf81a8fc0333"
RPCS3_SHA = "fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
ELF_SHA = "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
KEY = "60000019d457b339"
NATIVE = "/run/evidence/cases/eq-material-input-recovery-002"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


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
    containers = []
    for suffix, address in (("server", "172.30.233.10"), ("client", "172.30.233.20")):
        name = "d1-visual-semantics-equipment-20261026-" + suffix
        state = json.loads(subprocess.check_output(["docker", "inspect", name]))[0]
        if state["State"]["Running"] or state["State"]["Pid"]:
            raise RuntimeError("both owned containers must be stopped")
        mounts = {row["Destination"]: row for row in state["Mounts"]}
        if mounts["/run"]["Source"] != str(ROOT) or mounts["/run/evidence"]["Source"] != str(ROOT / "evidence"):
            raise RuntimeError("owned mount binding changed")
        networks = state["NetworkSettings"]["Networks"]
        if len(networks) != 1 or next(iter(networks.values()))["IPAMConfig"]["IPv4Address"] != address:
            raise RuntimeError("isolated static network binding changed")
        containers.append({"name": name, "state": state["State"], "static_ip": address})
    checks = {
        SOURCE: SOURCE_SHA,
        ROOT / "server/server.sqlite": ORIGINAL_DB_SHA,
        ROOT / "bin/d1-v2-server-material-probe": SERVER_SHA,
        ROOT / "bin/d1-v2-server-item-probe": OLD_SERVER_SHA,
        ROOT / "bin/rpcn34/rpcs3": RPCS3_SHA,
        ELF: ELF_SHA,
        ROOT / "client/rpcs3/config.yml": "d78e67d488a75198211511011599833fafbc5a125ecb423e77ad509767d99834",
        ROOT / "start-server.sh": "eeaf8c70f85eea445fd5378019ea1768951aef676ec06bb41e3a073fa49e1872",
        ROOT / "start-game.sh": "7e1a83657d5c63bd6cb016abd467f821687d915cbc75e55e75b6fc07eed73b1e",
    }
    for path, wanted in checks.items():
        if digest(path) != wanted:
            raise RuntimeError("exact stopped trial binding differs: " + str(path))
    for suffix in ("-wal", "-shm"):
        if Path(str(ROOT / "server/server.sqlite") + suffix).exists():
            raise RuntimeError("original DB has a sidecar")
    if CASE.exists():
        raise RuntimeError("case already exists; inspect before any retry")
    temporary = ROOT / "start-server.material-input-recovery-002.tmp"
    if temporary.exists():
        raise RuntimeError("temporary launcher path already exists")
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    source.row_factory = sqlite3.Row
    if source.execute("PRAGMA integrity_check").fetchone()[0] != "ok":
        raise RuntimeError("closed source DB failed integrity")
    row = source.execute("SELECT i.*, t.state_json FROM items i JOIN item_talent_state t ON i.id=t.item_id WHERE i.runtime_key_hex=?", (KEY,)).fetchone()
    item = dict(row)
    expected = ("local-account", "titan-light8", 1265320643, 34861, "primary", "backpack", 1)
    if tuple(item[name] for name in ("owner_account_id", "character_id", "public_hash", "raw_bap_kind", "bucket", "container", "stack_count")) != expected:
        raise RuntimeError("exact owned carried Unwilling item differs")
    talents = json.loads(item["state_json"])
    if talents["grid"] != 338 or talents["progression"] != 232 or talents["xp"] != [0, 0, 0]:
        raise RuntimeError("exact original grid/progression/XP differs")
    if talents["nodes"] != [int(index in (0, 6)) for index in range(36)] or talents["rolls"] != [0] * 8:
        raise RuntimeError("exact original nodes/rolls differ")
    request = ROOT / "server/visual-probe/equipment-lock-request.json"
    disabled = request.with_name("equipment-lock-request.disabled-material-input-recovery-002.json")
    if disabled.exists():
        raise RuntimeError("disabled request destination exists")
    if request.exists() and json.loads(request.read_text())["deadline_unix_milli"] >= int(time.time() * 1000):
        raise RuntimeError("original private request is not expired")
    config = ROOT / "client/rpcs3/config.yml"
    config_bytes = config.read_bytes()
    if config_bytes.count(b"  Renderer: Cubeb\n") != 1:
        raise RuntimeError("exact one-field audio assistance transform is unavailable")
    CASE.mkdir(parents=True)
    original_tables = table_hashes(source)
    database = CASE / "server.sqlite"
    database.touch(mode=0o600, exist_ok=False)
    destination = sqlite3.connect(database)
    source.backup(destination)
    prepared = json.loads(item["state_json"])
    prepared["xp"][0] = 12138
    encoded = json.dumps(prepared, separators=(",", ":"))
    changed = destination.execute("UPDATE item_talent_state SET state_json=? WHERE item_id=? AND state_json=?", (encoded, item["id"], item["state_json"]))
    if changed.rowcount != 1:
        raise RuntimeError("exact pretrial XP compare-and-set failed")
    destination.commit()
    prepared_tables = table_hashes(destination)
    if [name for name in original_tables if original_tables[name] != prepared_tables[name]] != ["item_talent_state"]:
        raise RuntimeError("unrelated table changed during prerequisite preparation")
    destination.close()
    source.close()
    for name in ("start-server.sh", "start-game.sh"):
        (CASE / ("original-" + name)).write_bytes((ROOT / name).read_bytes())
    (CASE / "original-config.yml").write_bytes(config_bytes)
    launcher = f'''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp
export SQLITE_TMPDIR=/tmp
python3 - <<'CHECK'
import hashlib
from pathlib import Path
for name,wanted in {{'{NATIVE}/server.sqlite':'{digest(database)}','/run/bin/d1-v2-server-material-probe':'{SERVER_SHA}'}}.items():
    if hashlib.sha256(Path(name).read_bytes()).hexdigest()!=wanted:
        raise SystemExit('exact stopped material trial input differs: '+name)
CHECK
TRACE_DIR={NATIVE}/traces
mkdir -- "$TRACE_DIR"
python3 /run/configure_addresses.py 172.30.233.11 172.30.233.12
cd /run/server
exec /run/bin/d1-v2-server-material-probe serve -insecure-local-auth -db {NATIVE}/server.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.30.233.10:10000 -bap-activity 172.30.233.10:30001 -stun 172.30.233.11:3478,172.30.233.11:3074 -stun-alternate-ip 172.30.233.12 -world-udp 172.30.233.10:3074 -content-base-url http://172.30.233.10:8080/retail/v1 -trace-dir "$TRACE_DIR" -seed tower-solo-gold -metrics "" -changelog-git-dir ""
'''
    game_launcher = f'''#!/bin/bash
set -euo pipefail
export XDG_CONFIG_HOME=/run/client
export DISPLAY=:99
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
cd /run
test ! -e {NATIVE}/client-stdout.log
python3 tools/rpcs3ctl.py status
python3 tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf --wait-pine 30 --log {NATIVE}/client-stdout.log
'''
    (CASE / "start-server.sh").write_text(launcher)
    (CASE / "start-game.sh").write_text(game_launcher)
    subprocess.run(["bash", "-n", str(CASE / "start-server.sh")], check=True)
    subprocess.run(["bash", "-n", str(CASE / "start-game.sh")], check=True)
    receipt = {"status": "prepared, not booted", "containers": containers,
               "exact_input_hashes": {str(path): wanted for path, wanted in checks.items()},
               "database": str(database), "database_sha256": digest(database),
               "original_tables": original_tables, "prepared_tables": prepared_tables,
               "talent_before": item["state_json"], "talent_after": encoded,
               "prerequisite": "XP[0] 0 to 12138 before baseline; exact native rank-4 threshold. Other fields and tables held. No earned XP or purchase claim.",
               "original_request_sha256": digest(request) if request.exists() else None,
               "original_request_path": str(request), "disabled_request_path": str(disabled),
               "original_config_sha256": digest(config),
               "trial_config_sha256": hashlib.sha256(config_bytes.replace(b"  Renderer: Cubeb\n", b'  Renderer: "Null"\n')).hexdigest(),
               "server_launcher_sha256": digest(CASE / "start-server.sh"),
               "game_launcher_sha256": digest(CASE / "start-game.sh"),
               "native_input_sent": False, "item_projection_written": False}
    (CASE / "setup-receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    if request.exists():
        request.rename(disabled)
    config.write_bytes(config_bytes.replace(b"  Renderer: Cubeb\n", b'  Renderer: "Null"\n'))
    temporary.write_text(launcher)
    temporary.chmod(0o755)
    temporary.replace(ROOT / "start-server.sh")
    for path in [CASE, *CASE.rglob("*")]:
        os.chown(path, 1000, 1000)
    if digest(ROOT / "server/server.sqlite") != ORIGINAL_DB_SHA:
        raise RuntimeError("original DB changed unexpectedly")
    print(json.dumps({"case": str(CASE), "prepared_db_sha256": digest(database),
                      "original_db_held": True, "native_input_sent": False}))


if __name__ == "__main__":
    main()
