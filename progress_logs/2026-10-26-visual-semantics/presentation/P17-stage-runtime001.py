#!/usr/bin/env python3
"""Clone only the stopped owned253 recipe for a fixed typed entry trial."""

import copy
import hashlib
import http.client
import json
import os
from pathlib import Path
import shutil
import socket
import sqlite3
import subprocess
import time

import yaml

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/entry-team001")
OLD = ROOT.parent / "results-team001"
EVIDENCE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/entry-team001/runtime001")
NETWORK = "d1-presentation-results-team001"
BINARY_SHA = "03b95d59038db91ab099273b6c791ae3298667a7f64caf54ca5d4c2fdfd4f22a"


def inspect(name):
    return json.loads(subprocess.check_output(["docker", "inspect", name]))[0]


class Connection(http.client.HTTPConnection):
    def __init__(self):
        super().__init__("localhost")

    def connect(self):
        self.sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        self.sock.connect("/var/run/docker.sock")


def create(name, config):
    connection = Connection()
    connection.request("POST", "/v1.45/containers/create?name=" + name,
                       json.dumps(config), {"Content-Type": "application/json"})
    response = connection.getresponse()
    payload = response.read().decode()
    if response.status != 201:
        raise RuntimeError(f"owned container create refused: {response.status} {payload}")
    return json.loads(payload)["Id"]


def main():
    old = [inspect("d1-presentation-anomaly007-client"), inspect("d1-presentation-anomaly013-server")]
    assert all(not row["State"]["Running"] and row["State"]["Pid"] == 0 for row in old)
    assert old[0]["Id"] == "8a6d129ad3466ef86e477c3cd1bb40aeabba0f32837451f89858de57a4816aab"
    assert old[1]["Id"] == "551225e3c9208c0ad00ca47fcdf47d5199ff1a976d10e4a669825c3d3c9e154a"
    binary = ROOT / "server/d1-v2-server-entry001"
    assert hashlib.sha256(binary.read_bytes()).hexdigest() == BINARY_SHA
    if EVIDENCE.exists():
        refusal = EVIDENCE / "preflight/profile-copy-refusal001.json"
        assert refusal.exists() and not (ROOT / "server/server-entry001.sqlite").exists(), "Preserve prior trial evidence"
        assert not (ROOT / "runtime-staging001.json").exists()
    for relative in ("client", "server", "probe/requests", "native", "control", "preflight"):
        (EVIDENCE / relative).mkdir(parents=True, exist_ok=True)
    # The warm caches remain under the old owned path, with its writer stopped.
    # Copy the private configuration only; omit generated state and old logs.
    shutil.copytree(OLD / "client-root", ROOT / "client-root", dirs_exist_ok=True,
                    symlinks=True, ignore=shutil.ignore_patterns(
                        "cache", "dev_hdd1", "local-tools", ".d1", "tmp", "pulse", "._*",
                        "*.log", "*.log.gz", "*.log.*", "*.mp4", "*.png"))
    source = OLD / "server/input-count-fixture001.sqlite"
    assert hashlib.sha256(source.read_bytes()).hexdigest() == "ce5f75f65a929c4bd3c0e45dc99602d802a8d60d354ca7e44525083ba64bd631"
    destination = ROOT / "server/server-entry001.sqlite"
    assert not destination.exists()
    with sqlite3.connect(source) as before, sqlite3.connect(destination) as after:
        before.backup(after)
    own = yaml.safe_load((ROOT / "client-root/client/rpcs3/rpcn.yml").read_text())["NPID"]
    with sqlite3.connect(destination) as database:
        assert database.execute("SELECT count(*) FROM accounts WHERE id='pair-leader'").fetchone()[0] == 1
        database.execute("UPDATE accounts SET display_name=? WHERE id='pair-leader'", (own,))
        database.commit()
        assert database.execute("SELECT display_name FROM accounts WHERE id='pair-leader'").fetchone()[0] == own
        assert database.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
    for name in ("bindings.json",):
        shutil.copyfile(OLD / "server" / name, ROOT / "server" / name)
    shutil.copyfile(OLD / "configure_addresses.py", ROOT / "configure_addresses.py")
    starter = (OLD / "start-server013.sh").read_text()
    starter = starter.replace("trace013", "trace001").replace("d1-v2-server-anomaly013", "d1-v2-server-entry001")
    starter = starter.replace("server-anomaly013.sqlite", "server-entry001.sqlite")
    (ROOT / "start-server001.sh").write_text(starter)
    (ROOT / "start-server001.sh").chmod(0o755)
    for relative in ("client", "server", "probe", "probe/requests", "native", "control", "preflight"):
        canary = EVIDENCE / relative / ".writer-canary"
        with canary.open("x") as stream:
            stream.write("create\n")
        with canary.open("a") as stream:
            stream.write("append\n")
            stream.flush()
            os.fsync(stream.fileno())
        canary.unlink()
    for row in old:
        if NETWORK in row["NetworkSettings"]["Networks"]:
            subprocess.run(["docker", "network", "disconnect", NETWORK, row["Id"]], check=True)
    created = []
    for role, row in zip(("client", "server"), old):
        name = "d1-presentation-entry001-" + role
        config, host = copy.deepcopy(row["Config"]), copy.deepcopy(row["HostConfig"])
        config.update(Hostname=name, Image=row["Image"], Labels={"d1.visual.owner": "presentation-entry001"})
        config["Cmd"] = ["/run/prepare-client.sh"] if role == "client" else ["/run/start-server001.sh"]
        for mount in host["Mounts"]:
            target = mount["Target"]
            if target == "/run/evidence":
                mount["Source"] = str(EVIDENCE)
            elif target == "/run":
                mount["Source"] = str(ROOT / "client-root" if role == "client" else ROOT)
            elif target == "/run/source":
                mount["Source"] = str(ROOT / "source")
            elif target == "/run/local-tools":
                mount["Source"] = str(ROOT / "local-tools")
        host.update(NetworkMode=NETWORK, Binds=None, RestartPolicy={"Name": "no", "MaximumRetryCount": 0})
        address = "172.30.253.20" if role == "client" else "172.30.253.10"
        config.update(HostConfig=host, NetworkingConfig={"EndpointsConfig": {NETWORK: {"IPAMConfig": {"IPv4Address": address}}}})
        identifier = create(name, config)
        actual = inspect(identifier)
        assert actual["State"]["Pid"] == 0 and actual["State"]["Status"] == "created"
        created.append({"name": name, "id": identifier, "image": actual["Image"],
                        "mounts": actual["HostConfig"]["Mounts"], "devices": actual["HostConfig"]["Devices"]})
    receipt = {"id": "P17-runtime-staging001", "time_unix": time.time(), "containers": created,
               "namespace": 253, "RPCN_row": 5, "runtime_started": False,
               "profile_own_name_matches_disposable_DB": True, "original_fixture_sha256": hashlib.sha256(source.read_bytes()).hexdigest(),
               "DB_sha256": hashlib.sha256(destination.read_bytes()).hexdigest(), "binary_sha256": BINARY_SHA,
               "all_writer_canaries_passed": True, "warm_cache_owner_stopped": True,
               "other_live_subject_untouched": True}
    (ROOT / "runtime-staging001.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({key: value for key, value in receipt.items() if key != "containers"}))
    print(json.dumps([{"name": value["name"], "id": value["id"]} for value in created]))


if __name__ == "__main__":
    main()
