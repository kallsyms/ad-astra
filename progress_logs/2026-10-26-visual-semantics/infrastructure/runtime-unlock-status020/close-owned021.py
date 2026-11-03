"""Stop only the exact cold-leg CIDs recorded by the offline package manifest."""

import argparse
import json
from pathlib import Path
import subprocess

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/environment-crota-availability021")


def inspect(cid):
    return json.loads(subprocess.check_output(["docker", "inspect", cid], text=True))[0]


def checked(record, actual, phase):
    assert actual["Id"] == record["cid"] and actual["Created"] == record["created"]
    assert actual["Image"] == record["image"]
    labels = actual["Config"]["Labels"]
    assert labels["org.d1.trial"] == "environment-crota-availability021" and labels["org.d1.phase"] == phase
    assert any(m["Source"] == str(ROOT / phase) and m["Destination"] == "/run" for m in actual["Mounts"])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--phase", choices=("A", "B", "A2"), required=True)
    args = parser.parse_args()
    phase = args.phase
    manifest = json.loads((ROOT / f"runtime-package-{phase}021.json").read_text())
    records = manifest["containers"]
    actual = {r["role"]: inspect(r["cid"]) for r in records}
    for record in records:
        checked(record, actual[record["role"]], phase)
    start = ROOT / phase / "evidence/runtime-start021.json"
    if start.exists():
        started = json.loads(start.read_text())
        for role, expected in started.items():
            assert actual[role]["Id"] == expected["cid"]
            assert actual[role]["State"]["StartedAt"] == expected["started_at"]
    commands = []
    client = actual["client"]
    if client["State"]["Running"]:
        for args in (("pad", "clear", "--all"), ("stop",), ("status",)):
            command = ["docker", "exec", client["Id"], "python3", "/run/tools/rpcs3ctl.py", *args]
            try:
                result = subprocess.run(command, capture_output=True, timeout=25)
                commands.append({"action": list(args), "returncode": result.returncode,
                                 "stdout": result.stdout.decode(errors="replace"),
                                 "stderr": result.stderr.decode(errors="replace")})
            except subprocess.TimeoutExpired:
                commands.append({"action": list(args), "timeout_seconds": 25})
    # Native stop is attempted first; a failed PINE/helper never blocks closing
    # the exact owned namespace. No other container or host process is stopped.
    for record in records:
        now = inspect(record["cid"])
        checked(record, now, phase)
        if now["State"]["Running"]:
            subprocess.run(["docker", "stop", "-t", "5", record["cid"]], check=True,
                           capture_output=True, timeout=20)
    final = []
    for record in records:
        now = inspect(record["cid"])
        checked(record, now, phase)
        assert not now["State"]["Running"] and now["State"]["Pid"] == 0
        final.append({"role": record["role"], "cid": record["cid"], "state": now["State"]})
    output = ROOT / phase / "evidence/runtime-closed021.json"
    with output.open("x") as stream:
        json.dump({"phase": phase, "standard_control_results": commands, "containers": final,
                   "source_profiles_caches_and_foreign_containers_touched": False}, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"phase": phase, "closed_exact_containers": len(final), "PID0": True}))


if __name__ == "__main__":
    main()
