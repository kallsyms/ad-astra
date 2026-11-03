"""Read-only binding checks before the single owned grenade game launch."""

import json
import os
from pathlib import Path
import sqlite3
import subprocess

from prepare_grenade_trial import ROOT, CASE, NATIVE, SOURCE, SOURCE_SHA, BINARY, BINARY_SHA, sha


SERVER = "d1-visual-semantics-equipment-20261026-server"
CLIENT = "d1-visual-semantics-equipment-20261026-client"


def run(arguments):
    return subprocess.run(arguments, capture_output=True, text=True, check=True).stdout


def main():
    states = {row["Name"].lstrip("/"): row for row in json.loads(run(["docker", "inspect", SERVER, CLIENT]))}
    for name, address in ((SERVER, "172.30.233.10"), (CLIENT, "172.30.233.20")):
        state = states[name]
        assert state["State"]["Status"] == "running", name
        assert [network["IPAddress"] for network in state["NetworkSettings"]["Networks"].values()] == [address]
    preparation = json.loads((CASE / "preparation-receipt.json").read_text())
    for relative, expected in preparation["active_hashes"].items():
        assert sha(ROOT / relative) == expected, relative
    assert sha(SOURCE) == SOURCE_SHA
    assert sha(BINARY) == BINARY_SHA
    rows = run(["docker", "top", SERVER, "-eo", "pid,args"]).splitlines()[1:]
    matches = [line.split(None, 1) for line in rows if len(line.split(None, 1)) == 2
               and line.split(None, 1)[1].startswith("/run/bin/d1-v2-server-grenade-probe serve ")]
    assert len(matches) == 1, matches
    host_pid = int(matches[0][0])
    native_pid = int(next(line.split()[-1] for line in Path(f"/proc/{host_pid}/status").read_text().splitlines()
                          if line.startswith("NSpid:")))
    init_pid = states[SERVER]["State"]["Pid"]
    assert os.readlink(f"/proc/{host_pid}/ns/pid") == os.readlink(f"/proc/{init_pid}/ns/pid")
    native = f"/proc/{native_pid}"
    process = {
        "host_pid": host_pid, "container_pid": native_pid,
        "exe": run(["docker", "exec", SERVER, "readlink", native + "/exe"]).strip(),
        "sha256": run(["docker", "exec", SERVER, "sha256sum", native + "/exe"]).split()[0],
        "argv": run(["docker", "exec", SERVER, "cat", native + "/cmdline"]).split("\0"),
    }
    assert process["exe"] == "/run/bin/d1-v2-server-grenade-probe"
    assert process["sha256"] == BINARY_SHA
    for flag, expected in (("-db", NATIVE + "/server.sqlite"), ("-trace-dir", NATIVE + "/traces")):
        assert process["argv"][process["argv"].index(flag) + 1] == expected, flag
    connection = sqlite3.connect("file:" + str(CASE / "server.sqlite") + "?mode=ro", uri=True)
    actual = json.loads(connection.execute("SELECT state_json FROM item_talent_state WHERE item_id=?",
                                          ("60000019d42416a9",)).fetchone()[0])
    assert actual == json.loads((CASE / "prepared-talents.json").read_text())
    connection.close()
    status = json.loads(run(["docker", "exec", "-e", "XDG_CONFIG_HOME=/run/client", CLIENT,
                             "python3", "/run/tools/rpcs3ctl.py", "status"]))
    assert not status.get("processes") and not status.get("tracked_pid"), status
    record = {"ready_for_single_game_launch": True, "private_server": process,
              "display_receipt": "display-preflight-receipt.json", "talents_match_preparation": True,
              "game_launch_attempts": 0, "no_gameplay_or_probe_publication": True}
    with (CASE / "pre-game-orchestration-receipt.json").open("x") as stream:
        stream.write(json.dumps(record, indent=2) + "\n")
    print(json.dumps(record, indent=2))


if __name__ == "__main__":
    main()
