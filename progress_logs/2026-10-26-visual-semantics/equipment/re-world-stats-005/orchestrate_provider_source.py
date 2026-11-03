"""Fail-closed orchestration for the single authorized provider source read."""

import hashlib
import json
from pathlib import Path
import sqlite3
import subprocess
import time

from prepare_read_only_stat_provider import (
    CASE, ROOT, SOURCE, SOURCE_SHA, SERVER_SHA, require_held_item, schema_rows,
)
from prepare_native_channel_trial_002 import sha, table_hashes


CLIENT = "d1-visual-semantics-equipment-20261026-client"
SERVER = "d1-visual-semantics-equipment-20261026-server"
NATIVE = "/run/evidence/cases/eq-world-stat-provider-source-002"
ENVIRONMENT = ["-e", "XDG_CONFIG_HOME=/run/client", "-e", "DISPLAY=:99",
               "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log",
               "-e", "PYTHONPATH=" + NATIVE + "/source:/run/tools"]


def run(arguments, **kwargs):
    return subprocess.run(arguments, capture_output=True, text=True, check=True, **kwargs)


def inspect():
    return {row["Name"].lstrip("/"): row for row in json.loads(
        run(["docker", "inspect", CLIENT, SERVER]).stdout)}


def main():
    states = inspect()
    if states[CLIENT]["State"]["Status"] != "running" or (
            states[SERVER]["State"]["Status"] != "exited"):
        raise RuntimeError("require display-only client and stopped owned server")
    setup = json.loads((CASE / "setup-receipt.json").read_text())
    for relative, expected in setup["activated_hashes"].items():
        if sha(ROOT / relative) != expected:
            raise RuntimeError("activated input changed: " + relative)
    if sha(SOURCE) != SOURCE_SHA or sha(ROOT / "bin/d1-v2-server") != SERVER_SHA:
        raise RuntimeError("immutable source or ordinary serving binary changed")
    if sha(CASE / "server.sqlite") != setup["prepared_db_sha256"]:
        raise RuntimeError("disposable DB changed before launch")
    if (CASE / "traces").exists() or (CASE / "client-stdout.log").exists():
        raise RuntimeError("unique trace/client output already exists")
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    clone = sqlite3.connect("file:" + str(CASE / "server.sqlite") + "?mode=ro", uri=True)
    require_held_item(source)
    require_held_item(clone)
    if table_hashes(source) != table_hashes(clone) or schema_rows(source) != schema_rows(clone):
        raise RuntimeError("pre-game clone/source rows or schema differ")
    source.close()
    clone.close()
    display = json.loads((CASE / "display-preflight-receipt.json").read_text())
    if not display["qualified"] or display["game_launch_attempts"] != 0:
        raise RuntimeError("display gate unavailable")
    # No game is started by these dependency/guard checks.
    tests = run(["docker", "exec", *ENVIRONMENT, CLIENT, "python3", "-m", "unittest",
                 "discover", "-s", NATIVE + "/source", "-p",
                 "test_read_owned_weapon_provider.py", "-v"])
    (CASE / "offline-guard-tests.log").write_text(tests.stdout + tests.stderr)
    status = run(["docker", "exec", *ENVIRONMENT, CLIENT, "python3",
                  "/run/tools/rpcs3ctl.py", "status"])
    (CASE / "pre-game-status.json").write_text(status.stdout)
    parsed = json.loads(status.stdout)
    if parsed.get("processes") or parsed.get("tracked_pid"):
        raise RuntimeError("existing game process at pre-game gate")
    run(["docker", "start", SERVER])
    for _ in range(50):
        current = inspect()
        if current[SERVER]["State"]["Status"] != "running":
            raise RuntimeError("owned ordinary server failed admission")
        process = {
            "exe": run(["docker", "exec", SERVER, "readlink", "/proc/1/exe"]).stdout.strip(),
            "sha256": run(["docker", "exec", SERVER, "sha256sum",
                           "/proc/1/exe"]).stdout.split()[0],
            "argv": run(["docker", "exec", SERVER, "cat",
                         "/proc/1/cmdline"]).stdout.split("\0"),
        }
        if process["sha256"] == SERVER_SHA:
            break
        time.sleep(0.1)
    else:
        raise RuntimeError("ordinary server binary was not established")
    if "-db" not in process["argv"] or (
            process["argv"][process["argv"].index("-db") + 1] != NATIVE + "/server.sqlite"):
        raise RuntimeError("owned server uses another database")
    ips = {}
    for name, wanted in ((SERVER, "172.30.233.10"), (CLIENT, "172.30.233.20")):
        actual = [v["IPAddress"] for v in current[name]["NetworkSettings"]["Networks"].values()]
        if actual != [wanted]:
            raise RuntimeError("isolated native address differs: " + name)
        ips[name] = actual
    record = {"ready_for_single_game_launch": True, "all_prerequisites_checked": True,
              "rows_and_schema_equal": True, "ordinary_server": process,
              "actual_ips": ips, "display": display, "stat_or_inventory_mutation": False,
              "game_launch_attempts": 0}
    with (CASE / "pre-game-orchestration-receipt.json").open("x") as stream:
        stream.write(json.dumps(record, indent=2) + "\n")
    print(json.dumps(record, indent=2))


if __name__ == "__main__":
    main()
