#!/usr/bin/env python3
"""One prearmed natural-death F34 comparison; no inputs or guest writes here."""
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation")
BASE = ROOT / "server/visual-probe-wipe-timer-001"
SPEC = importlib.util.spec_from_file_location("existing", ROOT / "server/visual-probe-rewards-003/P04-rewards-batch003.py")
HELPER = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(HELPER)
HELPER.BASE = BASE
HELPER.PREFIX = "P03-WIPE-TIMER-001"
HELPER.SERVER_SHA = "b36536a717efcbf1c30bacc4b65877854352e1e40ae739f35a2476a0079d6233"
HELPER.JOURNAL = BASE / "host-batch.jsonl"
BASELINE = "P03-WIPE-TIMER-001"
QUALIFICATION = "/run/server/visual-probe-wipe-timer-001/reader-qualification.json"


def native(mode, expected=20):
    started = time.time()
    arguments = ["python3", "/run/server/visual-probe-wipe-timer-001/P03-wipe-timer-reader001.py", mode,
                 "--qualification", QUALIFICATION,
                 "--expected", str(expected), "--seconds", "75"]
    try:
        result = json.loads(HELPER.docker(*arguments))
    except subprocess.CalledProcessError as error:
        HELPER.record("native_refusal", returncode=error.returncode, stdout=error.stdout[-6000:], stderr=error.stderr[-6000:])
        raise
    HELPER.record("native", mode=mode, expected=expected, started_unix=started, result=result)
    return result


def request(suffix, action, **extra):
    return HELPER.request(suffix, action, BASELINE, domain="hard_wipe", catalog="devils-lair", family=34,
                          sensor_name="hard_wipe_globals", field="/Timer/RemainingTicks" if action == "publish" else "",
                          deadline_unix_milli=int(time.time()*1000)+8000, **extra)


def run():
    known_b = False
    restored = False
    restoration_attempted = False
    try:
        native("wait")
        capture = request("capture", "capture")
        HELPER.record("captured_natural_checkpoint", result=capture)
        a = native("read")
        HELPER.screenshot("A-remaining20")
        # Cached holder readiness is native; original readability is reviewed
        # independently. A deficient original cannot establish a visual result.
        request("B-remaining10", "publish", value=10)
        known_b = True
        b = native("read", 10)
        for key in ("process", "flags", "sensor_handles"):
            if b[key] != a[key]:
                raise RuntimeError("held native binding/flags changed")
        if b["cache"]["status_root"] != a["cache"]["status_root"] or any(
                b["camera"][key] != a["camera"][key] for key in ("director", "address", "player_index", "camera_mode")):
            raise RuntimeError("held native holder or selected camera changed")
        if {k:v for k,v in b["timer"].items() if k != "remaining"} != {k:v for k,v in a["timer"].items() if k != "remaining"}:
            raise RuntimeError("other native timer member changed")
        HELPER.screenshot("B-remaining10")
        restoration_attempted = True
        request("A2-captured-restore", "restore")
        restored = True
        a2 = native("read")
        if a2["timer"] != a["timer"] or a2["flags"] != a["flags"] or a2["cache"]["status_root"] != a["cache"]["status_root"] or any(
                a2["camera"][key] != a["camera"][key] for key in ("director", "address", "player_index", "camera_mode")):
            raise RuntimeError("native captured restoration differs")
        HELPER.screenshot("A2-remaining20")
        HELPER.record("block_closed", explicit_restoration=True, inputs_sent=0, native_memory_writes=0,
                      limit="Original digits and original wire decide visual causality; normal reset remains scheduled.")
    except Exception as error:
        HELPER.record("block_failed", error=str(error), known_written_b=known_b, restored=restored)
        if known_b and not restoration_attempted:
            # Only a positively acknowledged B authorizes this one cleanup.
            # A timeout/uncertain B never reaches known_b=True.
            request("failure-captured-restore", "restore")
            HELPER.record("known_written_b_cleanup", explicit_restoration=True)
        raise


def main():
    binding = json.loads((BASE / "fresh-stream-binding.json").read_text())
    HELPER.SESSION = binding["eligible"][0]["session"]
    assert HELPER.SESSION.startswith("activity-")
    HELPER.JOURNAL.open("x").close()
    run()


if __name__ == "__main__":
    main()
