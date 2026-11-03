#!/usr/bin/env python3
"""Create two stopped, isolated XP-policy containers from the clean062 recipe.

Only this owned233 successor is written. Profiles/caches/binaries/media and the
NVIDIA driver cache are RAM-backed; the common DB and journals are persistent.
"""

import hashlib
import json
from pathlib import Path
import subprocess


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/combat-xp1417")
RAM = Path("/run/user/1000/d1-combat-xp1417-233")
EVIDENCE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/combat-xp1417/evidence")
NETWORK = "d1-visual-semantics-saber-phase005"
IMAGE = "sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328"


def run(argv):
    return subprocess.check_output(argv, text=True).strip()


def script(path, body):
    path.write_text(body)
    path.chmod(0o700)


def common_flags(row):
    config = row["HostConfig"]
    result = ["--runtime", config["Runtime"], "--shm-size", str(config["ShmSize"])]
    for key, flag in (("CapAdd", "--cap-add"), ("CapDrop", "--cap-drop"),
                      ("SecurityOpt", "--security-opt"), ("ExtraHosts", "--add-host")):
        for value in config.get(key) or []:
            result += [flag, value]
    if row["Config"].get("User"):
        result += ["--user", row["Config"]["User"]]
    return result


def mount(argv, source, destination, writable=True):
    argv += ["-v", f"{source}:{destination}" + ("" if writable else ":ro")]


def main():
    assert not (ROOT / "staging1420.json").exists()
    client = json.loads((ROOT / "donor-client-inspect.private.json").read_text())
    server = json.loads((ROOT / "donor-server-inspect.private.json").read_text())
    for donor in (client, server):
        current = json.loads(run(["docker", "inspect", donor["Id"]]))[0]
        assert current["Image"] == IMAGE
        assert not current["State"]["Running"] and current["State"]["Pid"] == 0
    network = json.loads(run(["docker", "network", "inspect", NETWORK]))[0]
    assert network["Containers"] == {}, "233 network still has an active owner"
    assert client["HostConfig"]["DeviceRequests"]
    assert len(client["HostConfig"]["Devices"]) == 5
    assert hashlib.sha256((ROOT / "server/common1417.sqlite").read_bytes()).hexdigest() == (
        "f37c3cbe99273a7b74adda43b4a2542c3c9e16beeb351b11ded7555ec17ee5e1")
    client_env = dict(value.split("=", 1) for value in client["Config"]["Env"])
    client_env.update(json.loads((ROOT / "runtime-environment001.json").read_text()))
    client_env["PYTHONPATH"] = client_env.get("PYTHONPATH", "/run/tools") + ":/run/private"
    environment = ROOT / "runtime-environment1420.private.json"
    environment.write_text(json.dumps(client_env, indent=2) + "\n")
    environment.chmod(0o600)
    result = {"id": "P40-staging1420", "native_started": False, "legs": {}}
    for leg in ("A", "B"):
        data = RAM / leg
        for name in ("state", "media"):
            (data / name).mkdir(exist_ok=False)
        private = data / "private"
        for required in ("P12-direct-wrapper-read192.py", "read_binding001.py",
                         "P39-source-readiness794.py", "P40-route-no-attack011.json",
                         "P40-known-route1412.py", "P40-one-burst1413.py"):
            assert (private / required).is_file(), required
        assert (data / "client/rpcs3/dev_hdd1").is_dir()
        assert hashlib.sha256((ROOT / leg / "server/working.sqlite").read_bytes()).hexdigest() == (
            "f37c3cbe99273a7b74adda43b4a2542c3c9e16beeb351b11ded7555ec17ee5e1")
        script(ROOT / f"prepare-client-{leg}.sh", f'''#!/bin/bash
set -euo pipefail
ulimit -s 65536
mkdir -p /etc/vulkan/icd.d
cp /run/nvidia_icd.json /etc/vulkan/icd.d/nvidia_icd.json
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/client/xvfb.log 2>&1 &
for i in {{1..30}}; do xdpyinfo >/dev/null 2>&1 && break; sleep .2; done
matchbox-window-manager -use_titlebar no >/run/evidence/client/wm.log 2>&1 &
python3 -c 'import PIL,yaml'
python3 /run/tools/rpcs3ctl.py enable-ipc >/run/evidence/setup/ipc.json
python3 /run/tools/rpcs3ctl.py network --d1-server-ip 172.30.233.50 --d1-stun-ip 172.30.233.51 >/run/evidence/setup/network.json
python3 /run/tools/rpcs3ctl.py discover >/run/evidence/setup/discover.json
python3 /run/tools/rpcs3ctl.py status >/run/evidence/setup/preboot-status.json
exec sleep infinity
''')
        script(ROOT / f"start-server-{leg}.sh", '''#!/bin/bash
set -euo pipefail
python3 /run/configure_addresses.py 172.30.233.51 172.30.233.52
exec /run/bin/server serve -insecure-local-auth -seed none -db /run/server/working.sqlite -local-account-bindings /run/server/bindings.json -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.30.233.50:10000 -bap-activity 172.30.233.50:30001 -stun 172.30.233.51:3478,172.30.233.51:3074 -stun-alternate-ip 172.30.233.52 -world-udp 172.30.233.50:3074 -content-base-url http://172.30.233.50:8080/retail/v1 -trace-dir /run/evidence/server/traces -metrics "" -changelog-git-dir "" >/run/evidence/server/stdout.log 2>&1
''')
        server_args = ["docker", "create", "--name", f"d1-presentation-xp1417-{leg}-server",
                       "--network", NETWORK, "--ip", "172.30.233.50", "--entrypoint", "/bin/bash"]
        server_args += common_flags(server)
        for value in server["Config"]["Env"]:
            server_args += ["-e", value]
        mount(server_args, ROOT, "/run")
        mount(server_args, ROOT / leg / "server", "/run/server")
        mount(server_args, data / "bin", "/run/bin", False)
        mount(server_args, EVIDENCE / leg, "/run/evidence")
        for original in server["Mounts"]:
            if original["Destination"] == "/run/certs":
                mount(server_args, original["Source"], original["Destination"], False)
        server_args += [IMAGE, f"/run/start-server-{leg}.sh"]
        server_id = run(server_args)
        client_args = ["docker", "create", "--name", f"d1-presentation-xp1417-{leg}-client",
                       "--network", NETWORK, "--ip", "172.30.233.20", "--entrypoint", "/bin/bash"]
        client_args += common_flags(client)
        client_args += ["--gpus", "all"]
        for device in client["HostConfig"]["Devices"]:
            client_args += ["--device", f'{device["PathOnHost"]}:{device["PathInContainer"]}:{device["CgroupPermissions"]}']
        for key, value in client_env.items():
            client_args += ["-e", key + "=" + value]
        for source, destination, writable in (
            (ROOT, "/run", True), (data / "client", "/run/client", True),
            (data / "cache", "/root/.cache/rpcs3", True),
            (data / "glcache", "/root/.cache/nvidia", True),
            (data / "tmp", "/tmp", True), (data / "tools", "/run/tools", False),
            (private, "/run/private", False), (private, "/run/observer", False),
            (ROOT / "local-tools", "/run/local-tools", False),
            (data / "state", "/run/.d1", True), (data / "media", "/run/media", True),
            (EVIDENCE / leg, "/run/evidence", True),
        ):
            mount(client_args, source, destination, writable)
        for original in client["Mounts"]:
            if not original["RW"] and original["Destination"] not in ("/run/observer", "/run/tools"):
                mount(client_args, original["Source"], original["Destination"], False)
        client_args += [IMAGE, f"/run/prepare-client-{leg}.sh"]
        client_id = run(client_args)
        inspected = json.loads(run(["docker", "inspect", client_id, server_id]))
        for row in inspected:
            assert row["State"]["Pid"] == 0 and not row["State"]["Running"]
            for volume in row["Mounts"]:
                assert "filter-program062" not in volume["Source"], "retained private donor mount"
        assert inspected[0]["HostConfig"]["DeviceRequests"]
        assert len(inspected[0]["HostConfig"]["Devices"]) == 5
        assert next(m for m in inspected[1]["Mounts"] if m["Destination"] == "/run/server")["Source"] == str(ROOT / leg / "server")
        for kind, row in zip(("client", "server"), inspected):
            (ROOT / f"inspect-{leg}-{kind}1420.private.json").write_text(json.dumps(row, indent=2) + "\n")
        result["legs"][leg] = {"client": client_id, "server": server_id,
                              "binary_sha256": hashlib.sha256((data / "bin/server").read_bytes()).hexdigest(),
                              "create_argv": {"client": client_args, "server": server_args}}
    (ROOT / "staging1420.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"id": result["id"], "native_started": False,
                      "legs": {leg: {key: value for key, value in data.items() if key != "create_argv"}
                               for leg, data in result["legs"].items()}}, indent=2))


if __name__ == "__main__":
    main()
