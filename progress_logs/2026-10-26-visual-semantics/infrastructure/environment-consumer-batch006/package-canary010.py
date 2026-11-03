"""Bounded actual-image startup/CLI checks; never boot RPCS3 or a game server."""

import hashlib
import json
from pathlib import Path
import subprocess

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/environment-tower-state009")
SERVER = "sha256:31551adaf068c1fc45797ad85a9f79e3343d13aea7401546c7d5458ba7008be7"
CLIENT = "sha256:95d8b5fcc04a0d74f57ef2c4487a76ac3f14bf2de4e91720e7c9107e4c83f19a"
BINARY_HASH = "7a1819aed6db8d084015973cb57a61d0b45a424cf86dc53c4a071a39ebd5c9b5"


def main():
    assert hashlib.sha256((ROOT / "bin/server008").read_bytes()).hexdigest() == BINARY_HASH
    manifest = json.loads((ROOT / "tools-input009.json").read_bytes())
    for row in manifest["files"]:
        data = (ROOT / row["path"]).read_bytes()
        assert len(data) == row["bytes"] and hashlib.sha256(data).hexdigest() == row["sha256"]
    evidence = ROOT / "canary010"
    evidence.mkdir()
    checks = []
    for label, phase, expected in [("A", "A", 0), ("B", "B", 0), ("A2", "A2", 0),
                                   ("invalid", "later", 2), ("empty", "", 2)]:
        command = ["docker", "run", "--rm", "--network", "none", "--entrypoint", "/run/bin/server008",
                   "--env", "D1_COLD_TOWER_PHASE=" + phase,
                   "--mount", f"type=bind,source={ROOT}/bin/server008,target=/run/bin/server008,readonly",
                   SERVER, "serve", "-h"]
        result = subprocess.run(command, capture_output=True, timeout=30)
        (evidence / f"server-{label}.log").write_bytes(result.stdout + result.stderr)
        assert result.returncode == expected, (label, result.returncode)
        if expected:
            assert b"unknown finite cold Tower phase" in result.stderr
        checks.append({"name": "actual server process init " + label, "returncode": result.returncode,
                       "expected_returncode": expected, "log": f"server-{label}.log"})
    command = ["docker", "run", "--rm", "--network", "none", "--gpus", "all",
               "--env", "RPCS3_BIN=/run/bin/rpcs3", "--env", "XDG_CONFIG_HOME=/run/client",
               "--entrypoint", "/bin/bash",
               "--mount", f"type=bind,source={ROOT}/tools,target=/run/tools,readonly",
               "--mount", f"type=bind,source={ROOT}/A/client,target=/run/client,readonly",
               "--mount", "type=bind,source=/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-position015/rpcs3,target=/run/bin/rpcs3,readonly",
               CLIENT, "-c", "\n".join([
                   "set -euo pipefail",
                   "python3 -c 'import PIL,yaml; import sys; sys.path.insert(0,\"/run/tools\"); import rpcs3ctl,rpcs3_mission_route,rpcs3_memory_drive'",
                   "python3 /run/tools/rpcs3ctl.py discover",
                   "python3 /run/tools/rpcs3ctl.py status",
                   "python3 /run/tools/rpcs3ctl.py flow --help",
                   "python3 /run/tools/rpcs3_mission_route.py validate /run/tools/input_examples/routes/tower_retrieve_ship.json",
               ])]
    result = subprocess.run(command, capture_output=True, timeout=30)
    (evidence / "client-cli.log").write_bytes(result.stdout + result.stderr)
    assert result.returncode == 0, result.stderr.decode()[-1000:]
    checks.append({"name": "actual client image imports/discover/stopped-status/flow-help/route-validation",
                   "returncode": result.returncode, "log": "client-cli.log"})
    pins = [{"path": p.name, "bytes": p.stat().st_size,
             "sha256": hashlib.sha256(p.read_bytes()).hexdigest()} for p in sorted(evidence.glob("*.log"))]
    result = {"id": "cold-tower-actual-image-canary010", "status": "PASS", "checks": checks,
              "server_image": SERVER, "client_image": CLIENT, "binary_sha256": BINARY_HASH,
              "tools_files_verified": len(manifest["files"]), "log_pins": pins,
              "scope": "Ephemeral network-none canary containers removed; no RPCS3 boot, game-server listener, DB write, controller input, live profile/cache mount or treatment."}
    output = ROOT / "package-canary010.json"
    with output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"status": "PASS", "checks": len(checks), "tools_verified": len(manifest["files"])}))


if __name__ == "__main__":
    main()
