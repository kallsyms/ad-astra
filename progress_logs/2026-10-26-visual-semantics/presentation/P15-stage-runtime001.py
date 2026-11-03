#!/usr/bin/env python3
"""Create separate stopped253 Results containers from the released observer recipe."""

import copy
import hashlib
import http.client
import json
from pathlib import Path
import shutil
import socket
import subprocess
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/results-team001")
EVIDENCE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/results-team001/runtime001")
NETWORK = "d1-presentation-results-team001"
CLIENT = "d1-presentation-results-team001-client"
SERVER = "d1-presentation-results-team001-server"
OLD = "85cc97f822fc8d5e2fbb044241947086465347b7b5a2df3d63a4f7182259216e"


class DockerConnection(http.client.HTTPConnection):
    def __init__(self):
        super().__init__("localhost")

    def connect(self):
        self.sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        self.sock.connect("/var/run/docker.sock")


def api(path, body):
    connection = DockerConnection()
    connection.request("POST", "/v1.45/" + path, json.dumps(body), {"Content-Type": "application/json"})
    reply = connection.getresponse()
    value = reply.read().decode()
    if reply.status not in (200, 201):
        raise RuntimeError("Docker create refused: " + str(reply.status) + " " + value)
    return json.loads(value)


def inspect(name):
    return json.loads(subprocess.check_output(["docker", "inspect", name], text=True))[0]


def mount(source, target, readonly=False):
    return {"Type": "bind", "Source": str(source), "Target": target, "ReadOnly": readonly,
            "BindOptions": {"Propagation": "rprivate"}}


def main():
    old = inspect(OLD)
    assert not old["State"]["Running"] and old["State"]["Pid"] == 0
    binary = ROOT / "server/d1-v2-server-results-team001"
    assert hashlib.sha256(binary.read_bytes()).hexdigest() == "01c751d96d90d5bd254f7b0d4b3eb574f87dd7c0735b60e6d93a9803092230c4"
    networks = json.loads(subprocess.check_output(["docker", "network", "inspect", *subprocess.check_output(
        ["docker", "network", "ls", "-q"], text=True).split()], text=True))
    assert not any(config.get("Subnet") == "172.30.253.0/24" for row in networks for config in (row["IPAM"].get("Config") or []))
    subprocess.run(["docker", "network", "create", "--driver", "bridge", "--subnet", "172.30.253.0/24", NETWORK], check=True, capture_output=True)
    source_config = ROOT / "source"
    for name in ("configuration-source001.json", "native-source-windows001.json"):
        shutil.copyfile(source_config / name, ROOT / "client-root" / name)
    # Keep source inputs under a distinct read-only mount for both consumers.
    client_mounts = []
    replacements = {"/run": ROOT / "client-root", "/run/evidence": EVIDENCE,
                    "/root/.cache/rpcs3": ROOT / "host-cache",
                    "/run/client/rpcs3/cache": ROOT / "client-root/client/rpcs3/cache",
                    "/run/client/rpcs3/dev_hdd1": ROOT / "client-root/client/rpcs3/dev_hdd1"}
    for item in old["Mounts"]:
        client_mounts.append(mount(replacements.get(item["Destination"], item["Source"]), item["Destination"], not item["RW"]))
    client_mounts.extend([mount(source_config, "/run/source", True),
                          mount(ROOT / "client-root/local-tools", "/run/local-tools", True)])
    client_config = copy.deepcopy(old["Config"])
    client_config.update(Hostname=CLIENT, Image=old["Image"], Cmd=["/run/prepare-client.sh"], Labels={"d1.visual.owner": "presentation-results-team001"})
    env = dict(value.split("=", 1) for value in client_config.get("Env", []))
    env.update(XDG_CONFIG_HOME="/run/client", DISPLAY=":99", RPCS3_RUNTIME_LOG="/run/client/rpcs3/RPCS3.log",
               QT_QPA_PLATFORM_PLUGIN_PATH="/usr/plugins/platforms", PYTHONPATH="/run/tools:/run/local-tools",
               NVIDIA_VISIBLE_DEVICES="all", NVIDIA_DRIVER_CAPABILITIES="all")
    client_config["Env"] = [key + "=" + value for key, value in env.items()]
    client_host = copy.deepcopy(old["HostConfig"])
    client_host.update(NetworkMode=NETWORK, Mounts=client_mounts, Binds=None, RestartPolicy={"Name": "no", "MaximumRetryCount": 0})
    client_config.update(HostConfig=client_host, NetworkingConfig={"EndpointsConfig": {NETWORK: {"IPAMConfig": {"IPv4Address": "172.30.253.20"}}}})
    client_id = api("containers/create?name=" + CLIENT, client_config)["Id"]

    previous_server = inspect("d1-equipment-publicslots004-server")
    old_root = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001")
    shutil.copyfile(old_root / "configure_addresses.py", ROOT / "configure_addresses.py")
    script = '''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.253.11 172.30.253.12
cd /run/server
TRACE_DIR=/run/evidence/server/trace001
test -f /run/server/server.sqlite
mkdir -- "$TRACE_DIR"
exec /run/server/d1-v2-server-results-team001 serve -insecure-local-auth -db /run/server/server.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.30.253.10:10000 -bap-activity 172.30.253.10:30001 -stun 172.30.253.11:3478,172.30.253.11:3074 -stun-alternate-ip 172.30.253.12 -world-udp 172.30.253.10:3074 -content-base-url http://172.30.253.10:8080/retail/v1 -trace-dir "$TRACE_DIR" -seed none -local-account-bindings /run/server/bindings.json -metrics "" -changelog-git-dir ""
'''
    (ROOT / "start-server.sh").write_text(script)
    server_mounts = [mount(ROOT, "/run"), mount(EVIDENCE, "/run/evidence")]
    cert = next(item for item in previous_server["Mounts"] if item["Destination"] == "/run/certs")
    server_mounts.append(mount(cert["Source"], "/run/certs", True))
    server_config = copy.deepcopy(previous_server["Config"])
    server_config.update(Hostname=SERVER, Image=previous_server["Image"], Cmd=["/run/start-server.sh"], Labels={"d1.visual.owner": "presentation-results-team001"})
    server_host = copy.deepcopy(previous_server["HostConfig"])
    server_host.update(NetworkMode=NETWORK, Mounts=server_mounts, Binds=None, RestartPolicy={"Name": "no", "MaximumRetryCount": 0})
    server_config.update(HostConfig=server_host, NetworkingConfig={"EndpointsConfig": {NETWORK: {"IPAMConfig": {"IPv4Address": "172.30.253.10"}}}})
    server_id = api("containers/create?name=" + SERVER, server_config)["Id"]
    actual = [inspect(identifier) for identifier in (client_id, server_id)]
    assert all(row["State"]["Status"] == "created" and row["State"]["Pid"] == 0 for row in actual)
    assert {item["PathOnHost"] for item in actual[0]["HostConfig"]["Devices"]} == {
        "/dev/nvidia0", "/dev/nvidiactl", "/dev/nvidia-modeset", "/dev/nvidia-uvm", "/dev/nvidia-uvm-tools"}
    report = {"time_unix": time.time(), "network": NETWORK, "RPCN_row": 5, "namespace": 253,
              "containers": [{"name": row["Name"], "id": row["Id"], "image": row["Image"],
                              "state": row["State"]["Status"], "pid": 0,
                              "devices": row["HostConfig"]["Devices"], "memory": row["HostConfig"]["Memory"],
                              "shm": row["HostConfig"]["ShmSize"], "mounts": row["HostConfig"]["Mounts"]} for row in actual],
              "runtime_started": False, "unrelated_live_subject_untouched": True,
              "binary_sha256": hashlib.sha256(binary.read_bytes()).hexdigest()}
    (ROOT / "runtime-staging001.json").write_text(json.dumps(report, indent=2) + "\n")
    print(json.dumps({key: report[key] for key in ("network", "RPCN_row", "namespace", "runtime_started", "binary_sha256")}))
    print(json.dumps([{"name": row["name"], "id": row["id"], "state": row["state"]} for row in report["containers"]]))


if __name__ == "__main__":
    main()
