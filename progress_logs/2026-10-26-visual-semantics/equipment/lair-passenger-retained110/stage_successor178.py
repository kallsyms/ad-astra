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
    assert not (ROOT / "staging178.json").exists()
    assert shutil.disk_usage(ROOT).free > 1610612736 + 64 * 1024 * 1024
    source = LIVE / "input/arrived111.sqlite"
    assert sha(source) == "f539ab477a42078086c24fbafb91a358a4d8f1c7c8d6880f73fb123f052f893d"
    old = json.loads(run(["docker", "inspect", "d1-f37-walker111-154-client", "d1-f37-walker111-154-server"]))
    assert all(not x["State"]["Running"] and x["State"]["Pid"] == 0 for x in old)
    assert not json.loads(run(["docker", "network", "inspect", "d1-visual-semantics-environment-reset234"]))[0]["Containers"]
    assert not (LIVE / "f37-closed175").exists()
    (LIVE / "f37").rename(LIVE / "f37-closed175")
    (LIVE / "f37").mkdir(mode=0o700)
    output = ROOT / "server/working178.sqlite"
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
    (ROOT / "evidence/server178/traces").mkdir(parents=True, exist_ok=False)
    for name in ("prepare-client", "start-client", "start-server"):
        text = (LIVE / (name + "154.sh")).read_text()
        if name == "start-server":
            assert text.count("/run/server/working154.sqlite") == 1
            text = text.replace("/run/server/working154.sqlite", "/run/server/working178.sqlite")
            text = text.replace("/run/evidence/server154/", "/run/evidence/server178/")
        (LIVE / (name + "178.sh")).write_text(text.replace("154", "178").replace("/run/bin/server152", "/run/bin/server177"))
    created = []
    for index, (previous, suffix, command) in enumerate(zip(old, ["client", "server"],
            ["/run/prepare-client178.sh", "/run/start-server178.sh"])):
        h = previous["HostConfig"]
        name = "d1-f37-walker111-178-" + suffix
        args = ["docker", "create", "--name", name, "--network", "d1-visual-semantics-environment-reset234",
                "--ip", "172.30.234.20" if index == 0 else "172.30.234.10",
                "--label", "d1.visual.owner=equipment-F37-111-178", "--shm-size", str(h["ShmSize"]),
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
        (ROOT / "evidence/setup" / ("inspect178-" + suffix + ".private.json")).write_text(json.dumps(actual, indent=2) + "\n")
        created.append(dict(name=name, id=cid, image=actual["Image"]))
    wrapper = (ROOT / "guest154.py").read_text().replace("d1-f37-walker111-154-client", "d1-f37-walker111-178-client")
    (ROOT / "guest178.py").write_text(wrapper)
    result = dict(id="F37-actualcold3152-runtime178", containers=created, input_sha256=sha(source),
                  working_sha256=sha(output), all_SQL_rows_equal_frozen_baseline=True,
                  old_failed_DB_and_traces_preserved=True, server_binary_unchanged=False, source="source177.json", server="server177",
                  request_absent=True, root_free=shutil.disk_usage(ROOT).free,
                  state="created_PID0_no_native")
    (ROOT / "staging178.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
