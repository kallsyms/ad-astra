"""Create stopped isolated AI-objective containers; reuse only owned234 cache data."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sqlite3
import yaml
import time

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/ai-objective-reference003")
DONOR = ROOT.parents[1] / "actors/squad-objective-assignment002"
RAM = Path("/run/user/1000/d1-actor-aiobjective009-234")
NETWORK = "d1-visual-semantics-environment-reset234"
CLIENT = "d1-actor-ai-objective009-client"
SERVER = "d1-actor-ai-objective009-server"
IMAGE = "sha256:95d8b5fcc04a0d74f57ef2c4487a76ac3f14bf2de4e91720e7c9107e4c83f19a"


def command(argv):
    return subprocess.check_output(argv, text=True).strip()


def pin(path):
    data = path.read_bytes()
    return dict(path=str(path), bytes=len(data), sha256=hashlib.sha256(data).hexdigest())


def main():
    old_client = json.loads(command(["docker", "inspect", "d1-actor-squad-assignment007-client"]))[0]
    old_server = json.loads(command(["docker", "inspect", "d1-actor-squad-assignment006-server"]))[0]
    assert all(not row["State"]["Running"] and row["State"]["Pid"] == 0
               for row in (old_client, old_server))
    assert old_client["Image"] == IMAGE and old_client["HostConfig"]["Runtime"] == "runc"
    assert not json.loads(command(["docker", "network", "inspect", NETWORK]))[0]["Containers"]
    free = shutil.disk_usage(ROOT.parent).free
    assert free > int(1.5 * 1024**3) + 70_000_000, "require persistent evidence headroom before staging"
    binary = RAM / "bin/d1-v2-server-objective-reference004"
    assert pin(binary)["sha256"] == "c1c6ebbfde6d603118820cfdd4748d0dbfc00988274ba8c01ac21a7c7e0bd753"
    os.chmod(binary, 0o755)
    fixture = ROOT.parents[1] / "presentation/nvidia-f39-gating004/server/fixture-B007.sqlite"
    assert pin(fixture)["sha256"] == "32e342eab1775c29c47b85cd96694d9c3acf9a191bfd09741300000a22d96b79"
    owned_bootstrap = ROOT.parents[1] / "actors/f4-immediate001/client/rpcs3/dev_hdd1"
    assert owned_bootstrap.is_dir()
    reused = [owned_bootstrap]
    reused.extend(Path(mount["Source"]) for mount in old_client["Mounts"]
                  if mount["Destination"] in ("/run/client/rpcs3/cache", "/root/.cache/rpcs3"))
    active_ids = command(["docker", "ps", "-q"]).split()
    active = json.loads(command(["docker", "inspect", *active_ids])) if active_ids else []
    for container in active:
        for mount in container["Mounts"]:
            if mount["Type"] != "bind" or not mount["RW"]:
                continue
            source = Path(mount["Source"]).resolve()
            for cache in reused:
                target = cache.resolve()
                assert source != target and source not in target.parents and target not in source.parents, (
                    "released cache still has an active writer", container["Id"], str(source))
    icd_source = ROOT.parents[1] / "presentation/nvidia-position015/nvidia_icd.json"
    assert icd_source.is_file()
    assert ROOT.is_dir() and RAM.is_dir()
    with (ROOT / "stage009.lock").open("x"):
        pass
    for part in ("bin", "evidence/setup", "evidence/client", "evidence/server", "client/rpcs3",
                 "probe", "control-work/.d1/ps3-capture", ".d1/screenshots"):
        (ROOT / part).mkdir(parents=True, exist_ok=True)
    # Copy mutable profile state; only the separately released cache directories
    # are reused as declared mounts. The original donor profile stays untouched.
    shutil.copytree(DONOR / "client/rpcs3", RAM / "client/rpcs3", symlinks=True,
                    dirs_exist_ok=True, ignore=shutil.ignore_patterns(
                        "cache", "dev_hdd1", "dev_flash", "game", "exdata", "RPCS3.log*", "TTY.log*",
                        "screenshots", "*.sock", "*.pid", "*.lock"))
    tools_source = next(row["Source"] for row in old_client["Mounts"] if row["Destination"] == "/run/tools")
    # A symlink at Docker's mount destination makes Python resolve its repo
    # root through the donor pathname. Use a small physical tools directory.
    shutil.copytree(tools_source, ROOT / "tools", symlinks=True,
                    ignore=shutil.ignore_patterns("__pycache__"))
    assert not (ROOT / "server/server.sqlite").exists()
    (ROOT / "server").mkdir(exist_ok=True)
    shutil.copyfile(fixture, ROOT / "server/prepared009.sqlite")
    profile_name = yaml.safe_load((RAM / "client/rpcs3/rpcn.yml").read_text())["NPID"]
    with sqlite3.connect(ROOT / "server/prepared009.sqlite") as connection:
        tables = [row[0] for row in connection.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'")]
        before = {table: sorted(connection.execute('SELECT * FROM "' + table + '"').fetchall(), key=repr) for table in tables}
        assert int(connection.execute("SELECT parent_key_hex FROM accounts WHERE id='pair-leader'").fetchone()[0], 16) == 0x400000001abad13f
        connection.execute("UPDATE accounts SET display_name=? WHERE id='pair-leader'", (profile_name,))
        connection.commit()
        after = {table: sorted(connection.execute('SELECT * FROM "' + table + '"').fetchall(), key=repr) for table in tables}
        changed = [table for table in tables if before[table] != after[table]]
        assert changed in ([], ['accounts'])
        columns = [row[1] for row in connection.execute('PRAGMA table_info(accounts)')]
        name_index = columns.index('display_name')
        assert [[v for i,v in enumerate(row) if i != name_index] for row in before['accounts']] == [[v for i,v in enumerate(row) if i != name_index] for row in after['accounts']]
    # sqlite3's context manager commits but does not close. A raw file copy
    # here can omit a committed name update still held in the WAL.
    connection.close()
    source = sqlite3.connect('file:' + str(ROOT / "server/prepared009.sqlite") + '?mode=ro', uri=True)
    destination = sqlite3.connect(ROOT / "server/server.sqlite")
    try:
        source.backup(destination)
    finally:
        destination.close()
        source.close()
    cache_pins = [pin(path) for path in sorted(owned_bootstrap.rglob('*')) if path.is_file()]
    (ROOT / "evidence/setup/owned-bootstrap-cache-before009.json").write_text(json.dumps(cache_pins, indent=2) + "\n")
    shutil.copyfile(icd_source, ROOT / "nvidia_icd.json")
    (ROOT / "server/bindings.json").write_text(json.dumps({"172.30.234.20": "pair-leader"}) + "\n")
    shutil.copyfile(DONOR / "configure_addresses.py", ROOT / "configure_addresses.py")
    environment = json.loads((DONOR / "runtime-environment006.json").read_text())
    environment["PYTHONPATH"] = "/run/tools:/run/local-tools"
    (ROOT / "runtime-environment009.json").write_text(json.dumps(environment, indent=2) + "\n")
    finish_stage(old_client, old_server, environment, binary, free, fixture, tables, icd_source)


def finish_stage(old_client, old_server, environment, binary, free, fixture, tables, icd_source):
    scripts = {
        "prepare-client009.sh": """#!/bin/bash
set -euo pipefail
ulimit -s 65536
mkdir -p /tmp/runtime-root
chmod 700 /tmp/runtime-root
mkdir -p /etc/vulkan/icd.d
cp /run/nvidia_icd.json /etc/vulkan/icd.d/nvidia_icd.json
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/setup/xvfb009.log 2>&1 &
ready=false
for i in {1..30}; do if xdpyinfo >/dev/null 2>&1; then ready=true; break; fi; sleep .2; done
$ready
matchbox-window-manager -use_titlebar no >/run/evidence/setup/wm009.log 2>&1 &
python3 /run/tools/rpcs3ctl.py enable-ipc >/run/evidence/setup/ipc009.json
python3 /run/tools/rpcs3ctl.py network --d1-server-ip 172.30.234.10 --d1-stun-ip 172.30.234.11 >/run/evidence/setup/network009.json
exec sleep infinity
""",
        "start-client009.sh": """#!/bin/bash
set -euo pipefail
ulimit -s 65536
exec python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 \\
 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \\
 --extra-arg=--config --extra-arg=/run/client/rpcs3/config.yml \\
 --wait-pine 30 --log /run/evidence/client/stdout009.log
""",
        "start-server009.sh": """#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.234.11 172.30.234.12
exec /run/bin/d1-v2-server-objective-reference004 serve -insecure-local-auth -seed none -db /run/server/server.sqlite \\
 -local-account-bindings /run/server/bindings.json -changelog-git-dir '' \\
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \\
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \\
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -metrics '' >/run/evidence/server/stdout009.log 2>&1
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
    # The released bootstrap cache is already an explicit inherited child
    # mount. This new parent contains only this trial's mutable profile/logs.
    client += ["--mount", "type=bind,src=" + str(RAM / "client/rpcs3") + ",dst=/run/client/rpcs3"]
    client += [IMAGE, "/run/prepare-client009.sh"]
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
    (ROOT / "bin/d1-v2-server-objective-reference004").touch(exist_ok=False)
    server += ["--mount", "type=bind,src=" + str(binary) + ",dst=/run/bin/d1-v2-server-objective-reference004,readonly"]
    server += [IMAGE, "/run/start-server009.sh"]
    client_id, server_id = command(client), command(server)
    for ident in (client_id, server_id):
        state = json.loads(command(["docker", "inspect", ident]))[0]["State"]
        assert not state["Running"] and state["Pid"] == 0
    (ROOT / "control-work/tools").symlink_to("/run/tools")
    (ROOT / "control-work/.d1/ps3-capture/EBOOT.1.24.elf").symlink_to(
        "/run/game-source/USRDIR/EBOOT.1.24.ca.elf")
    (ROOT / ".d1/ps3-capture").mkdir(parents=True, exist_ok=True)
    (ROOT / ".d1/ps3-capture/EBOOT.1.24.elf").symlink_to(
        "/run/game-source/USRDIR/EBOOT.1.24.ca.elf")
    receipt = dict(id="squad-assignment-stage009", created_unix=time.time(), root=str(ROOT), donor=str(DONOR),
                   client_id=client_id, server_id=server_id, client_argv=client, server_argv=server,
                   native_started=False, free_bytes_before=free, free_bytes_after=shutil.disk_usage(ROOT).free,
                   owned_ram=str(RAM), ram_binary=pin(binary), mutable_profile=str(RAM / "client/rpcs3"),
                   boot_patch_manifest="progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json",
                   fixture_source=pin(fixture), fixture_tables_deep_held=len(tables),
                   vulkan_icd_source=pin(icd_source),
                   only_changed_fixture_column="accounts.display_name",
                   setup="Retained40/300 Lair fixture; only accounts.display_name alignment; normal mission and no earned result.",
                   identity="Exclusive released row3 profile clone; actual local IP binding to pair-leader.",
                   cache="Explicit released nvidia-position015 compiled caches and own stopped234dev_hdd1 bootstrap cache reused serially; new config/profile/DB, no externaldonor writes.",
                   binary_transfer_and_target_image_controls_pending=False,
                   inputs=[pin(ROOT / "server/prepared009.sqlite"), pin(RAM / "client/rpcs3/config.yml")])
    (ROOT / "evidence/setup/staged009.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({key: receipt[key] for key in ("id", "client_id", "server_id", "native_started", "free_bytes_after")}))


if __name__ == "__main__":
    main()
