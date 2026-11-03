#!/usr/bin/env python3
"""Start only the prepared fallback003 trial, stopping at every failed step."""

import subprocess


SERVER = "d1-visual-semantics-environment-20261026-server"
CLIENT = "d1-visual-semantics-environment-20261026-client"
PREFLIGHT = (
    "/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/"
    "spawn-slice-fallback-qualification-003/setup/preflight.py"
)


def start_trial(run=subprocess.run):
    run(["python3", PREFLIGHT], check=True)
    run(["docker", "start", SERVER], check=True)
    status = run(
        ["docker", "inspect", "--format", "{{.State.Running}}", SERVER],
        check=True, text=True, capture_output=True,
    )
    if status.stdout.strip() != "true":
        raise RuntimeError("owned server did not remain running; client start refused")
    run([
        "docker", "exec", "-e", "XDG_CONFIG_HOME=/run/client", "-e", "DISPLAY=:99",
        "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log",
        CLIENT, "bash", "/run/start-game.sh",
    ], check=True)


if __name__ == "__main__":
    start_trial()
