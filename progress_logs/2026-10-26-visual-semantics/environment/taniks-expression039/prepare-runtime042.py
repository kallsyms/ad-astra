"""Clone the explicitly released254 donor into one stopped Taniks trial."""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import shutil
import subprocess


DONOR = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/vendor-visit025")
CLIENT = "d1-environment-taniks042-client"
SERVER = "d1-environment-taniks042-server"
BINARY_SHA = "c74cada1f3dd5baad9f6faa24863f45798b38dc864ede25469a2c38a587c5cac"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def inspect(name):
    return json.loads(subprocess.check_output(["docker", "inspect", name]))[0]


def bind(argv, source, target, writable=True):
    argv.extend(["--mount", "type=bind,src=" + str(source) + ",dst=" + target + ("" if writable else ",readonly")])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--ram", type=Path, required=True)
    args = parser.parse_args()
    root, ram = args.root, args.ram
    if ram != Path("/run/user/1000/d1-taniks042-254") or (ram / "client").exists():
        raise RuntimeError("exact fresh owned tmpfs clone required")
    if digest(ram / "bin/server042") != BINARY_SHA:
        raise RuntimeError("frozen private binary differs")
    donors = [inspect("d1-equipment-vendor-visit025-" + kind) for kind in ("client", "server")]
    for donor in donors:
        if donor["State"]["Running"] or donor["State"]["Pid"] != 0:
            raise RuntimeError("donor is not closed")
    client, server = donors
    network = client["HostConfig"]["NetworkMode"]
    if subprocess.check_output(["docker", "ps", "-q", "--filter", "network=" + network]).strip():
        raise RuntimeError("released254 network still has an active container")
    for path in ["server", "observer/reader-tools", "evidence/client", "evidence/server/traces", "evidence/probe", "pulse"]:
        (root / path).mkdir(parents=True, exist_ok=True)
    for path in [ram / "client", ram / "cache"]:
        path.mkdir(parents=True, exist_ok=True)
    shutil.copytree(DONOR / "client/rpcs3", ram / "client/rpcs3", symlinks=True,
                    ignore=shutil.ignore_patterns("RPCS3.log", "RPCS3.log.gz", "TTY.log", "RPCS3.log.*"))
    caches = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/account-history-amanda012/compiled-cache")
    for name in ("client", "xdg"):
        shutil.copytree(caches / name, ram / "cache" / name, symlinks=True)
    for name in ("nvidia_icd.json", "configure_addresses.py", "runtime-env.json"):
        shutil.copy2(DONOR / name, root / name)
    shutil.copy2(DONOR / "server/account-bindings.json", root / "server/account-bindings.json")
    spec = importlib.util.spec_from_file_location("offers", root / "input/prepare_expansion_offers.py")
    offers = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(offers)
    setup = offers.prepare(DONOR / "server/final-closed048.sqlite", root / "server/fixture.sqlite", "pair-leader", False)
    (root / "evidence/account-setup042.json").write_text(json.dumps(setup, indent=2) + "\n")
    prepare = (DONOR / "prepare-client.sh").read_text()
    (root / "prepare-client.sh").write_text(prepare)
    start = """#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.254.11 172.30.254.12
exec /run/bin/server042 serve -insecure-local-auth -shared-tower \\
 -db /run/server/fixture.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.254.10:10000 -bap-activity 172.30.254.10:30001 \\
 -stun 172.30.254.11:3478,172.30.254.11:3074 -stun-alternate-ip 172.30.254.12 \\
 -world-udp 172.30.254.10:3074 -content-base-url http://172.30.254.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -seed none \\
 -local-account-bindings /run/server/account-bindings.json -metrics "" -changelog-git-dir ""
"""
    (root / "start-server.sh").write_text(start)
    argv = ["docker", "create", "--name", CLIENT, "--network", network, "--ip", "172.30.254.21",
            "--gpus", "all", "--memory", "12g", "--shm-size", "2g", "--cap-add", "SYS_PTRACE",
            "--entrypoint", "/bin/bash"]
    for entry in client["Config"]["Env"]:
        argv.extend(["-e", entry])
    for entry in client["HostConfig"].get("SecurityOpt") or []:
        argv.extend(["--security-opt", entry])
    for entry in client["HostConfig"]["Devices"]:
        argv.extend(["--device", entry["PathOnHost"] + ":" + entry["PathInContainer"] + ":" + entry["CgroupPermissions"]])
    bind(argv, root, "/run")
    bind(argv, ram / "client", "/run/client")
    bind(argv, ram / "cache/client", "/run/client/rpcs3/cache")
    bind(argv, ram / "cache/xdg", "/root/.cache/rpcs3")
    for entry in client["Mounts"]:
        if entry["Destination"] not in ("/run", "/run/client/rpcs3/cache", "/root/.cache/rpcs3"):
            if entry["RW"]:
                raise RuntimeError("unexpected writable donor mount")
            bind(argv, entry["Source"], entry["Destination"], False)
    argv.extend([client["Image"], "/run/prepare-client.sh"])
    client_id = subprocess.check_output(argv, text=True).strip()
    argv = ["docker", "create", "--name", SERVER, "--network", network, "--ip", "172.30.254.10",
            "--cap-add", "NET_ADMIN", "--entrypoint", "/bin/bash"]
    bind(argv, root, "/run")
    bind(argv, ram / "bin/server042", "/run/bin/server042", False)
    bind(argv, root / "evidence/probe", "/run/probe")
    certificates = next(entry["Source"] for entry in server["Mounts"] if entry["Destination"] == "/run/certs")
    bind(argv, certificates, "/run/certs", False)
    argv.extend([server["Image"], "/run/start-server.sh"])
    server_id = subprocess.check_output(argv, text=True).strip()
    receipt = dict(id="Taniks042-stopped254-staging", containers=dict(client=client_id, server=server_id),
                   persistent_root=str(root), owned_tmpfs=str(ram), native_started=False,
                   source_binary_sha256=BINARY_SHA, DB_sha256=setup["output_sha256"],
                   account_offers_changed_slots=setup["changed_slots"], donor_containers_closed=True,
                   original_profile_cache_DB_held=True, namespace=254, client_ip="172.30.254.21",
                   image=client["Image"], network=network,
                   persistent_free_bytes=shutil.disk_usage(root).free, tmpfs_free_bytes=shutil.disk_usage(ram).free)
    (root / "evidence/staging042.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt, indent=2))


if __name__ == "__main__":
    main()
