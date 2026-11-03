"""Qualify the existing owned Go child when Docker init occupies PID 1."""

import json
import os
from pathlib import Path
import sqlite3
import subprocess

from prepare_attack_lair_trial_002 import CASE, ROOT, SOURCE, SOURCE_SHA, SERVER_SHA, require_held_item
CASE = CASE / "phase-A"
from prepare_native_channel_trial_002 import sha


SERVER = "d1-visual-semantics-equipment-20261026-server"
CLIENT = "d1-visual-semantics-equipment-20261026-client"
NATIVE = "/run/evidence/cases/eq-world-attack-native-001/lair-baseline-002/phase-A"


def run(arguments):
    return subprocess.run(arguments, capture_output=True, text=True, check=True).stdout


def main():
    states = {row["Name"].lstrip("/"): row for row in json.loads(
        run(["docker", "inspect", SERVER, CLIENT]))}
    for name, ip in ((SERVER, "172.30.233.10"), (CLIENT, "172.30.233.20")):
        if states[name]["State"]["Status"] != "running":
            raise RuntimeError("owned display/server is not running")
        if [v["IPAddress"] for v in states[name]["NetworkSettings"]["Networks"].values()] != [ip]:
            raise RuntimeError("isolated native address differs")
    setup = json.loads((CASE.parent / "active-inputs.json").read_text())
    for relative, expected in setup["activated_hashes"].items():
        if sha(ROOT / relative) != expected:
            raise RuntimeError("activated trial input changed")
    if sha(SOURCE) != SOURCE_SHA or sha(ROOT / "bin/d1-v2-server-attack-shanks-probe") != SERVER_SHA:
        raise RuntimeError("immutable source or binary changed")
    rows = run(["docker", "top", SERVER, "-eo", "pid,args"]).splitlines()[1:]
    matches = [line.split(None, 1) for line in rows
               if len(line.split(None, 1)) == 2
               and line.split(None, 1)[1].startswith("/run/bin/d1-v2-server-attack-shanks-probe serve ")]
    if len(matches) != 1:
        raise RuntimeError("require one exact owned serving process")
    host_pid = int(matches[0][0])
    status = Path(f"/proc/{host_pid}/status").read_text()
    namespace_ids = next(line.split()[1:] for line in status.splitlines()
                         if line.startswith("NSpid:"))
    native_pid = int(namespace_ids[-1])
    init_pid = states[SERVER]["State"]["Pid"]
    if os.readlink(f"/proc/{host_pid}/ns/pid") != os.readlink(f"/proc/{init_pid}/ns/pid"):
        raise RuntimeError("server process belongs to another PID namespace")
    native = f"/proc/{native_pid}"
    process = {
        "host_pid": host_pid, "container_pid": native_pid,
        "container_init_pid": init_pid,
        "exe": run(["docker", "exec", SERVER, "readlink", native + "/exe"]).strip(),
        "sha256": run(["docker", "exec", SERVER, "sha256sum", native + "/exe"]).split()[0],
        "argv": run(["docker", "exec", SERVER, "cat", native + "/cmdline"]).split("\0"),
    }
    if process["exe"] != "/run/bin/d1-v2-server-attack-shanks-probe" or process["sha256"] != SERVER_SHA:
        raise RuntimeError("actual owned Go executable differs")
    for flag, expected in (("-db", NATIVE + "/server.sqlite"),
                           ("-trace-dir", NATIVE + "/traces")):
        if flag not in process["argv"] or process["argv"][process["argv"].index(flag) + 1] != expected:
            raise RuntimeError("actual owned Go arguments differ: " + flag)
    connection = sqlite3.connect("file:" + str(CASE / "server.sqlite") + "?mode=ro", uri=True)
    require_held_item(connection)
    connection.close()
    client_status = json.loads(run(["docker", "exec", "-e", "XDG_CONFIG_HOME=/run/client",
                                   CLIENT, "python3", "/run/tools/rpcs3ctl.py", "status"]))
    if client_status.get("processes") or client_status.get("tracked_pid"):
        raise RuntimeError("dependent game launch gate found an existing emulator")
    record = {"ready_for_single_game_launch": True, "all_prerequisites_checked": True,
              "private_server": process, "display_receipt": "display-preflight-receipt.json",
              "offline_guard_tests": "offline-guard-tests.log", "initial_refusal_preserved": True,
              "held_item_and_character_unchanged": True, "stored_item_talent_mutation": False,
              "projected_primary_stat11": 5,
              "game_launch_attempts": 0}
    with (CASE / "pre-game-orchestration-receipt.json").open("x") as stream:
        stream.write(json.dumps(record, indent=2) + "\n")
    print(json.dumps(record, indent=2))


if __name__ == "__main__":
    main()
