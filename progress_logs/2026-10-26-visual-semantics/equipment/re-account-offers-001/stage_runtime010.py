#!/usr/bin/env python3
"""Resume observed partial009 with the explicitly released exclusive warm-cache lease."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess
from datetime import datetime, timezone

import yaml


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/account-offers009")
OLD_ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/environment-cinematic-revision048")
EVIDENCE = ROOT / "evidence"
NETWORK = "d1-visual-semantics-environment-reset234"
SOURCE_DB = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-objective-count001/server/server.sqlite")
NAMES = {"client": "d1-equipment-offers009-client", "server": "d1-equipment-offers009-server"}


def inspect(name):
    return json.loads(subprocess.check_output(["docker", "inspect", name]))[0]


def sha(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def stopped(spec):
    if spec["State"]["Status"] != "exited" or spec["State"]["Pid"] != 0:
        raise RuntimeError("released source container is no longer stopped")


def native_writers():
    found = []
    for proc in Path("/proc").iterdir():
        if not proc.name.isdigit():
            continue
        try:
            if (proc / "comm").read_text().strip() == "rpcs3":
                status = (proc / "stat").read_text().rsplit(")", 1)[1].split()[0]
                if status != "Z":
                    found.append(int(proc.name))
        except (FileNotFoundError, PermissionError, ProcessLookupError):
            pass
    return found


def profile_ignore(directory, names):
    current = Path(directory)
    ignored = {name for name in names if name.startswith(("RPCS3.log", "._"))}
    if current == OLD_ROOT / "client/rpcs3":
        ignored.update(set(names) & {"cache", "captures", "recordings", "screenshots", "savestates"})
    if current.name == "dev_hdd0":
        ignored.update(set(names) & {"game"})
    if current.name == "00000001":
        ignored.update(set(names) & {"exdata"})
    return ignored


def main():
    old = {role: inspect("d1-env-revision048-" + role) for role in NAMES}
    for spec in old.values():
        stopped(spec)
    if native_writers():
        raise RuntimeError("a host native writer remains; do not clone caches")
    network = json.loads(subprocess.check_output(["docker", "network", "inspect", NETWORK]))[0]
    if network.get("Containers"):
        raise RuntimeError("released234 bridge has an active endpoint")
    assert ROOT.is_dir() and EVIDENCE == ROOT / "evidence" and EVIDENCE.is_dir()
    assert not (ROOT / "server/server.sqlite").exists()
    assert not list((ROOT / "cache").iterdir())
    for name in NAMES.values():
        probe = subprocess.run(["docker", "inspect", name], capture_output=True)
        assert probe.returncode != 0, "own container already exists; inspect rather than repeat"
    for relative in ("setup", "client", "server/offers248-control", "originals"):
        (EVIDENCE / relative).mkdir(parents=True, exist_ok=True)
    for relative in ("bin", "server", "cache", "client"):
        (ROOT / relative).mkdir(exist_ok=True)
    for relative in ("config.yml", "rpcn.yml", "input_configs/global/Default.yml"):
        assert sha(OLD_ROOT / "client/rpcs3" / relative) == sha(ROOT / "client/rpcs3" / relative), "partial profile changed"
    for relative in ("dev_hdd0/game/NPUB31202", "dev_hdd0/home/00000001/exdata", "dev_flash", "cache"):
        (ROOT / "client/rpcs3" / relative).mkdir(parents=True, exist_ok=True)
    client_mounts = old["client"]["Mounts"]
    caches = {}
    for target, relative in (("/run/client/rpcs3/cache", "guest"), ("/root/.cache/rpcs3", "xdg")):
        source = Path(next(row["Source"] for row in client_mounts if row["Destination"] == target))
        size = sum(p.stat().st_size for p in source.rglob("*") if p.is_file() and not p.is_symlink())
        if shutil.disk_usage(ROOT).free < 512 * 1024**2:
            raise RuntimeError("insufficient host space for binaries and bounded evidence")
        caches[target] = {"source": str(source), "copy": str(source), "bytes": size,
                          "mode": "exclusive released048 cache lease", "copied": False,
                          "ordinary_owned_runtime_cache_writes_expected": True}
    if native_writers():
        raise RuntimeError("native writer appeared during cache copy")
    for role in NAMES:
        stopped(inspect(old[role]["Id"]))

    # The profile already belongs to released RPCN row3. Keep its identity and
    # secrets private; align only the owned fixture's account display name.
    rpcn = yaml.safe_load((ROOT / "client/rpcs3/rpcn.yml").read_text())
    npid = rpcn["NPID"]
    if not isinstance(npid, str) or not 3 <= len(npid) <= 16:
        raise RuntimeError("qualified row3 RPCN name required")
    source_sha = sha(SOURCE_DB)
    source = sqlite3.connect(f"file:{SOURCE_DB}?mode=ro", uri=True)
    db_path = ROOT / "server/server.sqlite"
    database = sqlite3.connect(db_path)
    source.backup(database)
    source.close()
    if sha(SOURCE_DB) != source_sha:
        raise RuntimeError("original Count source changed during backup")
    row = database.execute("SELECT id,parent_key_hex,selected_character_id,display_name FROM accounts").fetchall()
    if len(row) != 1 or row[0][:3] != ("pair-leader", "400000001abad13f", "pair-leader:generated-destination:titan-light8"):
        raise RuntimeError("exact single-account Count source required")
    name_before = row[0][3]
    database.execute("UPDATE accounts SET display_name=?,updated_at=? WHERE id=?",
                     (npid, datetime.now(timezone.utc).isoformat(), "pair-leader"))
    database.commit()
    assert database.execute("SELECT display_name FROM accounts WHERE id='pair-leader'").fetchone()[0] == npid
    assert database.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
    database.close()

    (ROOT / "prepare-client009.sh").write_text("""#!/bin/bash
set -euo pipefail
mkdir -p /tmp/runtime-root
chmod 700 /tmp/runtime-root
export XDG_RUNTIME_DIR=/tmp/runtime-root
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/setup/xvfb009.log 2>&1 &
exec sleep infinity
""")
    (ROOT / "start-server009.sh").write_text("""#!/bin/bash
set -euo pipefail
ip address add 172.30.234.11/24 dev eth0
ip address add 172.30.234.12/24 dev eth0
exec /run/bin/server009 serve -insecure-local-auth -changelog-git-dir "" \\
 -db /run/server/server.sqlite -seed none \\
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \\
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \\
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -metrics "" \\
 >/run/evidence/server/stdout009.log 2>&1
""")
    (ROOT / "start-client009.sh").write_text("""#!/bin/bash
set -euo pipefail
cd /run
python3 /run/tools/rpcs3ctl.py status
python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 \\
 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \\
 --wait-pine 30 --log /run/evidence/client/stdout009.log
""")
    for name in ("prepare-client009.sh", "start-server009.sh", "start-client009.sh"):
        (ROOT / name).chmod(0o755)
    containers = {}
    for role, name in NAMES.items():
        spec = old[role]
        args = ["docker", "create", "--name", name, "--network", NETWORK,
                "--ip", "172.30.234.20" if role == "client" else "172.30.234.10",
                "--shm-size", str(spec["HostConfig"]["ShmSize"]), "--entrypoint", "/bin/bash"]
        for capability in spec["HostConfig"].get("CapAdd") or []:
            args.extend(["--cap-add", capability])
        if role == "client":
            args.extend(["--gpus", "all"])
            for device in spec["HostConfig"]["Devices"]:
                args.extend(["--device", device["PathOnHost"] + ":" + device["PathInContainer"] + ":" + device["CgroupPermissions"]])
        for key, value in (spec["HostConfig"].get("Tmpfs") or {}).items():
            args.extend(["--tmpfs", key + ":" + value])
        for value in spec["Config"]["Env"]:
            if value.startswith("PYTHONPATH="):
                value = "PYTHONPATH=/run/tools"
            args.extend(["--env", value])
        destinations = set()
        for mount in spec["Mounts"]:
            target = mount["Destination"]
            source_path = mount["Source"]
            if target == "/run":
                source_path = str(ROOT)
            elif target == "/run/evidence":
                source_path = str(EVIDENCE)
            elif target == "/run/server":
                source_path = str(ROOT / "server")
            elif target in caches:
                source_path = caches[target]["copy"]
            value = f"type=bind,src={source_path},dst={target}"
            if not mount["RW"]:
                value += ",readonly"
            args.extend(["--mount", value])
            destinations.add(target)
        if "/run/evidence" not in destinations:
            args.extend(["--mount", f"type=bind,src={EVIDENCE},dst=/run/evidence"])
        args.extend([spec["Image"], "/run/prepare-client009.sh" if role == "client" else "/run/start-server009.sh"])
        containers[role] = subprocess.check_output(args).decode().strip()
        created = inspect(containers[role])
        assert created["State"]["Status"] == "created" and created["State"]["Pid"] == 0
    device_records = []
    for device in old["client"]["HostConfig"]["Devices"]:
        path = device["PathOnHost"]
        stat = os.stat(path)
        device_records.append(dict(path=path, major=os.major(stat.st_rdev), minor=os.minor(stat.st_rdev)))
    receipt = {"status": "created_stopped_not_booted", "root": str(ROOT), "evidence": str(EVIDENCE),
               "containers": containers, "network": NETWORK, "namespace": 234, "RPCN_row": 3,
               "source_count_db_sha256": source_sha, "source_count_unchanged": sha(SOURCE_DB) == source_sha,
               "fixture_db_sha256_before_typed_access_prep": sha(db_path),
               "name_preflight": {"profile_name_length": len(npid), "profile_name_sha256": hashlib.sha256(npid.encode()).hexdigest(),
                                  "old_display_name_equal": name_before == npid, "fixture_display_name_matches_profile": True},
               "caches": caches, "explicit_devices": device_records,
               "source_containers_stopped": True, "cache_lease_authorized_by_root_and_ENV": True, "live_native_writers_before_and_after": [],
               "game_copies": 0, "no_source_profile_or_cache_mutations": True}
    (ROOT / "staging009.json").write_text(json.dumps(receipt, indent=2) + "\n")
    (EVIDENCE / "setup/staging009.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({key: receipt[key] for key in ("status", "root", "containers", "explicit_devices", "game_copies")}))


if __name__ == "__main__":
    main()
