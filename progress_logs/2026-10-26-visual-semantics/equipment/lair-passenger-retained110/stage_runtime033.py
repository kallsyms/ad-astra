#!/usr/bin/env python3
"""Clone the released row3 recipe; gameplay state comes only from earned013."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/lair-passenger111")
LIVE = Path("/run/user/1000/d1-f37-walker111-234")
DONOR = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/source-submission1327")
DONOR_RAM = Path("/run/user/1000/d1-source-submission1327-234")
NETWORK = "d1-visual-semantics-environment-reset234"
CLIENT, SERVER = "d1-f37-walker111-client", "d1-f37-walker111-server"
FLOOR = 1610612736
INPUT_SHA = "75448edc99a345ad0ce657e56c8f670afc83e06d6cda51973ca09542525fa278"
SERVER_SHA = "32477ba8cb211e097096a5a42b9578b4160de3f79cdcdeb313e130e81e799d25"


def run(argv):
    return subprocess.check_output(argv, text=True)


def sha(path):
    with Path(path).open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def manifest(root):
    return [dict(path=str(p.relative_to(root)), bytes=p.stat().st_size, sha256=sha(p))
            for p in sorted(root.rglob("*")) if p.is_file() and not p.is_symlink()]


def main():
    assert not (ROOT / "staging033.json").exists()
    assert not (ROOT / "server/working.sqlite").exists()
    assert (LIVE / "lifetime-sentinel.json").is_file()
    assert sha(LIVE / "bin/server029") == SERVER_SHA
    assert sha(LIVE / "input/pristine.sqlite") == INPUT_SHA
    assert shutil.disk_usage(ROOT.parent).free >= FLOOR + 64 * 1024 * 1024
    old = json.loads(run(["docker", "inspect", "d1-source-submission1327-client",
                          "d1-source-submission1327-server"]))
    assert all(not row["State"]["Running"] and row["State"]["Pid"] == 0 for row in old)
    assert not json.loads(run(["docker", "network", "inspect", NETWORK]))[0]["Containers"]
    for name in ["server", "evidence/setup", "evidence/server/traces", "evidence/client"]:
        (ROOT / name).mkdir(parents=True, exist_ok=True)
    for name in ["client", "nvidia-glcache", "evidence-client001", "f37", "window"]:
        (LIVE / name).mkdir(exist_ok=True)
    profile = LIVE / "client/rpcs3"
    if not profile.exists():
        shutil.copytree(DONOR_RAM / "client/rpcs3", profile, symlinks=True,
                        ignore=shutil.ignore_patterns("cache", "dev_flash", "dev_hdd0", "dev_hdd1",
                                                     "RPCS3.log*", "RPCS3.buf", "TTY.log*"))
    profile_equal = all(sha(profile / n) == sha(DONOR_RAM / "client/rpcs3" / n)
                        for n in ["config.yml", "rpcn.yml", "uuid", "GuiConfigs/persistent_settings.dat"])
    assert profile_equal
    source_tools = next(Path(m["Source"]) for m in old[0]["Mounts"] if m["Destination"] == "/run/tools")
    if not (LIVE / "tools").exists():
        shutil.copytree(source_tools, LIVE / "tools", symlinks=True,
                        ignore=shutil.ignore_patterns("__pycache__", ".d1", ".git"))
    if not (LIVE / "audio-prefix").exists():
        shutil.copytree(DONOR_RAM / "audio-prefix", LIVE / "audio-prefix", symlinks=True)
    # This successful95d8 recipe obtains its ICD through NVIDIA DeviceRequests;
    # unlike older recipes it has no manually staged nvidia_icd.json.
    for name in ["configure_addresses.py", "runtime-environment1327.json"]:
        shutil.copyfile(DONOR_RAM / name, LIVE / name)
    env = json.loads((LIVE / "runtime-environment1327.json").read_text())
    env["PYTHONPATH"] = "/run/private:/run/tools"
    (LIVE / "runtime-environment033.json").write_text(json.dumps(env, indent=2) + "\n")
    # Private donor auth metadata only; every gameplay table/cell stays equal.
    donor_binding = json.loads((DONOR / "server/bindings.json").read_text())["172.30.234.20"]
    with sqlite3.connect((DONOR / "server/server.sqlite").as_uri() + "?mode=ro", uri=True) as donor:
        online_name = donor.execute("SELECT display_name FROM accounts WHERE id=?", (donor_binding,)).fetchone()[0]
        identity_columns = [r[1] for r in donor.execute("PRAGMA table_info(rpcn_identities)")]
        identities = donor.execute("SELECT * FROM rpcn_identities WHERE account_id=?", (donor_binding,)).fetchall()
    original = sqlite3.connect((LIVE / "input/pristine.sqlite").as_uri() + "?mode=ro", uri=True)
    working = sqlite3.connect(ROOT / "server/working.sqlite")
    try:
        original.backup(working)
        working.execute("UPDATE accounts SET display_name=? WHERE id='local-account'", (online_name,))
        assert [r[1] for r in working.execute("PRAGMA table_info(rpcn_identities)")] == identity_columns
        if identities:
            working.execute("DELETE FROM rpcn_identities WHERE account_id='local-account'")
            account_index = identity_columns.index("account_id")
            for row in identities:
                values = list(row)
                values[account_index] = "local-account"
                working.execute("INSERT INTO rpcn_identities VALUES (" + ",".join("?" for _ in values) + ")", values)
        working.commit()
        assert working.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
        assert not working.execute("PRAGMA foreign_key_check").fetchall()
        for table, in original.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'"):
            if table == "rpcn_identities":
                continue
            columns = [r[1] for r in original.execute('PRAGMA table_info("' + table + '")')]
            columns = [c for c in columns if table != "accounts" or c != "display_name"]
            sql = "SELECT " + ",".join('"' + c + '"' for c in columns) + ' FROM "' + table + '"'
            assert sorted(original.execute(sql).fetchall(), key=repr) == sorted(working.execute(sql).fetchall(), key=repr), table
    finally:
        working.close()
        original.close()
    (ROOT / "server/bindings.json").write_text(json.dumps({"172.30.234.20": "local-account"}) + "\n")
    os.chmod(ROOT / "server/bindings.json", 0o600)
    prepare = (DONOR_RAM / "prepare-client1327.sh").read_text().replace("1327", "033")
    (LIVE / "prepare-client033.sh").write_text(prepare)
    (LIVE / "start-client033.sh").write_text((DONOR_RAM / "start-client1327.sh").read_text().replace("1327", "033"))
    serve = (DONOR_RAM / "start-server1327.sh").read_text().replace("server793", "server029").replace(
        "/run/server/server.sqlite", "/run/server/working.sqlite").replace("1327", "033")
    serve = serve.replace("export TMPDIR=/tmp SQLITE_TMPDIR=/tmp", "export TMPDIR=/tmp SQLITE_TMPDIR=/tmp D1_F37_WALKER_FIXTURE=earned-AC-111")
    (LIVE / "start-server033.sh").write_text(serve)
    remaps = {str(DONOR_RAM): str(LIVE), str(DONOR / "evidence"): str(ROOT / "evidence"),
              str(DONOR / "server"): str(ROOT / "server"), str(DONOR_RAM / "audio-prefix"): str(LIVE / "audio-prefix"),
              str(source_tools): str(LIVE / "tools"), str(DONOR_RAM / "evidence-client001"): str(LIVE / "evidence-client001"),
              "/home/nickgregory/d1-visual-semantics-20261026/actors/f4-immediate001/client/rpcs3/dev_hdd1": str(LIVE / "bootstrap")}
    created = []
    for index, (previous, name, ip, script) in enumerate(zip(old, [CLIENT, SERVER],
        ["172.30.234.20", "172.30.234.10"], ["/run/prepare-client033.sh", "/run/start-server033.sh"])):
        h = previous["HostConfig"]
        args = ["docker", "create", "--name", name, "--network", NETWORK, "--ip", ip,
                "--label", "d1.visual.owner=equipment-F37-111", "--label", "d1.visual.root=" + str(ROOT),
                "--shm-size", str(h["ShmSize"]), "--cpus", "8" if index == 0 else "2"]
        for cap in h.get("CapAdd") or []:
            args += ["--cap-add", cap]
        for option in h.get("SecurityOpt") or []:
            args += ["--security-opt", option]
        for value in previous["Config"]["Env"]:
            if not value.startswith("D1_"):
                args += ["--env", value]
        if index == 0:
            assert h["DeviceRequests"]
            args += ["--gpus", "all"]
            for device in h.get("Devices") or []:
                args += ["--device", device["PathOnHost"] + ":" + device["PathInContainer"] + ":" + device["CgroupPermissions"]]
        for mount in previous["Mounts"]:
            source = remaps.get(mount["Source"], mount["Source"])
            assert not source.startswith(str(DONOR_RAM)) and not source.startswith(str(DONOR))
            args += ["--mount", "type=bind,src=" + source + ",dst=" + mount["Destination"] + ("" if mount["RW"] else ",readonly")]
        if index == 0:
            args += ["--mount", "type=bind,src=" + str(LIVE / "nvidia-glcache") + ",dst=/root/.cache/nvidia"]
        args += ["--entrypoint", "bash", previous["Image"], script]
        cid = run(args).strip()
        inspected = json.loads(run(["docker", "inspect", cid]))[0]
        assert not inspected["State"]["Running"] and inspected["State"]["Pid"] == 0
        (ROOT / "evidence/setup" / ("inspect-" + str(index) + ".private.json")).write_text(json.dumps(inspected, indent=2) + "\n")
        created.append(dict(name=name, id=cid, image=inspected["Image"], ip=ip))
    wrapper = (DONOR / "guest1328.py").read_text().replace(str(DONOR_RAM), str(LIVE)).replace(str(DONOR), str(ROOT))
    wrapper = wrapper.replace("d1-source-submission1327-client", CLIENT).replace("runtime-environment1327.json", "runtime-environment033.json")
    (ROOT / "guest033.py").write_text(wrapper)
    receipt = dict(id="F37-own-runtime-staged033", containers=created, ROOT=str(ROOT), LIVE=str(LIVE),
                   held_exec_session=5929, sentinel_survived_independent_login=True,
                   profile_metadata_equal=profile_equal, profile=manifest(profile),
                   auth_only_adjustments=dict(display_name=True, provider_rows=len(identities)),
                   all_gameplay_tables_cells_held=True, input_sha256=INPUT_SHA,
                   working_DB_sha256=sha(ROOT / "server/working.sqlite"), server_sha256=SERVER_SHA,
                   tools=manifest(LIVE / "tools"), bootstrap=manifest(LIVE / "bootstrap"),
                   root_free=shutil.disk_usage(ROOT).free, RAM_free=shutil.disk_usage(LIVE).free,
                   state="created_PID0_no_native_started")
    assert receipt["root_free"] >= FLOOR
    (ROOT / "staging033.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({k: receipt[k] for k in ("id", "containers", "root_free", "RAM_free", "state")}))


if __name__ == "__main__":
    main()
