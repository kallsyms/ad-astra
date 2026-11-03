#!/usr/bin/env python3
"""Prepare only the approved fresh epyc2 shared Tower namespace; do not boot games."""
import hashlib
import ipaddress
import json
import os
from pathlib import Path
import shutil
import subprocess

import yaml


BASE = Path("/home/nickgregory/d1-visual-semantics-20261026")
ROOT = BASE / "shared-tower/trial-001"
EVIDENCE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/shared-tower/trial-001")
NETWORK = "d1-visual-semantics-shared-tower-20261026"
PREFIX = "d1-visual-semantics-shared-tower-20261026"
IMAGE = "d1-rpcs3-runtime-amd:20261008"
TOOLS = Path("/tmp/d1-visual-semantics-20261026/source/tools")
SERVER_HASH = "dcf251a1c3f6d25590f24f067c2ebceafafebe9df61ae89effa3145f9393489f"
RUNTIME_HASH = "fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a"
BOOT_HASH = "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
GAME = Path("/home/nickgregory/d1-strikes-20261008/game")
LICENSE = Path("/home/nickgregory/d1-presentation-pass-20261017/strikes/native-nexus/client/profile/dev_hdd0/home/00000001/exdata")
CERTS = Path("/home/nickgregory/d1-presentation-pass-20261017/strikes/native-nexus/certs")


def run(*args):
    return subprocess.check_output(args, text=True).strip()


def digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def require(ok, message):
    if not ok:
        raise ValueError(message)


def tree_manifest(path):
    rows = [{"path": str(p.relative_to(path)), "bytes": p.stat().st_size, "sha256": digest(p)}
            for p in sorted(path.rglob("*")) if p.is_file()]
    return {"files": len(rows), "bytes": sum(row["bytes"] for row in rows),
            "manifest_sha256": hashlib.sha256(json.dumps(rows, sort_keys=True).encode()).hexdigest()}


def executable(path, content):
    with path.open("x") as stream:
        stream.write(content)
    path.chmod(0o755)
    subprocess.run(["bash", "-n", str(path)], check=True)


def main():
    require(json.loads((ROOT / "server/projection-check.json").read_text())["checks_passed"],
            "typed fixture projection check must pass first")
    # Read-only inspection of the old owners' namespaces: neither game may run.
    for lane in ["environment", "presentation"]:
        old = f"d1-visual-semantics-{lane}-20261026"
        server = json.loads(run("docker", "inspect", old + "-server"))[0]
        require(not server["State"]["Running"], f"original {lane} server is active")
        client = json.loads(run("docker", "inspect", old + "-client"))[0]
        if client["State"]["Running"]:
            processes = run("docker", "top", old + "-client", "-eo", "pid,comm").splitlines()[1:]
            require(not any("rpcs3" in process.lower() for process in processes),
                    f"original {lane} emulator is active")
    ids = run("docker", "network", "ls", "-q").split()
    networks = json.loads(run("docker", "network", "inspect", *ids))
    wanted = ipaddress.ip_network("172.30.236.0/24")
    for network in networks:
        require(network["Name"] != NETWORK, "shared network already exists")
        for config in network["IPAM"].get("Config") or []:
            if "Subnet" in config:
                require(not wanted.overlaps(ipaddress.ip_network(config["Subnet"])), "network collision")
    names = run("docker", "ps", "-a", "--format", "{{.Names}}").splitlines()
    require(not any(name.startswith(PREFIX) for name in names), "shared containers already exist")
    server_binary = BASE / "environment/bin/d1-v2-server"
    runtime = BASE / "environment/bin/rpcn34/rpcs3"
    boot = GAME / "dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf"
    require(digest(server_binary) == SERVER_HASH, "normal baseline server mismatch")
    require(digest(runtime) == RUNTIME_HASH and digest(boot) == BOOT_HASH, "runtime or ELF mismatch")
    require(os.access(server_binary, os.X_OK) and os.access(runtime, os.X_OK), "native binaries not executable")
    EVIDENCE.mkdir(parents=True)
    EVIDENCE.chmod(0o777)
    for path in [EVIDENCE / "server", EVIDENCE / "environment/client", EVIDENCE / "presentation/client"]:
        path.mkdir(parents=True)
        path.chmod(0o777)
        path.parent.chmod(0o777)

    bindings = {"172.30.236.20": "local-account", "172.30.236.21": "presentation-shared"}
    (ROOT / "server/local-account-bindings.json").write_text(json.dumps(bindings, indent=2) + "\n")
    shutil.copyfile(BASE / "environment/configure_addresses.py", ROOT / "server/configure_addresses.py")
    executable(ROOT / "server/start-server.sh", """#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
readonly TRACE_DIR=/run/evidence/server/traces-run-001
test -f /run/server/server.sqlite
test ! -L /run/server/server.sqlite
mkdir -- "$TRACE_DIR"
python3 /run/server/configure_addresses.py 172.30.236.11 172.30.236.12
exec /run/bin/d1-v2-server serve -insecure-local-auth -shared-tower \\
  -local-account-bindings /run/server/local-account-bindings.json \\
  -db /run/server/server.sqlite -seed none \\
  -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
  -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
  -bap-main 172.30.236.10:10000 -bap-activity 172.30.236.10:30001 \\
  -stun 172.30.236.11:3478,172.30.236.11:3074 -stun-alternate-ip 172.30.236.12 \\
  -world-udp 172.30.236.10:3074 \\
  -content-base-url http://172.30.236.10:8080/retail/v1 \\
  -trace-dir "$TRACE_DIR" -metrics "" -changelog-git-dir ""
""")
    clients = []
    for index, lane in enumerate(["environment", "presentation"]):
        own = ROOT / lane
        profile = own / "client/rpcs3"
        profile.mkdir(parents=True, mode=0o700)
        original = BASE / lane / "client/rpcs3"
        # Do not copy another account, old logs, license trees, saves, or old BAP state.
        for name in ["config.yml", "ipc.yml", "rpcn.yml"]:
            shutil.copy2(original / name, profile / name)
        (profile / "rpcn.yml").chmod(0o600)
        for name in ["input_configs", "GuiConfigs"]:
            shutil.copytree(original / name, profile / name)
        config = yaml.safe_load((profile / "config.yml").read_text())
        require(config["Video"]["Aspect ratio"] == "16:9", "invalid source aspect ratio")
        require(config["Video"]["Renderer"] == "Vulkan", "source renderer is not Vulkan")
        require(all(config["Core"][key] == "Recompiler (LLVM)" for key in ["PPU Decoder", "SPU Decoder"]),
                "source recompilers must both be LLVM")
        config["Net"]["DNS address"] = "172.30.236.10"
        old_subnet = "172.30.234." if lane == "environment" else "172.30.235."
        config["Net"]["IP swap list"] = config["Net"]["IP swap list"].replace(old_subnet, "172.30.236.")
        config["Net"]["Derive MAC from PSID"] = False
        (profile / "config.yml").write_text(yaml.safe_dump(config, sort_keys=False))
        require(yaml.safe_load((profile / "config.yml").read_text())["Video"]["Aspect ratio"] == "16:9",
                "quoted aspect ratio did not survive serialization")
        cache_receipts = []
        for source, destination in [(original / "cache", profile / "cache"),
                                    (BASE / lane / "cache", own / "cache")]:
            before = tree_manifest(source)
            shutil.copytree(source, destination)
            require(tree_manifest(source) == before == tree_manifest(destination), "cache copy changed bytes")
            cache_receipts.append({"source": str(source), "destination": str(destination), **before,
                                   "qualification": "same epyc2 CPU, runtime fe2b034, settings, installed game; independent files"})
        own_evidence = EVIDENCE / lane
        executable(own / "prepare-client.sh", """#!/bin/bash
set -euo pipefail
ulimit -s 65536
export XDG_CONFIG_HOME=/run/client DISPLAY=:99
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
readonly PREFLIGHT=/run/evidence/client/preflight-001
mkdir -- "$PREFLIGHT"
mkdir -p /run/tmp
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >"$PREFLIGHT/xvfb.log" 2>&1 &
for i in {1..30}; do xdpyinfo >/dev/null 2>&1 && break; sleep .2; done
xdpyinfo >/dev/null 2>&1
matchbox-window-manager -use_titlebar no >"$PREFLIGHT/wm.log" 2>&1 &
python3 -c 'import PIL,yaml'
python3 /run/tools/rpcs3ctl.py discover --rpcs3 /run/bin/rpcn34/rpcs3 >"$PREFLIGHT/discover.json"
python3 /run/tools/rpcs3ctl.py status >"$PREFLIGHT/status.json"
exec sleep infinity
""")
        executable(own / "start-game.sh", """#!/bin/bash
set -euo pipefail
export XDG_CONFIG_HOME=/run/client DISPLAY=:99
export RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
cd /run
python3 tools/rpcs3ctl.py status
python3 tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 \\
  --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \\
  --wait-pine 30 --log /run/evidence/client/client-stdout-run-001.log
""")
        clients.append({"owner": lane, "root": str(own), "profile": str(profile),
                        "evidence": str(own_evidence), "container": PREFIX + "-" + lane + "-client",
                        "address": f"172.30.236.{20 + index}", "mac": f"02:42:ac:1e:ec:{20 + index:02x}",
                        "credential_row": 3 + index, "cache_copies": cache_receipts,
                        "config_sha256": digest(profile / "config.yml"),
                        "credential_policy": "assigned own original rpcn.yml copied privately; no secret hash/value in receipt"})

    run("docker", "network", "create", "--subnet", "172.30.236.0/24", "--gateway", "172.30.236.1",
        "--aux-address", "stun=172.30.236.11", "--aux-address", "stun-alternate=172.30.236.12", NETWORK)
    bind = lambda source, destination, readonly=False: ["--mount", f"type=bind,src={source},dst={destination}" + (",readonly" if readonly else "")]
    run("docker", "create", "--name", PREFIX + "-server", "--network", NETWORK,
        "--ip", "172.30.236.10", "--cap-add", "NET_ADMIN", "--ipc", "private",
        *bind(ROOT / "server", "/run/server"), *bind(server_binary, "/run/bin/d1-v2-server", True),
        *bind(CERTS, "/run/certs", True), *bind(EVIDENCE, "/run/evidence"),
        *bind(TOOLS, "/run/tools", True), "--entrypoint", "/bin/bash", IMAGE, "/run/server/start-server.sh")
    for client in clients:
        own = Path(client["root"])
        run("docker", "create", "--name", client["container"], "--network", NETWORK,
            "--ip", client["address"], "--mac-address", client["mac"], "--device", "/dev/dri",
            "--ipc", "private", "--shm-size", "2g", "-e", "DISPLAY=:99", "-e", "XDG_CONFIG_HOME=/run/client",
            "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log",
            "-e", "QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms",
            *bind(own, "/run"), *bind(own / "client/rpcs3", "/run/client/rpcs3"),
            *bind(own / "cache", "/root/.cache/rpcs3"), *bind(client["evidence"], "/run/evidence"),
            *bind(TOOLS, "/run/tools", True), *bind(runtime, "/run/bin/rpcn34/rpcs3", True),
            *bind(GAME / "dev_hdd0/game/NPUB31202", "/run/client/rpcs3/dev_hdd0/game/NPUB31202", True),
            *bind(GAME / "dev_flash", "/run/client/rpcs3/dev_flash", True),
            *bind(LICENSE, "/run/client/rpcs3/dev_hdd0/home/00000001/exdata", True),
            "--entrypoint", "/bin/bash", IMAGE, "/run/prepare-client.sh")
    lease = {"host": "epyc2", "root": str(ROOT), "evidence": str(EVIDENCE), "network": NETWORK,
             "server_container": PREFIX + "-server", "server_owner": "environment", "server_address": "172.30.236.10",
             "stun_addresses": ["172.30.236.11", "172.30.236.12"], "database": str(ROOT / "server/server.sqlite"),
             "database_initial_sha256": digest(ROOT / "server/server.sqlite"),
             "server_sha256": SERVER_HASH, "runtime_sha256": RUNTIME_HASH, "boot_sha256": BOOT_HASH,
             "source_digest": "c3faedefcc58f0a0f5ae0cef5f372ff08af4d67a7598bc02b76adf0d3bbd1659",
             "clients": clients, "auth_limit": "public RPCN identities distinct; insecure-local-auth source-IP bindings are test routing",
             "state": "created, all new containers stopped; no client or server launch by infrastructure"}
    (ROOT / "lease.json").write_text(json.dumps(lease, indent=2) + "\n")
    shutil.copy2(ROOT / "lease.json", EVIDENCE / "lease.json")
    for name in ["merge-receipt.json", "projection-check.json"]:
        shutil.copy2(ROOT / "server" / name, EVIDENCE / name)
    # Immutable pre-start DB preserves the exact fixture even after normal gameplay.
    shutil.copyfile(ROOT / "server/server.sqlite", ROOT / "server/initial-shared-fixture.sqlite")
    (ROOT / "server/initial-shared-fixture.sqlite").chmod(0o400)
    print(json.dumps({"created": [PREFIX + "-server", *[client["container"] for client in clients]],
                      "typed_projections": "passed", "all_new_containers_stopped": True}))


if __name__ == "__main__":
    main()
