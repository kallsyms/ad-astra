#!/usr/bin/env python3
"""Prepared no-fire approach after ordinary DarkWithin launch, using031 poses."""

import json
from pathlib import Path
import subprocess
import time

from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity
import rpcs3_vitality_assist as vitality


OUTPUT = Path("/run/evidence/client")
CONTROL = ["python3", "/run/tools/rpcs3ctl.py"]
result = {"id": "P40-approach1500", "started_unix": time.time(), "steps": []}
assist = OUTPUT / "assist1437.json"


def run(argv, timeout=30):
    started = time.time()
    call = subprocess.run(argv, capture_output=True, text=True, timeout=timeout)
    result["steps"].append({"argv": argv, "started_unix": started,
                             "finished_unix": time.time(), "returncode": call.returncode,
                             "stdout": call.stdout, "stderr": call.stderr})
    if call.returncode:
        raise RuntimeError(call.stderr.strip() or call.stdout.strip())
    return call


try:
    process = process_identity()
    client = PineClient(28012, timeout=3)
    deadline = time.monotonic() + 180
    while True:
        if process_identity() != process:
            raise RuntimeError("native process lifetime changed while loading")
        try:
            outer = client.read("read32", 0x01ABC8AC)
            if not 0x10000 <= outer < 0x70000000 - 0x94:
                raise ValueError("ordinary world not loaded")
            if client.read("read32", outer + 0x90) != 56:
                raise ValueError("ordinary initial Current56 pending")
            actor = json.loads(run(CONTROL + ["memory", "actor", "--physics-component", "auto"], 10).stdout)
            if actor["camera"]["camera_mode"] != 4:
                raise ValueError("playable camera4 pending")
            break
        except (ValueError, RuntimeError) as error:
            with (OUTPUT / "approach-readiness1437.jsonl").open("a") as stream:
                stream.write(json.dumps({"unix": time.time(), "error": str(error)}) + "\n")
            if time.monotonic() >= deadline:
                raise
            time.sleep(0.5)
    result["native"] = {"pid": process[0], "start_ticks": process[1]}
    # The observer is read-only. The sole controller supplies the genuine
    # reload/stick/Ghost inputs; no inactivity configuration word is written.
    clock_log = (OUTPUT / "input-clocks1437.log").open("x")
    clock = subprocess.Popen(
        ["python3", "/run/tools/rpcs3_inactivity_probe.py", "--input-clocks-only",
         "--seconds", "120", "--interval", "1", "--output", str(OUTPUT / "input-clocks1437.jsonl")],
        stdout=clock_log, stderr=subprocess.STDOUT,
    )
    clock_log.close()
    result["read_only_clock_observer"] = {"pid": clock.pid, "bounded_seconds": 120}
    run(CONTROL + ["pad", "press", "square", "--duration", "0.2"])
    route = ["python3", "/run/private/P40-known-route1412.py", "--pid", str(process[0]),
             "--start-ticks", str(process[1])]
    run(route + ["--label", "approach1437", "--start-index", "0", "--end-index", "5"], 150)
    owned = vitality.inspect(client)
    if owned["limits"] != [65.0, 65.0, 85.0, 85.0]:
        raise ValueError("private-room original vitality differs")
    result["guardian"] = owned["owner"]
    run(["python3", "/run/tools/rpcs3_vitality_assist.py", "--scale", "20", "--output", str(assist)])
    run(route + ["--label", "first-wave1437", "--start-index", "5", "--end-index", "7"], 100)
    # Split only the observed moving boundary; keep the standard final write
    # and its fresh expected position/angles/physics guards unchanged.
    time.sleep(2)
    run(route + ["--label", "final-hop1500", "--start-index", "7", "--end-index", "8"], 30)
    if process_identity() != process or vitality.inspect(client)["owner"] != owned["owner"]:
        raise RuntimeError("owner changed during the ordinary no-fire approach")
    result["status"] = "no_fire_approach_complete_for_fresh_visible_target_selection"
except Exception as error:
    result.update(status="refused_or_incomplete", error=f"{type(error).__name__}: {error}")
finally:
    if result.get("status") == "refused_or_incomplete" and assist.exists():
        try:
            run(["python3", "/run/tools/rpcs3_vitality_assist.py", "--restore", str(assist),
                 "--output", str(OUTPUT / "approach-restore1437.json")])
        except Exception as error:
            result["restore_error"] = str(error)
    try:
        run(CONTROL + ["pad", "clear", "--all"])
    except Exception as error:
        result["pad_clear_error"] = str(error)
    result["finished_unix"] = time.time()
    (OUTPUT / "approach1437.json").open("x").write(json.dumps(result, indent=2) + "\n")
print(json.dumps({key: value for key, value in result.items() if key != "steps"}))
raise SystemExit(0 if result["status"].startswith("no_fire_approach_complete") else 2)
