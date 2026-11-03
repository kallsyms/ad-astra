#!/usr/bin/env python3
"""Stage one stopped, isolated normal-server successor from closed006 donors."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/bounty-completion007")
DONOR = ROOT.parent / "bounty-rank006"
NETWORK = "d1-visual-semantics-environment-reset234"


def inspect(name):
    return json.loads(subprocess.check_output(["docker", "inspect", name]))[0]


def create(name, donor, mounts, ip, command):
    argv = ["docker", "create", "--name", name, "--network", NETWORK, "--ip", ip,
            "--shm-size", str(donor["HostConfig"]["ShmSize"])]
    requests = donor["HostConfig"].get("DeviceRequests") or []
    if requests:
        assert len(requests) == 1 and requests[0]["Count"] == -1
        assert requests[0]["Capabilities"] == [["gpu"]]
        argv += ["--gpus", "all"]
    for env in donor["Config"]["Env"]:
        argv += ["--env", env]
    for cap in donor["HostConfig"].get("CapAdd") or []:
        argv += ["--cap-add", cap]
    for option in donor["HostConfig"].get("SecurityOpt") or []:
        argv += ["--security-opt", option]
    for device in donor["HostConfig"].get("Devices") or []:
        argv += ["--device", ":".join([device["PathOnHost"], device["PathInContainer"], device["CgroupPermissions"]])]
    for source, destination, rw in mounts:
        argv += ["--mount", f"type=bind,src={source},dst={destination}" + ("" if rw else ",readonly")]
    argv += ["--entrypoint", "/bin/bash", donor["Config"]["Image"], command]
    result = subprocess.run(argv, check=True, capture_output=True, text=True)
    return {"name": name, "id": result.stdout.strip(), "ip": ip}


client = inspect("d1-equipment-bounty006-client")
server = inspect("d1-equipment-bounty006-b-server")
for donor in [client, server]:
    assert not donor["State"]["Running"] and donor["State"]["Pid"] == 0
assert not (ROOT / "staged007.json").exists(), "Refuse duplicate staging"
network = json.loads(subprocess.check_output(["docker", "network", "inspect", NETWORK]))[0]
assert not network["Containers"], "Namespace234 must have no active container"
assert hashlib.sha256((DONOR / "bin/server006").read_bytes()).hexdigest() == \
    "a2368af0c9b5839ccb623a119e41ce1b21f0bec82b938036497f4a67d92e2130"
assert shutil.disk_usage(ROOT).free > 2 * 1024**3

shutil.copytree(DONOR / "client/rpcs3", ROOT / "client/rpcs3", symlinks=True,
                ignore=shutil.ignore_patterns("cache", "RPCS3.log*", "*.log.gz", "TTY.log", "captures", "screenshots"))
shutil.copytree(DONOR / "tools", ROOT / "tools", ignore=shutil.ignore_patterns("__pycache__"))
(ROOT / "evidence/setup").mkdir(parents=True)
(ROOT / "evidence/client").mkdir(parents=True)
(ROOT / "evidence/server/traces").mkdir(parents=True)
(ROOT / "server").mkdir()
(ROOT / "shots").mkdir()
shutil.copy2(ROOT / "input/incomplete29.sqlite", ROOT / "server/server.sqlite")
shutil.copy2(DONOR / "B/configure_addresses.py", ROOT / "configure_addresses.py")
(ROOT / "prepare-client007.sh").write_text("""#!/bin/bash
set -euo pipefail
mkdir -p /tmp/runtime-root
chmod 700 /tmp/runtime-root
export XDG_RUNTIME_DIR=/tmp/runtime-root
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/setup/xvfb007.log 2>&1 &
exec sleep infinity
""")
(ROOT / "start-client007.sh").write_text("""#!/bin/bash
set -euo pipefail
ulimit -s 65536
cd /run
python3 /run/tools/rpcs3ctl.py status
exec python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 \\
 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \\
 --extra-arg=--config --extra-arg=/run/client/rpcs3/config.yml \\
 --wait-pine 30 --log /run/evidence/client/stdout007.log
""")
(ROOT / "start-server007.sh").write_text("""#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.234.11 172.30.234.12
exec /run/bin/server006 serve -insecure-local-auth -changelog-git-dir '' \\
 -db /run/server/server.sqlite -seed none -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \\
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \\
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -metrics '' \\
 >/run/evidence/server/stdout007.log 2>&1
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
created = [create("d1-equipment-bounty007-client", client, mounts, "172.30.234.20", "/run/prepare-client007.sh")]
mounts = [(str(ROOT), "/run", True), (str(ROOT / "evidence"), "/run/evidence", True),
          (str(ROOT / "server"), "/run/server", True), (str(DONOR / "bin/server006"), "/run/bin/server006", False)]
mounts += [(mount["Source"], mount["Destination"], mount["RW"]) for mount in server["Mounts"]
           if mount["Destination"] == "/run/certs"]
created.append(create("d1-equipment-bounty007-server", server, mounts, "172.30.234.10", "/run/start-server007.sh"))
receipt = {"status": "created_stopped_no_native_boot", "containers": created,
           "profile_source": str(DONOR / "client/rpcs3"), "binary_source": str(DONOR / "bin/server006"),
           "initial_db_sha256": hashlib.sha256((ROOT / "server/server.sqlite").read_bytes()).hexdigest(),
           "fixture": "Closed006B acquisition retained; typed level40 XP346000; disclosed Invincible29/30 counter.",
           "source": "Pure production plain006 binary; no private serving hook. No current-tree whole-server claim.",
           "cache_paths": [mount["Source"] for mount in client["Mounts"] if "cache" in mount["Destination"]],
           "original_profile_and_db_held": True}
(ROOT / "staged007.json").write_text(json.dumps(receipt, indent=2) + "\n")
print(json.dumps({"containers": created, "available_bytes": shutil.disk_usage(ROOT).free}))
