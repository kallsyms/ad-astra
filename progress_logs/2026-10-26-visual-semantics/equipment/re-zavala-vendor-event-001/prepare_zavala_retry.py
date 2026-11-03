"""Prepare one ordinary Zavala observation from an existing owned quest."""

import argparse
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess
import sys
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path.insert(0, str(ROOT))
from prepare_roster_light_trial import BASELINE, stopped, table_hashes, sha, run, install, record, write

CASE = ROOT / "evidence/cases/eq-zavala-vendor-event-001/trial-002"
NATIVE = "/run/evidence/cases/eq-zavala-vendor-event-001/trial-002"
SOURCE = ROOT / "evidence/server/variant2-run002-final-closed-20261027/server.sqlite"
SOURCE_SHA = "bb93b3d62e277b987bdd565d5c9cd06e447ece7d7ba4ffe578ca3379e927be39"
SERVER_SHA = "dcf251a1c3f6d25590f24f067c2ebceafafebe9df61ae89effa3145f9393489f"
OLD = ROOT / "evidence/cases/eq-selected-grenade-001/trial-001"
OLD_NATIVE = "/run/evidence/cases/eq-selected-grenade-001/trial-001"
OLD_BINARY_SHA = "c6c432a1351fe1f4cc74086e5907d4482a640594d208cc20310fede12180d173"
SERVER = "d1-visual-semantics-equipment-20261026-server"
CLIENT = "d1-visual-semantics-equipment-20261026-client"
CHANGED = ("start-server.sh", "start-game.sh", "client/rpcs3/config.yml")


def connect(path):
    connection = sqlite3.connect("file:" + str(path) + "?mode=ro", uri=True)
    connection.row_factory = sqlite3.Row
    return connection


def backup(source, destination):
    destination.touch(exist_ok=False)
    target = sqlite3.connect(destination)
    source.backup(target)
    assert table_hashes(target) == table_hashes(source)
    assert target.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
    target.close()


def originals():
    stopped()
    for relative, expected in BASELINE.items():
        assert sha(ROOT / relative) == expected, relative
    assert sha(SOURCE) == SOURCE_SHA
    assert sha(ROOT / "bin/d1-v2-server") == SERVER_SHA


def prepare():
    originals()
    assert not CASE.exists()
    readiness = json.loads((CASE.parent / "offline-inspection-receipt001.json").read_text())
    assert readiness["eligible"] and readiness["all_tables_held_after_inspection"]
    source = connect(SOURCE)
    assert tuple(source.execute("SELECT id,account_id,runtime_key_hex,level,light FROM characters WHERE id='titan-light8'").fetchone()) == (
        "titan-light8", "local-account", "200000000ef35ec8", 20, 1)
    item = dict(source.execute("SELECT * FROM items WHERE runtime_key_hex='60000019d457b332'").fetchone())
    assert item["raw_bap_kind"] == 38772 and item["public_hash"] == 4119986712
    assert source.execute("SELECT COUNT(*) FROM quest_reward_claims WHERE step_hash=4119986712").fetchone()[0] == 0
    before = table_hashes(source)
    CASE.mkdir(parents=True)
    (CASE / "client").mkdir()
    (CASE / "original-inputs").mkdir()
    for relative in CHANGED:
        shutil.copy2(ROOT / relative, CASE / "original-inputs" / Path(relative).name)
    backup(source, CASE / "server.sqlite")
    after = table_hashes(connect(CASE / "server.sqlite"))
    assert before == after
    source.close()
    assert sha(SOURCE) == SOURCE_SHA
    database_sha = sha(CASE / "server.sqlite")
    old_db_sha = json.loads((OLD / "preparation-receipt.json").read_text())["prepared_db_sha256"]
    server = (OLD / "start-server.sh").read_text()
    assert server.count(OLD_BINARY_SHA) == server.count(old_db_sha) == 1
    server = server.replace(OLD_NATIVE, NATIVE).replace(OLD_BINARY_SHA, SERVER_SHA).replace(
        old_db_sha, database_sha).replace("d1-v2-server-grenade-probe", "d1-v2-server")
    game = (OLD / "start-game.sh").read_text().replace(OLD_NATIVE, NATIVE)
    for name, text in (("start-server.sh", server), ("start-game.sh", game)):
        write(CASE / name, text.encode())
        (CASE / name).chmod(0o755)
        run(["bash", "-n", str(CASE / name)])
    config = (ROOT / "client/rpcs3/config.yml").read_bytes()
    assert config.count(b"  Renderer: Cubeb\n") == 1
    write(CASE / "config.yml", config.replace(b"  Renderer: Cubeb\n", b'  Renderer: "Null"\n'))
    display = (OLD / "source/preflight_grenade_display.py").read_text().replace(OLD_NATIVE, NATIVE)
    write(CASE / "preflight_display.py", display.encode())
    active = {relative: sha(CASE / Path(relative).name) for relative in CHANGED}
    record(CASE / "preparation-receipt.json", {
        "source_db_sha256": SOURCE_SHA, "ordinary_server_sha256": SERVER_SHA,
        "prepared_db_sha256": database_sha, "source_tables": before, "prepared_tables": after,
        "changed_preparation_tables": [], "existing_quest_item": item,
        "active_hashes": active, "original_hashes": BASELINE,
        "limit": "Existing owned Talk to Zavala quest; no grant, profile/history mutation or serving variant. Ordinary native action only."})
    for relative in CHANGED:
        install(CASE / Path(relative).name, ROOT / relative)
    for path in (CASE, *CASE.rglob("*")):
        os.chown(path, 1000, 1000)
    verify()


def verify():
    stopped()
    preparation = json.loads((CASE / "preparation-receipt.json").read_text())
    for relative, expected in preparation["active_hashes"].items():
        assert sha(ROOT / relative) == expected, relative
    assert sha(CASE / "server.sqlite") == preparation["prepared_db_sha256"]
    assert sha(ROOT / "bin/d1-v2-server") == SERVER_SHA and sha(SOURCE) == SOURCE_SHA
    assert not (CASE / "traces").exists()
    print(json.dumps({"prepared": True, "runtime_started": False,
                      "input_key": "60000019d457b332", "native_binding": [9, 28, 0, 113]}))


def qualify():
    preparation = json.loads((CASE / "preparation-receipt.json").read_text())
    for relative, expected in preparation["active_hashes"].items():
        assert sha(ROOT / relative) == expected
    states = {row["Name"].lstrip("/"): row for row in json.loads(run(["docker", "inspect", SERVER, CLIENT]))}
    for name, address in ((SERVER, "172.30.233.10"), (CLIENT, "172.30.233.20")):
        assert states[name]["State"]["Status"] == "running"
        assert [value["IPAddress"] for value in states[name]["NetworkSettings"]["Networks"].values()] == [address]
    entries = []
    for attempt in range(9):
        entries = [line.split(None, 1) for line in run(["docker", "top", SERVER, "-eo", "pid,args"]).splitlines()[1:]
                   if len(line.split(None, 1)) == 2 and line.split(None, 1)[1].startswith("/run/bin/d1-v2-server serve ")]
        if len(entries) == 1:
            break
        assert not entries and attempt < 8, entries
        time.sleep(0.25)
    host_pid = int(entries[0][0])
    native_pid = int(next(line.split()[-1] for line in Path(f"/proc/{host_pid}/status").read_text().splitlines() if line.startswith("NSpid:")))
    prefix = f"/proc/{native_pid}"
    assert run(["docker", "exec", SERVER, "readlink", prefix + "/exe"]).strip() == "/run/bin/d1-v2-server"
    assert run(["docker", "exec", SERVER, "sha256sum", prefix + "/exe"]).split()[0] == SERVER_SHA
    argv = run(["docker", "exec", SERVER, "cat", prefix + "/cmdline"]).split("\0")
    for flag, expected in (("-db", NATIVE + "/server.sqlite"), ("-trace-dir", NATIVE + "/traces")):
        assert argv[argv.index(flag) + 1] == expected
    status = json.loads(run(["docker", "exec", "-e", "XDG_CONFIG_HOME=/run/client", CLIENT,
                             "python3", "/run/tools/rpcs3ctl.py", "status"]))
    assert not status.get("processes") and not status.get("tracked_pid")
    record(CASE / "pre-game-orchestration-receipt.json", {
        "ordinary_server_qualified": True, "host_pid": host_pid, "native_pid": native_pid,
        "server_sha256": SERVER_SHA, "argv": argv, "no_existing_emulator": True})
    print("Exact ordinary server/owned DB/trace qualified; emulator is stopped")


def snapshot_pre():
    current = connect(CASE / "server.sqlite")
    source = connect(SOURCE)
    key = "60000019d457b332"
    assert dict(current.execute("SELECT * FROM items WHERE runtime_key_hex=?", (key,)).fetchone()) == dict(
        source.execute("SELECT * FROM items WHERE runtime_key_hex=?", (key,)).fetchone())
    assert current.execute("SELECT COUNT(*) FROM quest_reward_claims WHERE step_hash=4119986712").fetchone()[0] == 0
    backup(current, CASE / "before-action.sqlite")
    record(CASE / "before-action-receipt.json", {"input_key": key,
           "existing_input_still_owned": True, "no_claim_receipt_yet": True,
           "tables": table_hashes(current), "snapshot_sha256": sha(CASE / "before-action.sqlite")})
    current.close()
    source.close()


def restore():
    stopped()
    preparation = json.loads((CASE / "preparation-receipt.json").read_text())
    for relative, expected in preparation["active_hashes"].items():
        assert sha(ROOT / relative) == expected, relative
    for relative in CHANGED:
        install(CASE / "original-inputs" / Path(relative).name, ROOT / relative)
    originals()
    record(CASE / "restoration-receipt.json", {"both_owned_containers_stopped": True,
           "all_five_global_hashes_restored": BASELINE, "source_db_held": SOURCE_SHA})
    print("Owned trial stopped; exact five baseline hashes restored")


if __name__ == "__main__":
    assert os.geteuid() == 0, "run complete owned administrative operation through sudo-n"
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("prepare", "verify", "qualify", "snapshot-pre", "restore"))
    arguments = parser.parse_args()
    {"prepare": prepare, "verify": verify, "qualify": qualify,
     "snapshot-pre": snapshot_pre, "restore": restore}[arguments.action]()
