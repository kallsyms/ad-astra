"""Instantiate the released254 recipe with this trial's private DB/profile."""

import argparse
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import yaml
import subprocess


DONOR = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/squad-candidate-set007")
CACHE = Path("/run/user/1000/d1-crota-candidate007-254/cache")
BOOTSTRAP = Path("/run/user/1000/d1-crota-candidate007-254/client/rpcs3/dev_hdd1")
CLIENT = "d1-actors-crota-candidate009-client"
SERVER = "d1-actors-crota-candidate009-server"
BINARY_SHA = "2433dedd1d34a1b9e24f5585e5bdb4eaa56f4866ccf06f2022f7020351928966"
DB_SHA = "b4dcaa6f43e7d8ac6bc472b40b959150f03153ddc97b065faafcd976fb301ef4"


def inspect(name):
    return json.loads(subprocess.check_output(["docker", "inspect", name]))[0]


def bind(argv, source, target, writable=True):
    argv.extend(["--mount", "type=bind,src=" + str(source) + ",dst=" + target + ("" if writable else ",readonly")])


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--ram", type=Path, required=True)
    args = parser.parse_args()
    root, ram = args.root, args.ram
    if (root != Path("/home/nickgregory/d1-visual-semantics-20261026/actors/squad-candidate-visible009")
            or ram != Path("/run/user/1000/d1-crota-candidate009-254")
            or digest(ram / "bin/server011") != BINARY_SHA
            or digest(root / "server/source-cursor.sqlite") != DB_SHA):
        raise RuntimeError("exact private binary/DB/root required")
    if shutil.disk_usage(root).free < 1536 * 1024 ** 2:
        raise RuntimeError("persistent staging floor is not available")
    client = inspect("d1-actors-crota-candidate007-client")
    server = inspect("d1-actors-crota-candidate007-server")
    if any(item["State"]["Running"] or item["State"]["Pid"] for item in (client, server)):
        raise RuntimeError("released donor is not closed")
    network = client["HostConfig"]["NetworkMode"]
    if subprocess.check_output(["docker", "ps", "-q", "--filter", "network=" + network]).strip():
        raise RuntimeError("released254 network still has an active container")
    # These are owned, archived007 caches reused serially. A foreign running
    # writable ancestor/descendant mount would invalidate that handoff.
    for identifier in subprocess.check_output(["docker", "ps", "-q"], text=True).split():
        for mount in inspect(identifier)["Mounts"]:
            source = Path(mount["Source"])
            if mount["RW"] and any(source == owned or source in owned.parents or owned in source.parents
                                   for owned in (CACHE, BOOTSTRAP)):
                raise RuntimeError("owned cache/bootstrap has another active writer")
    if not client["HostConfig"].get("DeviceRequests"):
        raise RuntimeError("donor GPU DeviceRequests required")
    for path in ("evidence/client", "evidence/server/traces", "evidence/probe", "pulse", "shots"):
        (root / path).mkdir(parents=True, exist_ok=True)
    (root / "probe").symlink_to("evidence/probe", target_is_directory=True)
    for name in ("nvidia_icd.json", "configure_addresses.py", "runtime-env.json", "prepare-client.sh"):
        shutil.copy2(DONOR / name, root / name)
    # Original snapshot remains immutable. No Taniks DB, offers or publication
    # state is inherited; this is the closed Crota Resume5 fixture, with a separately built CandidateSet setup.
    if (root / "server/fixture.sqlite").exists():
        raise RuntimeError("preserve existing working DB")
    shutil.copy2(root / "server/source-cursor.sqlite", root / "server/fixture.sqlite")
    # Only the private account display label follows the new owned RPCN
    # profile. Runtime keys, character and progression remain the source DB's.
    label = yaml.safe_load((ram / "client/rpcs3/rpcn.yml").read_text())["NPID"]
    with sqlite3.connect(root / "server/fixture.sqlite") as database:
        account = database.execute(
            "SELECT parent_key_hex,selected_character_id FROM accounts WHERE id=?", ("pair-leader",)).fetchone()
        if account != ("400000001abad13f", "pair-leader:generated-destination:titan-light8"):
            raise RuntimeError("source fixture account/character identity differs")
        character = database.execute(
            "SELECT runtime_key_hex FROM characters WHERE id=?", (account[1],)).fetchone()
        if character != ("2000000021f35ec8",):
            raise RuntimeError("source character runtime key differs")
        database.execute("UPDATE accounts SET display_name=? WHERE id=?", (label, "pair-leader"))
    (root / "server/account-bindings.json").write_text('{"172.30.254.20":"pair-leader"}\n')
    start = """#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.254.11 172.30.254.12
exec /run/bin/server011 serve -insecure-local-auth -shared-tower \\
 -db /run/server/fixture.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.254.10:10000 -bap-activity 172.30.254.10:30001 \\
 -stun 172.30.254.11:3478,172.30.254.11:3074 -stun-alternate-ip 172.30.254.12 \\
 -world-udp 172.30.254.10:3074 -content-base-url http://172.30.254.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -seed none \\
 -local-account-bindings /run/server/account-bindings.json -metrics "" -changelog-git-dir ""
"""
    (root / "start-server012.sh").write_text(start)
    argv = ["docker", "create", "--name", CLIENT, "--network", network, "--ip", "172.30.254.20",
            "--gpus", "all", "--runtime", client["HostConfig"]["Runtime"],
            "--memory", "12g", "--shm-size", "2g", "--cap-add", "SYS_PTRACE", "--entrypoint", "/bin/bash"]
    for value in client["Config"]["Env"]:
        argv.extend(["-e", value])
    for value in client["HostConfig"].get("SecurityOpt") or []:
        argv.extend(["--security-opt", value])
    for value in client["HostConfig"]["Devices"]:
        argv.extend(["--device", value["PathOnHost"] + ":" + value["PathInContainer"] + ":" + value["CgroupPermissions"]])
    bind(argv, root, "/run")
    bind(argv, ram / "client", "/run/client")
    bind(argv, CACHE / "client", "/run/client/rpcs3/cache")
    bind(argv, CACHE / "xdg", "/root/.cache/rpcs3")
    bind(argv, CACHE / "nvidia", "/root/.cache/nvidia")
    bind(argv, BOOTSTRAP, "/run/client/rpcs3/dev_hdd1")
    bind(argv, ram / "observations", "/run/observations")
    bind(argv, ram / "traces", "/run/evidence/server/traces")
    bind(argv, ram / "observers", "/run/observers", False)
    replaced = {"/run", "/run/evidence/server/traces", "/run/client", "/run/client/rpcs3/cache", "/root/.cache/rpcs3", "/run/observers", "/root/.cache/nvidia", "/run/observations", "/run/tools/rpcs3_memory.py", "/run/client/rpcs3/dev_hdd1"}
    for mount in client["Mounts"]:
        if mount["Destination"] in replaced:
            continue
        if mount["RW"]:
            raise RuntimeError("unreplaced writable donor mount")
        bind(argv, mount["Source"], mount["Destination"], False)
    bind(argv, root / "frozen-tools/rpcs3_memory.py", "/run/tools/rpcs3_memory.py", False)
    argv.extend([client["Image"], "/run/prepare-client.sh"])
    # Keep the known bootable Cubeb configuration unchanged. Video-only capture
    # makes no audio claim; retain exact original bytes for closure.
    config = ram / "client/rpcs3/config.yml"
    shutil.copy2(config, root / "evidence/audio-original090.yml")
    client_id = subprocess.check_output(argv, text=True).strip()
    argv = ["docker", "create", "--name", SERVER, "--network", network, "--ip", "172.30.254.10",
            "--cap-add", "NET_ADMIN", "--entrypoint", "/bin/bash"]
    bind(argv, root, "/run")
    bind(argv, ram / "bin/server011", "/run/bin/server011", False)
    bind(argv, ram / "traces", "/run/evidence/server/traces")
    bind(argv, root / "evidence/probe", "/run/probe")
    certificates = next(m["Source"] for m in server["Mounts"] if m["Destination"] == "/run/certs")
    bind(argv, certificates, "/run/certs", False)
    argv.extend([server["Image"], "/run/start-server012.sh"])
    server_id = subprocess.check_output(argv, text=True).strip()
    actual = inspect(client_id)
    if actual["HostConfig"]["DeviceRequests"] != client["HostConfig"]["DeviceRequests"]:
        raise RuntimeError("actual GPU DeviceRequests differ from donor")
    receipt = dict(containers=dict(client=client_id, server=server_id), root=str(root), ram=str(ram),
                   client_ip="172.30.254.20", RPCN_row=4, namespace=254,
                   account_key="400000001abad13f", character_key="2000000021f35ec8",
                   image=client["Image"], network=network, binary_sha256=BINARY_SHA, source_DB_sha256=DB_SHA,
                   observations_host=str(ram / "observations"), observations_guest="/run/observations",
                   NVIDIA_cache_private_RAM=str(CACHE / "nvidia"),
                   runtime_trace_RAM=str(ram / "traces"), private_audio="unchanged cloned Cubeb; video-only recorder",
                   shadow_memory_sha256=digest(root / "frozen-tools/rpcs3_memory.py"),
                   native_started=False, source_profile_and_caches_preserved=True,
                   persistent_free_bytes=shutil.disk_usage(root).free)
    (root / "staged090.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt, indent=2))


if __name__ == "__main__":
    main()
