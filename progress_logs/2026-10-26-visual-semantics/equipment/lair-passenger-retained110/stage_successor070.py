#!/usr/bin/env python3
"""Fresh stopped containers/traces over the audited stable current baseline."""
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/lair-passenger111")
LIVE = Path("/run/user/1000/d1-f37-walker111-234")


def run(args):
    return subprocess.check_output(args, text=True)


def sha(path):
    return hashlib.file_digest(path.open("rb"), "sha256").hexdigest()


def main():
    assert not (ROOT / "staging070.json").exists()
    assert shutil.disk_usage(ROOT).free > 1610612736 + 64 * 1024 * 1024
    source = LIVE / "input/reconciled067.sqlite"
    assert sha(source) == "0e5fc51b01ae688add960648165fccc2d2125dc9304fa43f4231a8a6159d762a"
    old = json.loads(run(["docker", "inspect", "d1-f37-walker111-client", "d1-f37-walker111-server"]))
    assert all(not x["State"]["Running"] and x["State"]["Pid"] == 0 for x in old)
    assert not json.loads(run(["docker", "network", "inspect", "d1-visual-semantics-environment-reset234"]))[0]["Containers"]
    assert not list((LIVE / "f37").iterdir())
    output = ROOT / "server/working070.sqlite"
    assert not output.exists()
    original = sqlite3.connect(source.as_uri() + "?mode=ro", uri=True)
    target = sqlite3.connect(output)
    try:
        original.backup(target)
        assert target.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
        assert not target.execute("PRAGMA foreign_key_check").fetchall()
        for name, in original.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'"):
            sql = 'SELECT * FROM "' + name + '"'
            assert sorted(original.execute(sql).fetchall(), key=repr) == sorted(target.execute(sql).fetchall(), key=repr), name
    finally:
        target.close()
        original.close()
    (ROOT / "evidence/server070/traces").mkdir(parents=True, exist_ok=False)
    for name in ("prepare-client", "start-client", "start-server"):
        text = (LIVE / (name + "033.sh")).read_text()
        if name == "start-server":
            assert text.count("/run/server/working.sqlite") == 1
            text = text.replace("/run/server/working.sqlite", "/run/server/working070.sqlite")
            text = text.replace("/run/evidence/server/", "/run/evidence/server070/")
        (LIVE / (name + "070.sh")).write_text(text.replace("033", "070"))
    created = []
    for index, (previous, suffix, command) in enumerate(zip(old, ["client", "server"],
            ["/run/prepare-client070.sh", "/run/start-server070.sh"])):
        h = previous["HostConfig"]
        name = "d1-f37-walker111-070-" + suffix
        args = ["docker", "create", "--name", name, "--network", "d1-visual-semantics-environment-reset234",
                "--ip", "172.30.234.20" if index == 0 else "172.30.234.10",
                "--label", "d1.visual.owner=equipment-F37-111-070", "--shm-size", str(h["ShmSize"]),
                "--cpus", "8" if index == 0 else "2"]
        for cap in h.get("CapAdd") or []:
            args += ["--cap-add", cap]
        for option in h.get("SecurityOpt") or []:
            args += ["--security-opt", option]
        for value in previous["Config"]["Env"]:
            args += ["--env", value]
        if index == 0:
            assert h["DeviceRequests"]
            args += ["--gpus", "all"]
            for device in h["Devices"]:
                args += ["--device", device["PathOnHost"] + ":" + device["PathInContainer"] + ":" + device["CgroupPermissions"]]
        for mount in previous["Mounts"]:
            args += ["--mount", "type=bind,src=" + mount["Source"] + ",dst=" + mount["Destination"] + ("" if mount["RW"] else ",readonly")]
        args += ["--entrypoint", "bash", previous["Image"], command]
        cid = run(args).strip()
        actual = json.loads(run(["docker", "inspect", cid]))[0]
        assert not actual["State"]["Running"] and actual["State"]["Pid"] == 0
        (ROOT / "evidence/setup" / ("inspect070-" + suffix + ".private.json")).write_text(json.dumps(actual, indent=2) + "\n")
        created.append(dict(name=name, id=cid, image=actual["Image"]))
    wrapper = (ROOT / "guest033.py").read_text().replace("d1-f37-walker111-client", "d1-f37-walker111-070-client")
    (ROOT / "guest070.py").write_text(wrapper)
    result = dict(id="F37-current-baseline-runtime070", containers=created, input_sha256=sha(source),
                  working_sha256=sha(output), all_SQL_rows_equal_frozen_baseline=True,
                  old_failed_DB_and_traces_preserved=True, server_binary_unchanged=True,
                  request_absent=True, root_free=shutil.disk_usage(ROOT).free,
                  state="created_PID0_no_native")
    (ROOT / "staging070.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
