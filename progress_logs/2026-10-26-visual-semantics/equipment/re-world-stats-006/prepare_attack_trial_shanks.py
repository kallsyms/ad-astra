"""Prepare fresh approved Attack phases; never start processes or send input."""

import argparse
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess
import time

from prepare_native_channel_trial_002 import BASELINE, ROOT, sha, stopped, table_hashes
from prepare_read_only_stat_provider import SOURCE, SOURCE_SHA, require_held_item, schema_rows


CASE = ROOT / "evidence/cases/eq-world-attack-native-001"
NATIVE = "/run/evidence/cases/eq-world-attack-native-001"
STAGING = ROOT / "evidence/attack-runtime-staging-001"
REQUEST = ROOT / "server/visual-probe/equipment-attack-phase.json"
SERVER_SHA = "7f1af68c88572dc2d6af06cd462c9af645aa1f980eeaf530dacf737264c40b08"
SERVER = ROOT / "bin/d1-v2-server-attack-shanks-probe"
CHANGED = ("client/rpcs3/config.yml", "start-server.sh", "start-game.sh")


def install(source, target):
    temporary = target.with_name(target.name + ".attack-001.tmp")
    with temporary.open("xb") as stream:
        stream.write(source.read_bytes())
    shutil.copystat(source, temporary)
    temporary.replace(target)


def write_new(path, value):
    with path.open("x") as stream:
        stream.write(json.dumps(value, indent=2) + "\n")


def require_originals():
    stopped()
    for name, expected in BASELINE.items():
        if sha(ROOT / name) != expected:
            raise RuntimeError("restored original differs: " + name)
    if sha(SOURCE) != SOURCE_SHA or sha(SERVER) != SERVER_SHA:
        raise RuntimeError("immutable source or approved private binary differs")
    if any(Path(str(SOURCE) + suffix).exists() for suffix in ("-wal", "-shm")):
        raise RuntimeError("closed source has SQLite sidecars")


def prepare():
    require_originals()
    if CASE.exists() or REQUEST.exists():
        raise RuntimeError("unique case or request already exists")
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    require_held_item(source)
    tables, schema = table_hashes(source), schema_rows(source)
    CASE.mkdir()
    (CASE / "original-inputs").mkdir()
    for name in CHANGED:
        target = CASE / "original-inputs" / Path(name).name
        with target.open("xb") as stream:
            stream.write((ROOT / name).read_bytes())
        shutil.copystat(ROOT / name, target)
    shutil.copytree(STAGING, CASE / "source")
    config = (ROOT / CHANGED[0]).read_bytes()
    if config.count(b"  Renderer: Cubeb\n") != 1:
        raise RuntimeError("exact disclosed audio configuration transform unavailable")
    (CASE / "config.yml").write_bytes(config.replace(
        b"  Renderer: Cubeb\n", b'  Renderer: "Null"\n'))
    phases = {}
    for phase in ("A", "B", "A2"):
        out = CASE / ("phase-" + phase)
        out.mkdir()
        database = sqlite3.connect(out / "server.sqlite")
        source.backup(database)
        require_held_item(database)
        if table_hashes(database) != tables or schema_rows(database) != schema:
            raise RuntimeError("fresh backup changed rows or schema")
        if database.execute("PRAGMA integrity_check").fetchone() != ("ok",):
            raise RuntimeError("fresh backup failed integrity")
        if database.execute("PRAGMA foreign_key_check").fetchall():
            raise RuntimeError("fresh backup failed foreign-key checks")
        database.close()
        phases[phase] = {"prepared_db_sha256": sha(out / "server.sqlite")}
    source.close()
    if sha(SOURCE) != SOURCE_SHA:
        raise RuntimeError("immutable source changed during backup")
    write_new(CASE / "setup-receipt.json", {
        "source_db_sha256": SOURCE_SHA, "original_hashes": BASELINE,
        "phases": phases, "backup_all_rows_and_schema_equal": True,
        "backup_byte_equality_assumed": False, "server_sha256": SERVER_SHA,
        "measured_input": "Only World Primary stat 11; raw 5/100/5.",
        "stored_item_talent_mutation": False,
        "B_gate": "Individually bound nonlethal ordinary one-round A calibration required.",
    })
    for path in (CASE, *CASE.rglob("*")):
        os.chown(path, 1000, 1000)
    activate("A")


def activate(phase):
    stopped()
    setup = json.loads((CASE / "setup-receipt.json").read_text())
    current_path = CASE / "active-inputs.json"
    if current_path.exists():
        current = json.loads(current_path.read_text())
        for name, expected in current["activated_hashes"].items():
            if sha(ROOT / name) != expected:
                raise RuntimeError("refuse changed active input: " + name)
        if sha(REQUEST) != current["request_sha256"]:
            raise RuntimeError("active private request changed")
    else:
        require_originals()
        if REQUEST.exists():
            raise RuntimeError("request destination already exists")
    if phase != "A":
        calibration = json.loads((CASE / "phase-A/calibration-qualified.json").read_text())
        if calibration.get("qualified_nonlethal_single_round") is not True:
            raise RuntimeError("B refused: A ordinary hit is not qualified")
    out = CASE / ("phase-" + phase)
    native = NATIVE + "/phase-" + phase
    if (out / "activation-receipt.json").exists() or (out / "traces").exists():
        raise RuntimeError("phase already used; no replay or overwrite")
    if sha(out / "server.sqlite") != setup["phases"][phase]["prepared_db_sha256"]:
        raise RuntimeError("fresh phase DB differs")
    raw = 100 if phase == "B" else 5
    request = {"case_id": "eq-world-attack-native-001", "leg": phase,
               "raw_attack": raw, "deadline_unix_milli": int(time.time() * 1000) + 7000000}
    request_path = out / "phase-request.json"
    write_new(request_path, request)
    server = f'''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp
export SQLITE_TMPDIR=/tmp
python3 - <<'CHECK'
import hashlib
from pathlib import Path
for name,wanted in {{'{native}/server.sqlite':'{sha(out / "server.sqlite")}','/run/bin/d1-v2-server-attack-shanks-probe':'{SERVER_SHA}','/run/server/visual-probe/equipment-attack-phase.json':'{sha(request_path)}'}}.items():
    if hashlib.sha256(Path(name).read_bytes()).hexdigest()!=wanted:
        raise SystemExit('exact Attack input differs: '+name)
CHECK
TRACE_DIR={native}/traces
mkdir -- "$TRACE_DIR"
python3 /run/configure_addresses.py 172.30.233.11 172.30.233.12
cd /run/server
exec /run/bin/d1-v2-server-attack-shanks-probe serve -insecure-local-auth -db {native}/server.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.30.233.10:10000 -bap-activity 172.30.233.10:30001 -stun 172.30.233.11:3478,172.30.233.11:3074 -stun-alternate-ip 172.30.233.12 -world-udp 172.30.233.10:3074 -content-base-url http://172.30.233.10:8080/retail/v1 -trace-dir "$TRACE_DIR" -seed tower-solo-gold -metrics "" -changelog-git-dir ""
'''
    game = f'''#!/bin/bash
set -euo pipefail
export XDG_CONFIG_HOME=/run/client
export DISPLAY=:99
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
export RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log
cd /run
test ! -e {native}/client-stdout.log
python3 tools/rpcs3ctl.py status
python3 tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf --wait-pine 30 --log {native}/client-stdout.log
'''
    for name, text in (("start-server.sh", server), ("start-game.sh", game)):
        path = out / name
        path.write_text(text)
        path.chmod(0o755)
        subprocess.run(["bash", "-n", str(path)], check=True)
    active = {"phase": phase, "raw_attack": raw, "request_sha256": sha(request_path),
              "activated_hashes": {CHANGED[0]: sha(CASE / "config.yml"),
                  "start-server.sh": sha(out / "start-server.sh"),
                  "start-game.sh": sha(out / "start-game.sh")}}
    install(CASE / "config.yml", ROOT / CHANGED[0])
    for name in ("start-server.sh", "start-game.sh"):
        install(out / name, ROOT / name)
    install(request_path, REQUEST)
    write_new(out / "activation-receipt.json", active)
    current_path.write_text(json.dumps(active, indent=2) + "\n")
    for path in (out, *out.rglob("*"), current_path, REQUEST):
        os.chown(path, 1000, 1000)
    verify()


def verify():
    stopped()
    active = json.loads((CASE / "active-inputs.json").read_text())
    for name, expected in active["activated_hashes"].items():
        if sha(ROOT / name) != expected:
            raise RuntimeError("dependent start refused: " + name)
    if sha(REQUEST) != active["request_sha256"] or sha(SERVER) != SERVER_SHA:
        raise RuntimeError("dependent start refused: request or binary")
    if sha(SOURCE) != SOURCE_SHA:
        raise RuntimeError("immutable original changed")
    print(json.dumps({"prepared": True, "phase": active["phase"],
                      "case": str(CASE), "processes_started": False}, indent=2))


def restore():
    stopped()
    active = json.loads((CASE / "active-inputs.json").read_text())
    for name, expected in active["activated_hashes"].items():
        if sha(ROOT / name) != expected:
            raise RuntimeError("restore refuses unexpected external input: " + name)
    if sha(REQUEST) != active["request_sha256"]:
        raise RuntimeError("restore refuses changed private request")
    for name in CHANGED:
        install(CASE / "original-inputs" / Path(name).name, ROOT / name)
    REQUEST.unlink()
    require_originals()
    write_new(CASE / "restoration-receipt.json", {
        "status": "Both owned containers stopped; exact global originals restored.",
        "original_hashes": BASELINE, "private_request_removed": True,
        "immutable_source_sha256": SOURCE_SHA,
    })


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("prepare", "verify", "restore", "activate"))
    parser.add_argument("--phase", choices=("A", "B", "A2"), default="A")
    args = parser.parse_args()
    if args.action == "activate":
        activate(args.phase)
    else:
        {"prepare": prepare, "verify": verify, "restore": restore}[args.action]()
