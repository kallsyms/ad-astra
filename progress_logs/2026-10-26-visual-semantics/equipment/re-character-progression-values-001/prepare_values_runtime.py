"""Activate only the guarded current-reputation trial after the closed ordinary qualification."""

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

CASE = ROOT / "evidence/cases/eq-character-progression-values-001/trial-001"
NATIVE = "/run/evidence/cases/eq-character-progression-values-001/trial-001"
SOURCE = ROOT / "evidence/cases/eq-character-progression-values-001/qualification-001/final.sqlite"
SOURCE_SHA = "e72b795c8b17cdea795b6cd22b436a56b3b80adeb1c49c6f414ccf39e250cca5"
SERVER_SHA = "5aec882c5fd8d25dad029752806edf32190ff3187f014e2766d29f17246600ce"
OLD = ROOT / "evidence/cases/eq-selected-grenade-001/trial-001"
OLD_NATIVE = "/run/evidence/cases/eq-selected-grenade-001/trial-001"
OLD_BINARY_SHA = "c6c432a1351fe1f4cc74086e5907d4482a640594d208cc20310fede12180d173"
SERVER = "d1-visual-semantics-equipment-20261026-server"
CLIENT = "d1-visual-semantics-equipment-20261026-client"
CHANGED = ("start-server.sh", "start-game.sh", "client/rpcs3/config.yml", "server/visual-probe/equipment-lock-request.json")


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
    assert sha(ROOT / "bin/d1-v2-server-character-progression001") == SERVER_SHA


def prepare():
    originals()
    fixture = json.loads((CASE / "fixture-preparation001.json").read_text())
    assert sha(CASE / "server.sqlite") == fixture["prepared_db_sha256"]
    assert fixture["source_db_sha256"] == SOURCE_SHA
    current = connect(CASE / "server.sqlite")
    assert table_hashes(current) == fixture["all_table_hashes"]
    profile = json.loads(current.execute("SELECT progression_json FROM characters WHERE id='titan-light8'").fetchone()[0])
    assert len(profile["initial_progressions"]) == 37 and profile["initial_progressions"][13] == [0, 0, 0]
    current.close()
    (CASE / "original-inputs").mkdir()
    for relative in CHANGED:
        shutil.copy2(ROOT / relative, CASE / "original-inputs" / Path(relative).name)
    old_db_sha = json.loads((OLD / "preparation-receipt.json").read_text())["prepared_db_sha256"]
    server = (OLD / "start-server.sh").read_text()
    assert server.count(OLD_BINARY_SHA) == server.count(old_db_sha) == 1
    server = server.replace(OLD_NATIVE, NATIVE).replace(OLD_BINARY_SHA, SERVER_SHA).replace(
        old_db_sha, fixture["prepared_db_sha256"]).replace("d1-v2-server-grenade-probe", "d1-v2-server-character-progression001")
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
    safe_request = {"case_id": "values-not-armed", "scope": "main", "domain": "equipment_character_progression_values",
                    "action": "publish", "expected_session_id": "", "deadline_unix_milli": 0}
    write(CASE / "equipment-lock-request.json", (json.dumps(safe_request) + "\n").encode())
    active = {relative: sha(CASE / Path(relative).name) for relative in CHANGED}
    receipt_path = ROOT / "server/visual-probe/equipment-lock-receipts.jsonl"
    record(CASE / "preparation-receipt.json", {
        "source_db_sha256": SOURCE_SHA, "private_server_sha256": SERVER_SHA,
        "prepared_db_sha256": fixture["prepared_db_sha256"], "active_hashes": active,
        "original_hashes": BASELINE, "fixture_preparation": "fixture-preparation001.json",
        "probe_receipt_prefix_bytes": receipt_path.stat().st_size if receipt_path.exists() else 0,
        "limit": "No item/talent/reference/history/XP cell was prepared. Measured publications change only slot 13 current reputation total 0/1500/0, with sibling counters and definition 126 held. No earned reputation, reward transaction, item, World or DB progression mutation."})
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
    assert sha(ROOT / "bin/d1-v2-server-character-progression001") == SERVER_SHA and sha(SOURCE) == SOURCE_SHA
    assert not (CASE / "traces").exists()
    print(json.dumps({"prepared": True, "runtime_started": False,
                      "progression_slot": 13, "current_control": [0, 1500, 0], "no_purchase": True}))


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
                   if len(line.split(None, 1)) == 2 and line.split(None, 1)[1].startswith("/run/bin/d1-v2-server-character-progression001 serve ")]
        if len(entries) == 1:
            break
        assert not entries and attempt < 8, entries
        time.sleep(0.25)
    host_pid = int(entries[0][0])
    native_pid = int(next(line.split()[-1] for line in Path(f"/proc/{host_pid}/status").read_text().splitlines() if line.startswith("NSpid:")))
    prefix = f"/proc/{native_pid}"
    assert run(["docker", "exec", SERVER, "readlink", prefix + "/exe"]).strip() == "/run/bin/d1-v2-server-character-progression001"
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


def restore():
    stopped()
    preparation = json.loads((CASE / "preparation-receipt.json").read_text())
    for relative, expected in preparation["active_hashes"].items():
        if relative == "server/visual-probe/equipment-lock-request.json" and (CASE / "current-request-receipt.json").exists():
            expected = json.loads((CASE / "current-request-receipt.json").read_text())["installed_request_sha256"]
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
    parser.add_argument("action", choices=("prepare", "verify", "qualify", "restore"))
    arguments = parser.parse_args()
    {"prepare": prepare, "verify": verify, "qualify": qualify,
     "restore": restore}[arguments.action]()
