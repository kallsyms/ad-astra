"""Sole-owner standard rpcs3ctl controller for the explicitly leased pair."""

import argparse
import fcntl
import hashlib
import json
from pathlib import Path
import socket
import sqlite3
import subprocess
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity/paired-public-inspect436c")
IMAGE = "sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328"


def inspect(cid):
    return json.loads(subprocess.check_output(["docker", "inspect", cid]))[0]


def metadata(role):
    receipt = json.loads((ROOT / "staged436.json").read_text())
    expected = receipt["containers"][role]
    actual = inspect(expected["id"])
    assert actual["Id"] == expected["id"] and actual["Image"] == IMAGE
    assert actual["Created"] == expected["created"]
    assert actual["Config"]["Labels"]["d1.owner"] == "visual_identity_completion"
    assert actual["Config"]["Labels"]["d1.trial"] == "public-inspect436"
    assert actual["Config"]["Labels"]["d1.role"] == role
    root_mount = next(m for m in actual["Mounts"] if m["Destination"] == "/run")
    assert root_mount["Source"] == str((ROOT / role).resolve())
    return actual


def identity_guard():
    leases = json.loads((ROOT / "leases436.json").read_text())
    bindings = json.loads((ROOT / "server/bindings.json").read_text())
    assert bindings == {v["client_ip"]: v["account"] for v in leases.values()}
    assert len(bindings) == 2 and len(set(bindings.values())) == 2
    result = {}
    connection = sqlite3.connect("file:" + str(ROOT / "server/working.sqlite") + "?mode=ro", uri=True)
    try:
        for role, lease in leases.items():
            profile = ROOT / role / "client/rpcs3/rpcn.yml"
            assert hashlib.sha256(profile.read_bytes()).hexdigest() == lease["rpcn_profile_sha256"]
            row = connection.execute("SELECT a.parent_key_hex,c.runtime_key_hex,a.display_name "
                                     "FROM accounts a JOIN characters c ON c.id=a.selected_character_id "
                                     "WHERE a.id=?", (lease["account"],)).fetchone()
            assert row[:2] == (lease["parent_key_hex"], lease["character_key_hex"])
            assert hashlib.sha256(row[2].encode()).hexdigest() == lease["provider_label_sha256"]
            assert connection.execute("SELECT count(*) FROM accounts WHERE lower(display_name)=lower(?)",
                                      (row[2],)).fetchone()[0] == 1
            actual = metadata(role)
            assert actual["NetworkSettings"]["Networks"]["d1-identity-public-inspect436"]["IPAddress"] in ("", lease["client_ip"])
            assert actual["HostConfig"]["DeviceRequests"][0]["Count"] == -1
            result[role] = {"account": lease["account"], "parent": row[0], "character": row[1],
                            "rpcn_profile_sha256": lease["rpcn_profile_sha256"], "client_ip": lease["client_ip"]}
    finally:
        connection.close()
    return result


def execute(role, command, timeout=45):
    actual = metadata(role)
    assert actual["State"]["Running"]
    environment = [] if role == "server" else ["env", "XDG_RUNTIME_DIR=/tmp/runtime-root"]
    completed = subprocess.run(["docker", "exec", actual["Id"], *environment, *command],
                               capture_output=True, text=True, timeout=timeout)
    event = {"time": time.time(), "role": role, "command": command,
             "exit": completed.returncode, "stdout": completed.stdout, "stderr": completed.stderr}
    with (ROOT / "controller-journal436.jsonl").open("a") as stream:
        stream.write(json.dumps(event) + "\n")
    print(json.dumps(event))
    assert completed.returncode == 0
    return completed.stdout


def server_ready():
    actual = metadata("server")
    assert actual["State"]["Running"] and actual["State"]["Pid"] > 0
    code = """import json,socket
def listeners(path,state):
 rows=[]
 for line in open(path).read().splitlines()[1:]:
  f=line.split()
  if f[3]!=state:continue
  address,port=f[1].split(':')
  raw=bytes.fromhex(address)
  if len(raw)==4:address=socket.inet_ntoa(raw[::-1])
  else:address=socket.inet_ntop(socket.AF_INET6,b''.join(raw[i:i+4][::-1] for i in range(0,16,4)))
  rows.append([address,int(port,16)])
 return rows
tcp=listeners('/proc/net/tcp','0A')+listeners('/proc/net/tcp6','0A');udp=listeners('/proc/net/udp','07')
assert all(any(p==port and a in ['0.0.0.0','::','172.31.180.10'] for a,p in tcp) for port in [8080,8443,10000,30001])
assert all(pair in udp for pair in [['172.31.180.10',3074],['172.31.180.11',3074],['172.31.180.11',3478]])
print(json.dumps({'tcp':tcp,'udp':udp,'ready':True}))
"""
    return json.loads(execute("server", ["python3", "-c", code]))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("role", choices=("subject", "observer", "server"))
    parser.add_argument("action", choices=("guard", "start-display", "start-server", "ready", "start-game", "ctl"))
    parser.add_argument("arguments", nargs=argparse.REMAINDER)
    args = parser.parse_args()
    with (ROOT / ("control-" + args.role + ".lock")).open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        if args.action == "guard":
            print(json.dumps({"identity_guard": identity_guard(), "mode": "explicit local IP binding; not authentication"}))
            return
        if args.action == "ready":
            assert args.role == "server"
            server_ready()
            return
        if args.action in ("start-display", "start-server"):
            identity_guard()
            actual = metadata(args.role)
            assert not actual["State"]["Running"] and actual["State"]["Pid"] == 0
            assert (args.role == "server") == (args.action == "start-server")
            subprocess.run(["docker", "start", actual["Id"]], check=True)
            return
        assert args.role != "server"
        if args.action == "start-game":
            identity_guard()
            server_ready()
            status = json.loads(execute(args.role, ["python3", "/run/tools/rpcs3ctl.py", "status"]))
            assert not status.get("processes") and status.get("tracked_pid") is None
            execute(args.role, ["/bin/bash", "/run/start436.sh"], timeout=90)
            return
        command = args.arguments
        assert command and command[0] != "start", "use guarded start-game"
        if command[0] in ("flow", "screenshot", "cursor"):
            assert "--full-screen" in command, "dedicated Xvfb requires explicit full-screen"
        execute(args.role, ["python3", "/run/tools/rpcs3ctl.py", *command], timeout=90)


if __name__ == "__main__":
    main()
