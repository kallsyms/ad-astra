"""Prepare, qualify and restore one ordinary-server Nodes control phase."""

import argparse
import hashlib
import json
import os
import re
from pathlib import Path
import shutil
import sqlite3
import subprocess
import sys
import time

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path.insert(0, str(ROOT))
sys.path.insert(0, str(ROOT / "evidence/cases/eq-selected-grenade-001/trial-001/source"))
from prepare_native_channel_trial_002 import BASELINE, stopped, table_hashes

OLD = ROOT / "evidence/cases/eq-selected-grenade-001/trial-001"
SOURCE = OLD / "closed-state.sqlite"
SOURCE_SHA = "2944ead93c4a38a0b4e7760c8c4f1215cd65eea68a855e38fbbd1340f3a1a5f8"
BINARY_SHA = "dcf251a1c3f6d25590f24f067c2ebceafafebe9df61ae89effa3145f9393489f"
OLD_BINARY_SHA = "c6c432a1351fe1f4cc74086e5907d4482a640594d208cc20310fede12180d173"
SERVER = "d1-visual-semantics-equipment-20261026-server"
CLIENT = "d1-visual-semantics-equipment-20261026-client"
CHANGED = ("start-server.sh", "start-game.sh", "client/rpcs3/config.yml")


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def write(path, value):
    with path.open("xb") as stream:
        stream.write(value)


def record(path, value):
    write(path, (json.dumps(value, indent=2) + "\n").encode())


def run(arguments):
    return subprocess.run(arguments, capture_output=True, text=True, check=True).stdout


def install(source, target):
    owner = target.stat()
    temporary = target.with_name(target.name + ".nodes-tmp")
    write(temporary, source.read_bytes())
    shutil.copystat(source, temporary)
    os.chown(temporary, owner.st_uid, owner.st_gid)
    temporary.replace(target)


def originals():
    stopped()
    for relative, expected in BASELINE.items():
        assert sha(ROOT / relative) == expected, relative
    assert sha(SOURCE) == SOURCE_SHA
    assert sha(ROOT / "bin/d1-v2-server") == BINARY_SHA


def prepare(case, native, phase):
    originals()
    assert not case.exists()
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    before = table_hashes(source)
    schema = source.execute("SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name,tbl_name").fetchall()
    raw = source.execute("SELECT state_json FROM item_talent_state WHERE item_id='60000019d42416a9'").fetchone()[0]
    state = json.loads(raw)
    assert state == json.loads((OLD / "prepared-talents.json").read_text())
    assert state["nodes"][16] == 1 and state["abilities"][0] == [15, 0, 0]
    value = 0 if phase == "B" else 1
    next_state = json.loads(raw)
    next_state["nodes"][16] = value
    next_raw = json.dumps(next_state, separators=(",", ":"))
    case.mkdir(parents=True)
    (case / "client").mkdir()
    (case / "original-inputs").mkdir()
    for relative in CHANGED:
        target = case / "original-inputs" / Path(relative).name
        shutil.copy2(ROOT / relative, target)
    database = case / "server.sqlite"
    database.touch(exist_ok=False)
    target = sqlite3.connect(database)
    source.backup(target)
    assert table_hashes(target) == before
    assert target.execute("SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name,tbl_name").fetchall() == schema
    if phase == "B":
        assert target.execute("UPDATE item_talent_state SET state_json=? WHERE item_id='60000019d42416a9' AND state_json=?",
                              (next_raw, raw)).rowcount == 1
        target.commit()
    else:
        assert next_raw == raw
    after = table_hashes(target)
    changed_tables = [name for name in before if before[name] != after[name]]
    assert changed_tables == (["item_talent_state"] if phase == "B" else [])
    assert target.execute("PRAGMA integrity_check").fetchone() == ("ok",)
    target.close()
    source.close()
    assert sha(SOURCE) == SOURCE_SHA
    write(case / "expected-talents.json", (next_raw + "\n").encode())
    database_sha = sha(database)
    old_native = "/run/evidence/cases/eq-selected-grenade-001/trial-001"
    server = (OLD / "start-server.sh").read_text()
    assert server.count(OLD_BINARY_SHA) == 1
    old_prepared_sha = json.loads((OLD / "preparation-receipt.json").read_text())["prepared_db_sha256"]
    assert server.count(old_prepared_sha) == 1
    server = server.replace(old_native, native).replace(OLD_BINARY_SHA, BINARY_SHA).replace(
        old_prepared_sha, database_sha).replace("d1-v2-server-grenade-probe", "d1-v2-server")
    game = (OLD / "start-game.sh").read_text().replace(old_native, native)
    for name, text in (("start-server.sh", server), ("start-game.sh", game)):
        write(case / name, text.encode())
        (case / name).chmod(0o755)
        run(["bash", "-n", str(case / name)])
    config = (ROOT / "client/rpcs3/config.yml").read_bytes()
    assert config.count(b"  Renderer: Cubeb\n") == 1
    write(case / "config.yml", config.replace(b"  Renderer: Cubeb\n", b'  Renderer: "Null"\n'))
    display = (OLD / "source/preflight_grenade_display.py").read_text().replace(old_native, native)
    write(case / "preflight_display.py", display.encode())
    active = {relative: sha(case / Path(relative).name) for relative in CHANGED}
    record(case / "preparation-receipt.json", {
        "phase": phase, "node16": value, "source_db_sha256": SOURCE_SHA, "ordinary_binary_sha256": BINARY_SHA,
        "original_hashes": BASELINE, "active_hashes": active, "prepared_db_sha256": database_sha,
        "source_tables": before, "prepared_tables": after, "changed_tables": changed_tables,
        "sole_input_delta": [] if phase != "B" else [{"path": "/Nodes/16", "before": 1, "after": 0}],
        "all_other_rows_and_schema_held": True, "sqlite_byte_identity_assumed": False,
        "no_private_hook_or_override": True, "no_purchase_or_switch": True})
    for relative in CHANGED:
        install(case / Path(relative).name, ROOT / relative)
    for path in (case.parent, case, *case.rglob("*")):
        os.chown(path, 1000, 1000)
    verify(case)


def verify(case):
    stopped()
    receipt = json.loads((case / "preparation-receipt.json").read_text())
    for relative, expected in receipt["active_hashes"].items():
        assert sha(ROOT / relative) == expected, relative
    assert sha(case / "server.sqlite") == receipt["prepared_db_sha256"]
    assert sha(SOURCE) == SOURCE_SHA and sha(ROOT / "bin/d1-v2-server") == BINARY_SHA
    assert not (case / "traces").exists()
    print(json.dumps({"prepared": True, "case": str(case), "node16": receipt["node16"], "runtime_started": False}))


def qualify(case, native):
    receipt = json.loads((case / "preparation-receipt.json").read_text())
    for relative, expected in receipt["active_hashes"].items():
        assert sha(ROOT / relative) == expected, relative
    states = {row["Name"].lstrip("/"): row for row in json.loads(run(["docker", "inspect", SERVER, CLIENT]))}
    for name, address in ((SERVER, "172.30.233.10"), (CLIENT, "172.30.233.20")):
        assert states[name]["State"]["Status"] == "running"
        assert [value["IPAddress"] for value in states[name]["NetworkSettings"]["Networks"].values()] == [address]
    # The launcher checks a 150 MB binary before exec. Observe its exact Go
    # child for at most two seconds; never start another server on a refusal.
    entries = []
    for attempt in range(9):
        entries = [line.split(None, 1) for line in run(["docker", "top", SERVER, "-eo", "pid,args"]).splitlines()[1:]
                   if len(line.split(None, 1)) == 2 and line.split(None, 1)[1].startswith("/run/bin/d1-v2-server serve ")]
        if len(entries) == 1:
            break
        if entries or attempt == 8:
            raise RuntimeError("exact ordinary serving process did not settle: " + str(entries))
        time.sleep(0.25)
    host_pid = int(entries[0][0])
    native_pid = int(next(line.split()[-1] for line in Path(f"/proc/{host_pid}/status").read_text().splitlines() if line.startswith("NSpid:")))
    assert os.readlink(f"/proc/{host_pid}/ns/pid") == os.readlink(f"/proc/{states[SERVER]['State']['Pid']}/ns/pid")
    prefix = f"/proc/{native_pid}"
    executable = run(["docker", "exec", SERVER, "readlink", prefix + "/exe"]).strip()
    assert executable == "/run/bin/d1-v2-server"
    assert run(["docker", "exec", SERVER, "sha256sum", prefix + "/exe"]).split()[0] == BINARY_SHA
    argv = run(["docker", "exec", SERVER, "cat", prefix + "/cmdline"]).split("\0")
    for flag, expected in (("-db", native + "/server.sqlite"), ("-trace-dir", native + "/traces")):
        assert argv[argv.index(flag) + 1] == expected
    status = json.loads(run(["docker", "exec", "-e", "XDG_CONFIG_HOME=/run/client", CLIENT, "python3", "/run/tools/rpcs3ctl.py", "status"]))
    assert not status.get("processes") and not status.get("tracked_pid"), status
    record(case / "pre-game-orchestration-receipt.json", {"ready_for_single_game_launch": True,
           "host_pid": host_pid, "native_pid": native_pid, "executable": executable,
           "binary_sha256": BINARY_SHA, "argv": argv, "no_existing_emulator": True})
    print("Qualified ordinary server, exact phase DB/trace and stopped emulator")


def restore(case):
    stopped()
    receipt = json.loads((case / "preparation-receipt.json").read_text())
    for relative, expected in receipt["active_hashes"].items():
        assert sha(ROOT / relative) == expected, relative
    for relative in CHANGED:
        install(case / "original-inputs" / Path(relative).name, ROOT / relative)
    originals()
    record(case / "restoration-receipt.json", {"both_owned_containers_stopped": True,
           "all_five_global_hashes_restored": BASELINE, "source_db_held": SOURCE_SHA})
    print("Owned phase stopped and exact global hashes restored")


if __name__ == "__main__":
    assert os.geteuid() == 0, "run the complete owned operation through sudo-n"
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("prepare", "verify", "qualify", "restore"))
    parser.add_argument("--phase", required=True, choices=("A", "B", "A2"))
    parser.add_argument("--run-label")
    args = parser.parse_args()
    label = args.run_label or args.phase
    assert label == args.phase or re.fullmatch(re.escape(args.phase) + r"-recovery[0-9]{3}", label)
    case = ROOT / "evidence/cases/eq-talent-nodes-001" / label
    native = "/run/evidence/cases/eq-talent-nodes-001/" + label
    if args.action == "prepare":
        prepare(case, native, args.phase)
    elif args.action == "qualify":
        qualify(case, native)
    else:
        {"verify": verify, "restore": restore}[args.action](case)
