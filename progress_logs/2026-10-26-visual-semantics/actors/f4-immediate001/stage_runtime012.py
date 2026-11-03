"""Create stopped actor116 containers from the explicitly released row3 donor."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import time

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/f4-immediate001")
DONOR = ROOT.parents[1] / "presentation/marker255-caption742"
NETWORK = "d1-visual-semantics-environment-reset234"
CLIENT = "d1-actor-f4-immediate012-client"
SERVER = "d1-actor-f4-immediate012-server"
IMAGE = "sha256:95d8b5fcc04a0d74f57ef2c4487a76ac3f14bf2de4e91720e7c9107e4c83f19a"


def command(argv):
    return subprocess.check_output(argv, text=True).strip()


def pin(path):
    data = path.read_bytes()
    return dict(path=str(path), bytes=len(data), sha256=hashlib.sha256(data).hexdigest())


def main():
    with (ROOT / "stage012.lock").open("x"):
        pass
    old_client = json.loads(command(["docker", "inspect", "d1-presentation-caption742-client"]))[0]
    old_server = json.loads(command(["docker", "inspect", "d1-presentation-caption742-server"]))[0]
    assert all(not row["State"]["Running"] and row["State"]["Pid"] == 0
               for row in (old_client, old_server))
    assert old_client["Image"] == IMAGE and old_client["HostConfig"]["Runtime"] == "runc"
    assert not json.loads(command(["docker", "network", "inspect", NETWORK]))[0]["Containers"]
    free = shutil.disk_usage(ROOT).free
    assert free > 1_500_000_000, "require bounded profile/binary/media headroom before staging"
    assert pin(ROOT / "server/prepared004.sqlite")["sha256"] == (
        "b48185cd3f9b1b5a83c91493a36ab094ad54abccedea1bdb0f13137572a51dd6")
    for part in ("bin", "evidence/setup", "evidence/client", "evidence/server", "client/rpcs3",
                 "probe", "tools", "control-work/.d1/ps3-capture", ".d1/screenshots"):
        (ROOT / part).mkdir(parents=True, exist_ok=True)
    # Copy mutable profile state; only the separately released cache directories
    # are reused as declared mounts. The original donor profile stays untouched.
    shutil.copytree(DONOR / "client/rpcs3", ROOT / "client/rpcs3", symlinks=True,
                    dirs_exist_ok=True, ignore=shutil.ignore_patterns(
                        "cache", "dev_flash", "game", "exdata", "RPCS3.log*", "TTY.log*",
                        "screenshots", "*.sock", "*.pid", "*.lock"))
    tools_source = next(row["Source"] for row in old_client["Mounts"] if row["Destination"] == "/run/tools")
    shutil.copytree(tools_source, ROOT / "tools", symlinks=True, dirs_exist_ok=True,
                    ignore=shutil.ignore_patterns("__pycache__"))
    assert not (ROOT / "server/server.sqlite").exists()
    shutil.copyfile(ROOT / "server/prepared004.sqlite", ROOT / "server/server.sqlite")
    (ROOT / "server/bindings.json").write_text(json.dumps({"172.30.234.20": "generated-destination"}) + "\n")
    shutil.copyfile(DONOR / "configure_addresses.py", ROOT / "configure_addresses.py")
    environment = json.loads((DONOR / "runtime-environment743.json").read_text())
    environment["PYTHONPATH"] = "/run/tools:/run/local-tools"
    (ROOT / "runtime-environment012.json").write_text(json.dumps(environment, indent=2) + "\n")
    (ROOT / "probe/request.json").write_text("{}\n")
    scripts = {
        "prepare-client012.sh": """#!/bin/bash
set -euo pipefail
ulimit -s 65536
mkdir -p /tmp/runtime-root
chmod 700 /tmp/runtime-root
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/setup/xvfb012.log 2>&1 &
ready=false
for i in {1..30}; do if xdpyinfo >/dev/null 2>&1; then ready=true; break; fi; sleep .2; done
$ready
matchbox-window-manager -use_titlebar no >/run/evidence/setup/wm012.log 2>&1 &
python3 /run/tools/rpcs3ctl.py enable-ipc >/run/evidence/setup/ipc012.json
python3 /run/tools/rpcs3ctl.py network --d1-server-ip 172.30.234.10 --d1-stun-ip 172.30.234.11 >/run/evidence/setup/network012.json
exec sleep infinity
""",
        "start-client012.sh": """#!/bin/bash
set -euo pipefail
ulimit -s 65536
exec python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 \\
 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \\
 --extra-arg=--config --extra-arg=/run/client/rpcs3/config.yml \\
 --wait-pine 30 --log /run/evidence/client/stdout012.log
""",
        "start-server012.sh": """#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.234.11 172.30.234.12
exec /run/bin/d1-v2-server-f4-immediate009 serve -insecure-local-auth -seed none -db /run/server/server.sqlite \\
 -local-account-bindings /run/server/bindings.json -changelog-git-dir '' \\
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \\
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \\
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -metrics '' >/run/evidence/server/stdout012.log 2>&1
"""}
    for name, script in scripts.items():
        (ROOT / name).write_text(script)
        os.chmod(ROOT / name, 0o755)
    client = ["docker", "create", "--name", CLIENT, "--runtime", "runc", "--network", NETWORK,
              "--ip", "172.30.234.20", "--gpus", "all", "--memory", "10g", "--shm-size", "2g",
              "--cap-add", "SYS_PTRACE", "--security-opt", "label=disable"]
    for device in old_client["HostConfig"]["Devices"]:
        client += ["--device", device["PathOnHost"] + ":" + device["PathInContainer"]]
    for mount in old_client["Mounts"]:
        source = mount["Source"]
        if source == str(DONOR) or source.startswith(str(DONOR) + "/"):
            source = str(ROOT) + source[len(str(DONOR)):]
        if mount["Destination"] == "/run/tools":
            source = str(ROOT / "tools")
        argument = "type=bind,src=" + source + ",dst=" + mount["Destination"]
        if not mount["RW"]:
            argument += ",readonly"
        client += ["--mount", argument]
    for key, value in environment.items():
        client += ["-e", key + "=" + value]
    client += [IMAGE, "/run/prepare-client012.sh"]
    server = ["docker", "create", "--name", SERVER, "--runtime", "runc", "--network", NETWORK,
              "--ip", "172.30.234.10", "--memory", "3g", "--cap-add", "NET_ADMIN"]
    for mount in old_server["Mounts"]:
        source = mount["Source"]
        if source == str(DONOR) or source.startswith(str(DONOR) + "/"):
            source = str(ROOT) + source[len(str(DONOR)):]
        argument = "type=bind,src=" + source + ",dst=" + mount["Destination"]
        if not mount["RW"]:
            argument += ",readonly"
        server += ["--mount", argument]
    server += [IMAGE, "/run/start-server012.sh"]
    client_id, server_id = command(client), command(server)
    for ident in (client_id, server_id):
        state = json.loads(command(["docker", "inspect", ident]))[0]["State"]
        assert not state["Running"] and state["Pid"] == 0
    (ROOT / "control-work/tools").symlink_to("/run/tools")
    (ROOT / "control-work/.d1/ps3-capture/EBOOT.1.24.elf").symlink_to(
        "/run/game-source/USRDIR/EBOOT.1.24.ca.elf")
    receipt = dict(id="actor116-stage012", created_unix=time.time(), root=str(ROOT), donor=str(DONOR),
                   client_id=client_id, server_id=server_id, client_argv=client, server_argv=server,
                   native_started=False, free_bytes_before=free, free_bytes_after=shutil.disk_usage(ROOT).free,
                   setup="Earned238 tables preserved; private fixed scene/car/door eligibility only, no earned result.",
                   identity="Exclusive released row3 profile clone; actual local IP binding to generated-destination.",
                   cache="Explicit released nvidia-position015 cache mounts reused exclusively; no other profile changed.",
                   binary_transfer_and_target_image_controls_pending=True,
                   inputs=[pin(ROOT / "server/prepared004.sqlite"), pin(ROOT / "client/rpcs3/config.yml")])
    (ROOT / "evidence/setup/staged012.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({key: receipt[key] for key in ("id", "client_id", "server_id", "native_started", "free_bytes_after")}))


if __name__ == "__main__":
    main()
