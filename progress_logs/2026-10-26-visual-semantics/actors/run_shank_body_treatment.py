#!/usr/bin/env python3
"""Continue the settled full-health baseline after a prewrite guard fix."""
import json
from pathlib import Path
import subprocess
import time

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
OUTPUT = ROOT / "probe/b6b-body-window002"
GUEST = "/run/evidence/probe/b6b-body-window002"
CLIENT = "d1-visual-semantics-actors-20261026-client"
PREFIX = ["docker", "exec", "-e", "DISPLAY=:99", "-e",
          "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", "-e",
          "XDG_CONFIG_HOME=/run/client", CLIENT, "python3"]
COMMON = ["--pid", "131231", "--guardian", "1023115274"]


def run(command, label):
    print(label, flush=True)
    with (OUTPUT / (label + ".stdout")).open("x") as stream:
        subprocess.run(command, stdout=stream, stderr=subprocess.STDOUT,
                       check=True, timeout=65)


def main():
    original = json.loads((OUTPUT / "original/manifest.json").read_text())
    owner = original["targets"]["28"]["binding"]["entity_owner"]
    cohort = PREFIX + ["/run/evidence/tools/shank_body_cohort.py"]
    tape = ["python3", str(ROOT / "tools/actor_visual_tape.py"),
            *COMMON, "--expected-owner", "0x" + owner]
    run(cohort + ["lower", *COMMON, "--baseline", GUEST + "/original/manifest.json",
                  "--output-dir", GUEST + "/B-half003"], "lower-body-fixed")
    time.sleep(2)
    run(tape + ["--output-dir", str(OUTPUT / "B-half-tape")], "tape-half")
    run(cohort + ["restore", *COMMON, "--baseline", GUEST + "/B-half003/manifest.json",
                  "--output-dir", GUEST + "/A-restored"], "restore-body")
    time.sleep(2)
    run(tape + ["--output-dir", str(OUTPUT / "A-restored-tape")], "tape-restored")
    with (OUTPUT / "completed.json").open("x") as stream:
        json.dump({"status": "completed_for_review", "guardian": 1023115274,
                   "session": "activity-3f563ee1-7b4f-4d9a-93a3-198e87f75ddd",
                   "selected_owner": owner, "finished": time.time(),
                   "scope": "Eight same-archetype Body fractions; no isolated actor-ID bar claim."},
                  stream, indent=2)
    print("Body A/B/A complete; no further controller action scheduled.", flush=True)


if __name__ == "__main__":
    main()
