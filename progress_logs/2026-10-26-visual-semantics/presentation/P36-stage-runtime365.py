#!/usr/bin/env python3
"""Clone the explicitly released234 donor into an isolated F5 trial."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/sequence-arguments224-363")
DONOR = ROOT.parents[1] / "equipment/bounty-completion007"
NETWORK = "d1-visual-semantics-environment-reset234"
CLIENT_NAME = "d1-presentation-f5args363-client"
SERVER_NAME = "d1-presentation-f5args363-server"


def inspect(name):
    return json.loads(subprocess.check_output(["docker", "inspect", name]))[0]


def create(name, donor, mounts, ip, command):
    argv = ["docker", "create", "--name", name, "--network", NETWORK, "--ip", ip,
            "--shm-size", str(donor["HostConfig"]["ShmSize"])]
    if donor["HostConfig"].get("DeviceRequests"):
        assert donor["HostConfig"]["DeviceRequests"][0]["Count"] == -1
        argv += ["--gpus", "all"]
    for value in donor["Config"]["Env"]:
        argv += ["--env", value]
    for cap in donor["HostConfig"].get("CapAdd") or []:
        argv += ["--cap-add", cap]
    for value in donor["HostConfig"].get("SecurityOpt") or []:
        argv += ["--security-opt", value]
    for device in donor["HostConfig"].get("Devices") or []:
        argv += ["--device", ":".join([device["PathOnHost"], device["PathInContainer"], device["CgroupPermissions"]])]
    for source, destination, writable in mounts:
        argv += ["--mount", f"type=bind,src={source},dst={destination}" + ("" if writable else ",readonly")]
    argv += ["--entrypoint", "/bin/bash", donor["Config"]["Image"], command]
    completed = subprocess.run(argv, check=True, capture_output=True, text=True)
    return {"name": name, "id": completed.stdout.strip(), "ip": ip}


def main():
    assert not (ROOT / "staged365.json").exists()
    client, server = inspect("d1-equipment-bounty007-client"), inspect("d1-equipment-bounty007-server")
    for state in (client, server, inspect("d1-equipment-bounty007-complete30-server")):
        assert not state["State"]["Running"] and state["State"]["Pid"] == 0
    network = json.loads(subprocess.check_output(["docker", "network", "inspect", NETWORK]))[0]
    assert not network["Containers"]
    caches = [m["Source"] for m in client["Mounts"] if m["RW"] and "cache" in m["Destination"]]
    for cid in subprocess.check_output(["docker", "ps", "-q"], text=True).split():
        active = inspect(cid)
        assert not any(m["RW"] and m["Source"] in caches for m in active["Mounts"])
    assert shutil.disk_usage(ROOT.parent).free > 2 * 1024**3
    db = DONOR / "complete30/server/server.sqlite"
    assert hashlib.sha256(db.read_bytes()).hexdigest() == "f8b2169ac5753a459ae8c2e5c71b8b5038e7601d5cd1abe75652f25fdedfb06c"
    for subdir in ("evidence/setup", "evidence/client", "evidence/server/traces", "server", "bin", "private", "shots"):
        (ROOT / subdir).mkdir(parents=True, exist_ok=True)
    shutil.copytree(DONOR / "client/rpcs3", ROOT / "client/rpcs3", symlinks=True,
                    ignore=shutil.ignore_patterns("cache", "RPCS3.log*", "*.log.gz", "TTY.log", "captures", "screenshots"))
    shutil.copytree(DONOR / "tools", ROOT / "tools", ignore=shutil.ignore_patterns("__pycache__"))
    shutil.copy2(db, ROOT / "server/server.sqlite")
    shutil.copy2(DONOR / "configure_addresses.py", ROOT / "configure_addresses.py")
    (ROOT / "prepare-client365.sh").write_text("""#!/bin/bash
set -euo pipefail
mkdir -p /tmp/runtime-root
chmod 700 /tmp/runtime-root
export XDG_RUNTIME_DIR=/tmp/runtime-root
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/setup/xvfb365.log 2>&1 &
exec sleep infinity
""")
    (ROOT / "start-client365.sh").write_text("""#!/bin/bash
set -euo pipefail
ulimit -s 65536
cd /run
export XDG_RUNTIME_DIR=/tmp/runtime-root
export PULSE_SERVER=unix:/run/f5-audio/native
export PULSE_SINK=d1_f5args
python3 /run/tools/rpcs3ctl.py status
exec python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 \\
 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \\
 --extra-arg=--config --extra-arg=/run/client/rpcs3/config.yml \\
 --wait-pine 30 --log /run/evidence/client/stdout365.log
""")
    (ROOT / "start-server365.sh").write_text("""#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.234.11 172.30.234.12
exec /run/bin/server363 serve -insecure-local-auth -changelog-git-dir '' \\
 -db /run/server/server.sqlite -seed none -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \\
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \\
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -metrics '' \\
 >/run/evidence/server/stdout365.log 2>&1
""")
    mounts = []
    for mount in client["Mounts"]:
        source, destination = mount["Source"], mount["Destination"]
        if destination == "/run":
            source = str(ROOT)
        elif destination == "/run/evidence":
            source = str(ROOT / "evidence")
        elif destination == "/run/tools":
            source = str(ROOT / "tools")
        mounts.append((source, destination, mount["RW"]))
    created = [create(CLIENT_NAME, client, mounts, "172.30.234.20", "/run/prepare-client365.sh")]
    # Binary arrives only after the isolated source/entrypoint checks pass.
    mounts = [(str(ROOT), "/run", True), (str(ROOT / "evidence"), "/run/evidence", True),
              (str(ROOT / "server"), "/run/server", True)]
    mounts += [(m["Source"], m["Destination"], m["RW"]) for m in server["Mounts"] if m["Destination"] == "/run/certs"]
    created.append(create(SERVER_NAME, server, mounts, "172.30.234.10", "/run/start-server365.sh"))
    receipt = {"id": "P36-staged365", "status": "created stopped; no native, input or field action", "root": str(ROOT),
               "containers": created, "donor_profile": str(DONOR / "client/rpcs3"), "donor_db": str(db),
               "db_sha256": hashlib.sha256((ROOT / "server/server.sqlite").read_bytes()).hexdigest(),
               "fixture": "Inherited actual007 completion/claim and level40 XP346000 initialization; no fresh progress edits",
               "cache_paths": caches, "image": client["Config"]["Image"], "originals_preserved": True}
    (ROOT / "staged365.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"containers": created, "available_bytes": shutil.disk_usage(ROOT).free}))


if __name__ == "__main__":
    main()
