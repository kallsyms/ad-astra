"""Stage the approved isolated Alert002 runtime on a7950x; do not boot RPCS3."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess
import time

import yaml

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-squad-alert002")
OLD = ROOT.parent / "equipment/account-offers009"
FIXTURE = ROOT.parent / "presentation/nvidia-f39-gating004/server/fixture-B007.sqlite"
CLIENT = "d1-identity-squad-alert002-client"
SERVER = "d1-identity-squad-alert002-server"
NETWORK = "d1-visual-semantics-environment-reset234"


def run(argv):
    return subprocess.check_output(argv).decode().strip()


def inspect(name):
    return json.loads(run(["docker", "inspect", name]))[0]


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def stopped(spec):
    assert spec["State"]["Status"] == "exited" and spec["State"]["Pid"] == 0


def native_writers():
    found = []
    for proc in Path("/proc").iterdir():
        if not proc.name.isdigit():
            continue
        try:
            if (proc / "comm").read_text().strip() == "rpcs3":
                state = (proc / "stat").read_text().rsplit(")", 1)[1].split()[0]
                if state != "Z":
                    found.append(int(proc.name))
        except (FileNotFoundError, PermissionError, ProcessLookupError):
            continue
    return found


def main():
    old_client = inspect("d1-equipment-offers009-client")
    old_server = inspect("d1-equipment-offers009-server")
    stopped(old_client)
    stopped(old_server)
    assert not native_writers(), "a live cache writer exists"
    assert not json.loads(run(["docker", "network", "inspect", NETWORK]))[0]["Containers"]
    for name in (CLIENT, SERVER):
        assert subprocess.run(["docker", "inspect", name], capture_output=True).returncode != 0
    assert ROOT.exists() and not (ROOT / "stage003.json").exists()
    for relative in ("client/rpcs3", "server", "evidence/setup", "evidence/client", "evidence/server", "evidence/observation", "local-tools/actors/objective-attachment001", "local-tools/actors/squad-alert-contemporaneous002"):
        (ROOT / relative).mkdir(parents=True, exist_ok=True)
    profile = ROOT / "client/rpcs3"
    for relative in ("config.yml", "rpcn.yml", "input_configs/global/Default.yml", "GuiConfigs/CurrentSettings.ini"):
        source = OLD / "client/rpcs3" / relative
        if source.exists():
            target = profile / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(source, target)
    npid = yaml.safe_load((profile / "rpcn.yml").read_text())["NPID"]
    assert isinstance(npid, str) and 3 <= len(npid) <= 16
    source_sha = sha(FIXTURE)
    source = sqlite3.connect(f"file:{FIXTURE}?mode=ro", uri=True)
    db_path = ROOT / "server/server.sqlite"
    assert not db_path.exists()
    database = sqlite3.connect(db_path)
    source.backup(database)
    source.close()
    assert sha(FIXTURE) == source_sha
    accounts = database.execute("SELECT id,selected_character_id FROM accounts").fetchall()
    assert len(accounts) == 1
    character = database.execute("SELECT level,light,runtime_key_hex FROM characters WHERE id=?", (accounts[0][1],)).fetchone()
    assert character[:2] == (40, 300)
    database.execute("UPDATE accounts SET display_name=? WHERE id=?", (npid, accounts[0][0]))
    database.commit()
    assert database.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
    database.execute("PRAGMA wal_checkpoint(TRUNCATE)")
    database.close()
    shutil.copy2(OLD / "configure_addresses.py", ROOT / "configure_addresses.py")
    (ROOT / "prepare-client003.sh").write_text("""#!/bin/bash
set -euo pipefail
mkdir -p /tmp/runtime-root
chmod 700 /tmp/runtime-root
export XDG_RUNTIME_DIR=/tmp/runtime-root
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/setup/xvfb003.log 2>&1 &
exec sleep infinity
""")
    (ROOT / "start-client003.sh").write_text("""#!/bin/bash
set -euo pipefail
cd /run
python3 /run/tools/rpcs3ctl.py status
python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 \\
 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \\
 --wait-pine 30 --log /run/evidence/client/stdout003.log
""")
    (ROOT / "start-server003.sh").write_text("""#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.234.11 172.30.234.12
exec /run/bin/server003 serve -insecure-local-auth -changelog-git-dir '' \\
 -db /run/server/server.sqlite -seed none -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \\
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \\
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -metrics '' \\
 >/run/evidence/server/stdout003.log 2>&1
""")
    client_argv = ["docker", "create", "--entrypoint", "/bin/bash", "--name", CLIENT, "--network", NETWORK,
                   "--ip", "172.30.234.20", "--gpus", "all", "--ipc", "private",
                   "--shm-size", "2g", "--cap-add", "SYS_PTRACE", "--security-opt", "seccomp=unconfined"]
    for setting in old_client["Config"]["Env"]:
        client_argv.extend(["-e", setting])
    for device in old_client["HostConfig"]["Devices"]:
        assert Path(device["PathOnHost"]).is_char_device()
        client_argv.extend(["--device", device["PathOnHost"] + ":" + device["PathInContainer"] + ":" + device["CgroupPermissions"]])
    mounts = []
    for mount in old_client["Mounts"]:
        target = mount["Destination"]
        source = str(ROOT if target == "/run" else ROOT / "evidence" if target == "/run/evidence" else mount["Source"])
        if target in ("/run", "/run/evidence"):
            writable = True
        else:
            writable = mount["RW"]
        client_argv.extend(["-v", source + ":" + target + (":rw" if writable else ":ro")])
        mounts.append(dict(source=source, target=target, writable=writable))
    client_argv.extend([old_client["Image"], "/run/prepare-client003.sh"])
    server_argv = ["docker", "create", "--entrypoint", "/bin/bash", "--name", SERVER, "--network", NETWORK, "--ip", "172.30.234.10"]
    for capability in old_server["HostConfig"].get("CapAdd") or []:
        server_argv.extend(["--cap-add", capability])
    for mount in old_server["Mounts"]:
        target = mount["Destination"]
        source = str(ROOT if target == "/run" else ROOT / "server" if target == "/run/server" else ROOT / "evidence" if target == "/run/evidence" else mount["Source"])
        server_argv.extend(["-v", source + ":" + target + (":rw" if mount["RW"] else ":ro")])
    server_argv.extend([old_server["Image"], "/run/start-server003.sh"])
    assert not native_writers()
    stopped(inspect(old_client["Id"]))
    stopped(inspect(old_server["Id"]))
    client_id, server_id = run(client_argv), run(server_argv)
    result = dict(created_unix=time.time(), client=CLIENT, client_id=client_id,
                  server=SERVER, server_id=server_id, namespace=234, RPCN_row=3,
                  source_fixture=str(FIXTURE), source_fixture_sha256=source_sha,
                  prepared_DB_sha256=sha(db_path), level=40, light=300,
                  character_key=character[2], single_account=True,
                  only_intended_fixture_change="private own account display_name alignment",
                  profile_inputs={name: sha(profile / name) for name in ("config.yml", "input_configs/global/Default.yml")},
                  RPCN="private own row3 profile copied; no credential content exported",
                  client_image=old_client["Image"], server_image=old_server["Image"],
                  mounts=mounts, native_booted=False, server_started=False)
    (ROOT / "stage003.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(staged=True, client=CLIENT, server=SERVER, native_booted=False)))


if __name__ == "__main__":
    main()
