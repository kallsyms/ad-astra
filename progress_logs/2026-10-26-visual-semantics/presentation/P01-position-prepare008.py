#!/usr/bin/env python3
"""Prepare only the approved stopped row4 Position fallback trial; never start its game."""
import hashlib
import json
from pathlib import Path
import sqlite3
import subprocess

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation")
BASE = ROOT / "server/visual-probe-position-008"
NORMAL = "d1-visual-semantics-presentation-20261026-server"
REFERENCE = "d1-visual-semantics-presentation-20261026-primary002-server"
NAME = "d1-visual-semantics-presentation-20261026-waypointposition008-server"
NETWORK = "d1-visual-semantics-presentation-20261026"
IP = "172.30.235.10"


def run(*args):
    return subprocess.check_output(args, text=True)


def digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def main():
    assert json.loads((BASE / "offline-position-check008.json").read_text())["status"] == "passed"
    assert json.loads((BASE / "batch-offline008.json").read_text())["status"] == "passed"
    reference = json.loads(run("docker","inspect",REFERENCE))[0]
    normal = json.loads(run("docker","inspect",NORMAL))[0]
    assert not reference["State"]["Running"] and not normal["State"]["Running"]
    source = ROOT / "server/rewards-stabilized-002.sqlite"
    assert digest(source) == "5950a336ad0b952764c0c2dce0e19f1954e40a6a865b8b37783fc61be1a4e480"
    assert digest(ROOT / "bin/d1-v2-server-rewards003") == "125a7850d9f784f1d51c857be6950e83d2ef0aac3795a4ab4ec621e4c7982928"
    destination = ROOT / "server/server-waypoint-position-008.sqlite"
    assert not destination.exists()
    with sqlite3.connect("file:"+str(source)+"?mode=ro",uri=True) as before, sqlite3.connect(destination) as after:
        before.backup(after)
        assert after.execute("pragma integrity_check").fetchone()[0] == "ok"
        assert not list(after.execute("pragma foreign_key_check"))
    assert digest(destination) == digest(source)
    script = (ROOT / "server/visual-probe-waypoint-map-004/start-server.sh").read_text()
    assert script.count("server-waypoint-map-004.sqlite") == 2 and script.count("traces-waypoint-map-004") == 1
    script = script.replace("server-waypoint-map-004.sqlite","server-waypoint-position-008.sqlite").replace("traces-waypoint-map-004","traces-waypoint-position-008")
    (BASE / "start-server.sh").write_text(script)
    game = (ROOT / "start-game.sh").read_text()
    assert game.count("baseline-restored-20261027-stdout.log") == 2
    (BASE / "start-game.sh").write_text(game.replace("baseline-restored-20261027-stdout.log","P01-waypoint-position008-stdout.log"))
    assert not (BASE / "request.json").exists()
    (BASE / "requests").mkdir()
    assert not Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/traces-waypoint-position-008").exists()
    # Only the owned stopped235 endpoint is released. No shared236/container is touched.
    run("docker","network","disconnect",NETWORK,NORMAL)
    try:
        details = json.loads(run("docker","network","inspect",NETWORK))[0]
        assert not any(row.get("IPv4Address","").startswith(IP+"/") for row in details["Containers"].values())
        config, host = reference["Config"], reference["HostConfig"]
        command = ["docker","create","--name",NAME,"--network",NETWORK,"--ip",IP,"--entrypoint","/bin/bash"]
        for mount in reference["Mounts"]:
            source_path = str(BASE) if mount["Destination"] == "/run/server/visual-probe-rewards-003" else mount["Source"]
            mode = "rw" if mount["RW"] else "ro"
            command.extend(["--volume",source_path+":"+mount["Destination"]+":"+mode])
        environment = BASE / '.private-environment008'
        assert not environment.exists()
        import os
        descriptor = os.open(environment, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
        with os.fdopen(descriptor, 'w') as stream:
            assert all('\n' not in value for value in config.get('Env') or [])
            stream.write('\n'.join(config.get('Env') or []) + '\n')
        command.extend(['--env-file', str(environment)])
        for value in host.get("CapAdd") or []:
            command.extend(["--cap-add",value])
        if config.get("User"):
            command.extend(["--user",config["User"]])
        command.extend([config["Image"],"/run/server/visual-probe-position-008/start-server.sh"])
        try:
            container_id = run(*command).strip()
        finally:
            environment.unlink()
    except Exception:
        run("docker","network","connect","--ip",IP,NETWORK,NORMAL)
        raise
    receipt = {"status":"prepared_stopped","container":NAME,"container_id":container_id,
               "source_container":REFERENCE,"normal_stopped_endpoint_detached":NORMAL,
               "ip":IP,"network":NETWORK,"binary_sha256":digest(ROOT / "bin/d1-v2-server-rewards003"),
               "source_fixture_sha256":digest(source),"disposable_db_sha256":digest(destination),
               "server_script_sha256":digest(BASE / "start-server.sh"),"game_script_sha256":digest(BASE / "start-game.sh"),
               "spec_changes":["unique name and startup script","fresh exact DB backup/trace refusal",
                               "owned request directory bind at compiled request path"],
               "request_pointer_present":False,"runtime_started":False}
    (BASE / "preparation.json").write_text(json.dumps(receipt,indent=2)+"\n")
    print(json.dumps(receipt))


if __name__ == "__main__":
    main()
