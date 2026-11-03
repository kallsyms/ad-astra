"""Prepare/restore the owned, stopped Results quantity fixture; never boot it."""

import argparse
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess
import sys

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path.insert(0, str(Path(__file__).parent))
from prepare_native_channel_trial_002 import BASELINE, sha, stopped, table_hashes

CASE = ROOT / "evidence/cases/eq-results-quantity-001/trial-001"
NATIVE = "/run/evidence/cases/eq-results-quantity-001/trial-001"
STAGING = ROOT / "evidence/rewards-quantity-runtime-staging-001"
SOURCE = ROOT / "evidence/server/variant2-run002-final-closed-20261027/server.sqlite"
SOURCE_SHA = "bb93b3d62e277b987bdd565d5c9cd06e447ece7d7ba4ffe578ca3379e927be39"
BINARY = ROOT / "bin/d1-v2-server-results-quantity-probe"
BINARY_SHA = "01c17adb12864008316c57153293fe361d27581df7ca2aee71444addbe7cc670"
PRIVATE = ROOT / "server/visual-probe-equipment-quantity-001"
CHANGED = ("start-server.sh", "start-game.sh", "client/rpcs3/config.yml")


def write_new(path, data):
    with path.open("xb") as stream:
        stream.write(data)


def install(source, target):
    temporary = target.with_name(target.name + ".quantity-trial.tmp")
    write_new(temporary, source.read_bytes())
    shutil.copystat(source, temporary)
    temporary.replace(target)


def originals():
    stopped()
    for relative, expected in BASELINE.items():
        if sha(ROOT / relative) != expected:
            raise RuntimeError("restored original differs: " + relative)
    if sha(SOURCE) != SOURCE_SHA or sha(BINARY) != BINARY_SHA:
        raise RuntimeError("immutable source DB or approved private binary differs")
    if any(Path(str(SOURCE) + suffix).exists() for suffix in ("-wal", "-shm")):
        raise RuntimeError("closed immutable source has a sidecar")


def require_material(connection):
    item = connection.execute("SELECT owner_account_id,character_id,raw_bap_kind,bucket,container,stack_count FROM items WHERE runtime_key_hex=?",
                              ("60000019d457b32f",)).fetchone()
    reference = connection.execute("SELECT slot,meta0 FROM selected_item_references WHERE character_id=? AND runtime_key_hex=?",
                                   ("titan-light8", "60000019d457b32f")).fetchone()
    if item != ("local-account", "titan-light8", 34372, "material", "backpack", 3) or reference != (0, 3):
        raise RuntimeError("actual owned material/selected slot/count binding differs")
    return item, reference


def prepare():
    originals()
    if CASE.exists() or PRIVATE.exists():
        raise RuntimeError("unique trial/private path already exists")
    CASE.mkdir(parents=True)
    (CASE / "client").mkdir()
    (CASE / "original-inputs").mkdir()
    for relative in CHANGED:
        target = CASE / "original-inputs" / Path(relative).name
        write_new(target, (ROOT / relative).read_bytes())
        shutil.copystat(ROOT / relative, target)
    shutil.copytree(STAGING, CASE / "source", ignore=shutil.ignore_patterns("__pycache__"))
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    target = sqlite3.connect(CASE / "server.sqlite")
    source.backup(target)
    if table_hashes(source) != table_hashes(target):
        raise RuntimeError("backup changed source rows")
    schema = "SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name,tbl_name"
    if source.execute(schema).fetchall() != target.execute(schema).fetchall():
        raise RuntimeError("backup changed source schema")
    if target.execute("PRAGMA integrity_check").fetchone() != ("ok",) or target.execute("PRAGMA foreign_key_check").fetchall():
        raise RuntimeError("backup integrity or foreign-key check failed")
    item, reference = require_material(target)
    source.close()
    target.close()
    config = (ROOT / "client/rpcs3/config.yml").read_bytes()
    if config.count(b"  Renderer: Cubeb\n") != 1:
        raise RuntimeError("qualified audio configuration transform differs")
    write_new(CASE / "config.yml", config.replace(b"  Renderer: Cubeb\n", b'  Renderer: "Null"\n'))
    database_sha = sha(CASE / "server.sqlite")
    server = f'''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp
export SQLITE_TMPDIR=/tmp
python3 - <<'CHECK'
import hashlib
from pathlib import Path
for path,expected in {{'{NATIVE}/server.sqlite':'{database_sha}','/run/bin/d1-v2-server-results-quantity-probe':'{BINARY_SHA}'}}.items():
    if hashlib.sha256(Path(path).read_bytes()).hexdigest()!=expected:
        raise SystemExit('exact quantity input differs: '+path)
CHECK
TRACE_DIR={NATIVE}/traces
mkdir -- "$TRACE_DIR"
python3 /run/configure_addresses.py 172.30.233.11 172.30.233.12
cd /run/server
exec /run/bin/d1-v2-server-results-quantity-probe serve -insecure-local-auth -db {NATIVE}/server.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.30.233.10:10000 -bap-activity 172.30.233.10:30001 -stun 172.30.233.11:3478,172.30.233.11:3074 -stun-alternate-ip 172.30.233.12 -world-udp 172.30.233.10:3074 -content-base-url http://172.30.233.10:8080/retail/v1 -trace-dir "$TRACE_DIR" -seed tower-solo-gold -metrics "" -changelog-git-dir ""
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
    PRIVATE.mkdir()
    (PRIVATE / "requests").mkdir()
    active = {"start-server.sh": sha(CASE / "start-server.sh"), "start-game.sh": sha(CASE / "start-game.sh"),
              "client/rpcs3/config.yml": sha(CASE / "config.yml")}
    install(CASE / "config.yml", ROOT / "client/rpcs3/config.yml")
    for name in ("start-server.sh", "start-game.sh"):
        install(CASE / name, ROOT / name)
    receipt = dict(source_db_sha256=SOURCE_SHA, binary_sha256=BINARY_SHA, prepared_db_sha256=database_sha,
                   all_rows_and_schema_equal=True, byte_equality_assumed=False, item_binding=list(item),
                   selected_slot_and_meta0=list(reference), active_hashes=active, original_hashes=BASELINE,
                   fixture="HUD-only one owned material, outer Quantity 2/3/2; no grant or earned reward")
    write_new(CASE / "preparation-receipt.json", (json.dumps(receipt, indent=2) + "\n").encode())
    for parent in (CASE, PRIVATE):
        for path in (parent, *parent.rglob("*")):
            os.chown(path, 1000, 1000)
    verify()


def verify():
    stopped()
    receipt = json.loads((CASE / "preparation-receipt.json").read_text())
    for relative, expected in receipt["active_hashes"].items():
        if sha(ROOT / relative) != expected:
            raise RuntimeError("dependent start refused: " + relative)
    if sha(BINARY) != BINARY_SHA or sha(SOURCE) != SOURCE_SHA:
        raise RuntimeError("dependent start refused: binary or immutable source")
    print(json.dumps(dict(prepared=True, case=str(CASE), processes_started=False), indent=2))


def restore():
    stopped()
    receipt = json.loads((CASE / "preparation-receipt.json").read_text())
    for relative, expected in receipt["active_hashes"].items():
        if sha(ROOT / relative) != expected:
            raise RuntimeError("refuse unexpected current input: " + relative)
    closed = CASE / "closed-private-requests"
    if PRIVATE.exists():
        if closed.exists():
            raise RuntimeError("closed private request destination already exists")
        PRIVATE.rename(closed)
    for relative in CHANGED:
        install(CASE / "original-inputs" / Path(relative).name, ROOT / relative)
    originals()
    write_new(CASE / "restoration-receipt.json", (json.dumps(dict(original_hashes=BASELINE,
              source_db_sha256=SOURCE_SHA, active_private_path_removed=not PRIVATE.exists(),
              status="Both owned containers stopped; exact originals restored."), indent=2) + "\n").encode())


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("prepare", "verify", "restore"))
    {"prepare": prepare, "verify": verify, "restore": restore}[parser.parse_args().action]()
