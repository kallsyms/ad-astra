"""Prepare, qualify and restore one owned World weapon-pattern control phase."""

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
SOURCE = ROOT / "evidence/attack-lair-baseline-002/server.sqlite"
SOURCE_SHA = "a1d4f6f8c46a679a55ced1456831ebcfd252e8885290f94a1316102263f6efcf"
BINARY_SHA = "58bf5a07fb4031df461a4b677b52e02f265122c9f29e25b243a26b72d0dc534b"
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
    temporary = target.with_name(target.name + ".world-weapon-pattern-tmp")
    write(temporary, source.read_bytes())
    shutil.copystat(source, temporary)
    os.chown(temporary, owner.st_uid, owner.st_gid)
    temporary.replace(target)


def originals():
    stopped()
    for relative, expected in BASELINE.items():
        assert sha(ROOT / relative) == expected, relative
    assert sha(SOURCE) == SOURCE_SHA
    assert sha(ROOT / "evidence/server/variant2-run002-final-closed-20261027/server.sqlite") == "bb93b3d62e277b987bdd565d5c9cd06e447ece7d7ba4ffe578ca3379e927be39"
    assert sha(ROOT / "bin/d1-v2-server-world-weapon-pattern-probe") == BINARY_SHA


def prepare(case, native, phase):
    originals()
    assert not case.exists()
    if phase != "A":
        previous = "A" if phase == "B" else "B"
        closure = json.loads((case.parent / previous / "closed-state-receipt.json").read_text())
        assert closure["native_response_qualified"]
        if phase == "B":
            assert closure["positive_A_ordinary_one_round"] is True
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    before = table_hashes(source)
    schema = source.execute("SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name,tbl_name").fetchall()
    character = source.execute("SELECT id,account_id,runtime_key_hex,level,light FROM characters WHERE id='titan-light8'").fetchone()
    assert character == ("titan-light8", "local-account", "200000000ef35ec8", 20, 1), character
    value = 8 if phase == "B" else 5
    case.mkdir(parents=True)
    (case / "client").mkdir()
    (case / "original-inputs").mkdir()
    source_dir = case.parent / "source"
    if phase == "A":
        source_dir.mkdir()
        stage = ROOT / "evidence/world-weapon-pattern-stage001"
        for path in stage.iterdir():
            if path.is_file():
                shutil.copy2(path, source_dir / path.name)
    else:
        assert source_dir.is_dir()

    for relative in CHANGED:
        target = case / "original-inputs" / Path(relative).name
        shutil.copy2(ROOT / relative, target)
    database = case / "server.sqlite"
    database.touch(exist_ok=False)
    target = sqlite3.connect(database)
    source.backup(target)
    assert table_hashes(target) == before
    assert target.execute("SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name,tbl_name").fetchall() == schema
    after = table_hashes(target)
    changed_tables = [name for name in before if before[name] != after[name]]
    assert changed_tables == []
    assert target.execute("PRAGMA integrity_check").fetchone() == ("ok",)
    target.close()
    source.close()
    assert sha(SOURCE) == SOURCE_SHA
    database_sha = sha(database)
    old_native = "/run/evidence/cases/eq-selected-grenade-001/trial-001"
    server = (OLD / "start-server.sh").read_text()
    assert server.count(OLD_BINARY_SHA) == 1
    old_prepared_sha = json.loads((OLD / "preparation-receipt.json").read_text())["prepared_db_sha256"]
    assert server.count(old_prepared_sha) == 1
    server = server.replace(old_native, native).replace(OLD_BINARY_SHA, BINARY_SHA).replace(
        old_prepared_sha, database_sha).replace("d1-v2-server-grenade-probe", "d1-v2-server-world-weapon-pattern-probe")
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
    request_path = ROOT / "server/visual-probe/equipment-world-weapon-pattern.json"
    assert not request_path.exists()
    request = {"case_id": "eq-world-weapon-pattern-001", "leg": phase, "pattern": value,
               "deadline_unix_milli": int(time.time()*1000) + 30*60*1000}
    record(case / "request.json", request)
    write(request_path, (case / "request.json").read_bytes())
    active = {relative: sha(case / Path(relative).name) for relative in CHANGED}
    record(case / "preparation-receipt.json", {
        "phase": phase, "weapon_pattern": value, "source_db_sha256": SOURCE_SHA, "private_binary_sha256": BINARY_SHA,
        "original_hashes": BASELINE, "active_hashes": active, "prepared_db_sha256": database_sha,
        "source_tables": before, "prepared_tables": after, "changed_tables": changed_tables,
        "sole_input_delta": "Native-only World Primary weapon pattern5/8/5; all other source inputs held",
        "all_other_rows_and_schema_held": True, "sqlite_byte_identity_assumed": False,
        "typed_private_world_only": True, "no_purchase_or_switch": True})
    for relative in CHANGED:
        install(case / Path(relative).name, ROOT / relative)
    for path in (case.parent, source_dir, *source_dir.rglob("*"), case, *case.rglob("*")):
        os.chown(path, 1000, 1000)
    verify(case)


def verify(case):
    stopped()
    receipt = json.loads((case / "preparation-receipt.json").read_text())
    for relative, expected in receipt["active_hashes"].items():
        assert sha(ROOT / relative) == expected, relative
    assert sha(case / "server.sqlite") == receipt["prepared_db_sha256"]
    assert sha(SOURCE) == SOURCE_SHA and sha(ROOT / "bin/d1-v2-server-world-weapon-pattern-probe") == BINARY_SHA
    request_path = ROOT / "server/visual-probe/equipment-world-weapon-pattern.json"
    assert request_path.read_bytes() == (case / "request.json").read_bytes()
    assert json.loads(request_path.read_text())["deadline_unix_milli"] > int(time.time()*1000)
    assert not (case / "traces").exists()
    print(json.dumps({"prepared": True, "case": str(case), "weapon_pattern": receipt["weapon_pattern"], "runtime_started": False}))


def qualify(case, native):
    receipt = json.loads((case / "preparation-receipt.json").read_text())
    request_path = ROOT / "server/visual-probe/equipment-world-weapon-pattern.json"
    assert request_path.read_bytes() == (case / "request.json").read_bytes()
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
                   if len(line.split(None, 1)) == 2 and line.split(None, 1)[1].startswith("/run/bin/d1-v2-server-world-weapon-pattern-probe serve ")]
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
    assert executable == "/run/bin/d1-v2-server-world-weapon-pattern-probe"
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
    request_path = ROOT / "server/visual-probe/equipment-world-weapon-pattern.json"
    assert request_path.read_bytes() == (case / "request.json").read_bytes()
    for relative, expected in receipt["active_hashes"].items():
        assert sha(ROOT / relative) == expected, relative
    shutil.copy2(request_path, case / "closed-request.json")
    request_path.unlink()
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
    args = parser.parse_args()
    label = args.phase
    case = ROOT / "evidence/cases/eq-world-weapon-pattern-001" / label
    native = "/run/evidence/cases/eq-world-weapon-pattern-001/" + label
    if args.action == "prepare":
        prepare(case, native, args.phase)
    elif args.action == "qualify":
        qualify(case, native)
    else:
        {"verify": verify, "restore": restore}[args.action](case)
