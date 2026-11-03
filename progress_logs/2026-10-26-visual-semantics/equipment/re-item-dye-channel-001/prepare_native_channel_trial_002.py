#!/usr/bin/env python3
"""Prepare only this approved stopped native Channel trial; never send input."""

import argparse
import hashlib
import json
import os
import shutil
import sqlite3
import subprocess
import time
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-native-dye-channel-roster-002"
NATIVE = "/run/evidence/cases/eq-native-dye-channel-roster-002"
SOURCE = ROOT / "evidence/server/variant2-run002-final-closed-20261027/server.sqlite"
SOURCE_SHA = "bb93b3d62e277b987bdd565d5c9cd06e447ece7d7ba4ffe578ca3379e927be39"
SERVER_SHA = "5b062c28907c521f90f8c4ec6b7c95aa0199782d6d3da061a113c4263b2e48a1"
BASELINE = {
    "server/server.sqlite": "7080bb5617cf4c69f7b0d225585fc02cfa285912e4e21a089061a1e5aba7febe",
    "client/rpcs3/config.yml": "d78e67d488a75198211511011599833fafbc5a125ecb423e77ad509767d99834",
    "start-server.sh": "eeaf8c70f85eea445fd5378019ea1768951aef676ec06bb41e3a073fa49e1872",
    "start-game.sh": "7e1a83657d5c63bd6cb016abd467f821687d915cbc75e55e75b6fc07eed73b1e",
    "server/visual-probe/equipment-lock-request.json": "1b14da11220fd29c0cef3c777259d71ef2b08ce39661bd07f614d2070d4ff57c",
}
REQUEST = ROOT / "server/visual-probe/equipment-roster-channel-request.json"
JOURNAL = ROOT / "server/visual-probe/equipment-roster-channel-journal.jsonl"
DISABLED = ROOT / "server/visual-probe/equipment-lock-request.disabled-channel-roster-002.json"


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def stopped():
    states = {}
    for suffix in ("server", "client"):
        name = "d1-visual-semantics-equipment-20261026-" + suffix
        record = json.loads(subprocess.check_output(["docker", "inspect", name]))[0]
        state = record["State"]
        if state["Running"] or state["Pid"]:
            raise RuntimeError("both owned containers must be stopped")
        mounts = {row["Destination"]: row["Source"] for row in record["Mounts"]}
        if mounts["/run"] != str(ROOT) or mounts["/run/evidence"] != str(ROOT / "evidence"):
            raise RuntimeError("owned mount binding differs")
        networks = record["NetworkSettings"]["Networks"]
        address = "172.30.233.10" if suffix == "server" else "172.30.233.20"
        if len(networks) != 1 or next(iter(networks.values()))["IPAMConfig"]["IPv4Address"] != address:
            raise RuntimeError("isolated network binding differs")
        states[name] = state
    return states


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


def prepare():
    states = stopped()
    if CASE.exists() or DISABLED.exists() or REQUEST.exists() or JOURNAL.exists():
        raise RuntimeError("case/request/journal destination exists; inspect before retry")
    for name, expected in BASELINE.items():
        if sha(ROOT / name) != expected:
            raise RuntimeError("exact restored baseline differs: " + name)
    if sha(SOURCE) != SOURCE_SHA or sha(ROOT / "bin/d1-v2-server-channel-roster-white-probe") != SERVER_SHA:
        raise RuntimeError("qualified closed source or new binary differs")
    if sha(ROOT / "bin/rpcn34/rpcs3") != "fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a":
        raise RuntimeError("qualified custom RPCS3 differs")
    elf = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
    if sha(elf) != "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c":
        raise RuntimeError("qualified game ELF differs")
    for suffix in ("-wal", "-shm"):
        if Path(str(ROOT / "server/server.sqlite") + suffix).exists():
            raise RuntimeError("original database has a sidecar")
    old_request = ROOT / "server/visual-probe/equipment-lock-request.json"
    if json.loads(old_request.read_text())["deadline_unix_milli"] >= int(time.time()*1000):
        raise RuntimeError("unrelated private request is not expired")
    config = (ROOT / "client/rpcs3/config.yml").read_bytes()
    if config.count(b"  Renderer: Cubeb\n") != 1:
        raise RuntimeError("exact one-line audio assistance transform unavailable")
    null_config = config.replace(b"  Renderer: Cubeb\n", b'  Renderer: "Null"\n')
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    if source.execute("PRAGMA integrity_check").fetchone()[0] != "ok":
        raise RuntimeError("closed source database integrity failed")
    source_tables = table_hashes(source)
    CASE.mkdir()
    for relative in ("start-server.sh", "start-game.sh", "client/rpcs3/config.yml"):
        shutil.copy2(ROOT / relative, CASE / ("original-" + Path(relative).name))
    phases = {}
    for phase in ("A", "B", "A2"):
        out = CASE / ("phase-" + phase)
        out.mkdir()
        database = out / "server.sqlite"
        database.touch(mode=0o600)
        connection = sqlite3.connect(database)
        source.backup(connection)
        actual = table_hashes(connection)
        if actual != source_tables:
            raise RuntimeError("clone table state differs before native preparation")
        connection.close()
        native = NATIVE + "/phase-" + phase
        launcher = f'''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp
export SQLITE_TMPDIR=/tmp
python3 - <<'CHECK'
import hashlib
from pathlib import Path
for name,wanted in {{'{native}/server.sqlite':'{sha(database)}','/run/bin/d1-v2-server-channel-roster-white-probe':'{SERVER_SHA}'}}.items():
    if hashlib.sha256(Path(name).read_bytes()).hexdigest()!=wanted:
        raise SystemExit('exact Channel trial input differs: '+name)
CHECK
TRACE_DIR={native}/traces
mkdir -- "$TRACE_DIR"
python3 /run/configure_addresses.py 172.30.233.11 172.30.233.12
cd /run/server
exec /run/bin/d1-v2-server-channel-roster-white-probe serve -insecure-local-auth -db {native}/server.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.30.233.10:10000 -bap-activity 172.30.233.10:30001 -stun 172.30.233.11:3478,172.30.233.11:3074 -stun-alternate-ip 172.30.233.12 -world-udp 172.30.233.10:3074 -content-base-url http://172.30.233.10:8080/retail/v1 -trace-dir "$TRACE_DIR" -seed tower-solo-gold -metrics "" -changelog-git-dir ""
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
        phases[phase] = {"database_sha256": sha(database),
                         "launcher_sha256": sha(out / "start-server.sh"),
                         "game_launcher_sha256": sha(out / "start-game.sh")}
    source.close()
    if len({row["database_sha256"] for row in phases.values()}) != 1:
        raise RuntimeError("three prepared native DB clones differ")
    record = {"status": "Three identical stopped clones prepared; no native input or publication.",
              "containers": states, "original_hashes": BASELINE, "source_db_sha256": SOURCE_SHA,
              "source_table_hashes": source_tables, "phases": phases, "server_sha256": SERVER_SHA,
              "trial_config_sha256": hashlib.sha256(null_config).hexdigest(),
              "original_private_request_disabled_as": str(DISABLED),
              "native_only_prerequisite": "The typed response adapter prepares A's palette vector; no item, visual, talent or progression DB mutation."}
    (CASE / "setup-receipt.json").write_text(json.dumps(record, indent=2)+"\n")
    old_request.rename(DISABLED)
    (ROOT / "client/rpcs3/config.yml").write_bytes(null_config)
    for path in [CASE, *CASE.rglob("*")]:
        os.chown(path, 1000, 1000)
    print(json.dumps({"case": str(CASE), "prepared_db_sha256": phases["A"]["database_sha256"],
                      "original_db_held": sha(ROOT / "server/server.sqlite") == BASELINE["server/server.sqlite"]}))


def activate(phase):
    stopped()
    setup = json.loads((CASE / "setup-receipt.json").read_text())
    out = CASE / ("phase-" + phase)
    if (out / "activation-receipt.json").exists() or (out / "traces").exists():
        raise RuntimeError("phase already activated; no blind restart")
    if phase != "A":
        prior = "A" if phase == "B" else "B"
        closure = json.loads((CASE / ("phase-" + prior) / "closure.json").read_text())
        if not closure["native_response_qualified"] or (prior == "A" and not closure["qualified_white_upper_plate"]):
            raise RuntimeError("prior native gate is unqualified")
    if sha(out / "server.sqlite") != setup["phases"][phase]["database_sha256"]:
        raise RuntimeError("stopped clone changed before activation")
    if sha(ROOT / "client/rpcs3/config.yml") != setup["trial_config_sha256"]:
        raise RuntimeError("held trial config changed")
    if REQUEST.exists():
        expected_prior = "a" if phase == "B" else "b" if phase == "A2" else None
        previous = json.loads(REQUEST.read_text())
        if expected_prior is None or previous["case_id"] != "eq-native-dye-channel-002-" + expected_prior:
            raise RuntimeError("unexpected existing private roster request")
        shutil.copy2(REQUEST, out / "previous-phase-request.json")
    request = {"case_id": "eq-native-dye-channel-002-" + phase.lower(),
               "phase": phase, "deadline_unix_milli": int(time.time()*1000)+15*60*1000}
    temporary = REQUEST.with_name(REQUEST.name + ".new-" + phase)
    with temporary.open("x") as stream:
        stream.write(json.dumps(request, indent=2)+"\n")
    temporary.replace(REQUEST)
    shutil.copy2(REQUEST, out / "request.json")
    temporary = ROOT / ("start-server.channel002-" + phase + ".tmp")
    with temporary.open("xb") as stream:
        stream.write((out / "start-server.sh").read_bytes())
    temporary.chmod(0o755)
    temporary.replace(ROOT / "start-server.sh")
    record = {"phase": phase, "request": request, "request_sha256": sha(REQUEST),
              "launcher_sha256": sha(ROOT / "start-server.sh"), "native_input_sent": False}
    (out / "activation-receipt.json").write_text(json.dumps(record, indent=2)+"\n")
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
