#!/usr/bin/env python3
"""Read only the source-qualified F16 lifetime for the owned Current56 client.

Uses the retained sensor catalog and P05 selector. No heap scan, guest call,
controller input, pause, or memory write is performed.
"""

import argparse
import importlib.util
import json
from pathlib import Path
import sys
import time


ROOT = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT / "tools"))
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
FIELDS = ("key", "variant", "index", "resource_handle", "resource_address",
          "sensor_address", "auth_schema", "sense_schema", "activity")


def sample(expected_process, expected_phase):
    from rpcs3_assist_probe import process_identity
    from rpcs3_sensor_catalog import catalog
    from rpcs3_transition_state import verify_peer
    from rpcs3ctl import PineClient

    assert expected_phase in (3, 9)
    started = time.time()
    process = process_identity()
    assert tuple(process) == tuple(expected_process), "owned PID/start changed"
    verify_peer(28012, process[0])
    client = PineClient(28012)
    metadata = [client.query_string(key) for key in ("id", "game-version", "uuid")]
    assert client.status()["status"] == "running"
    assert metadata == ["NPUB31202", "01.24", UUID]
    controller = client.read("read32", 0x01ABC8AC)
    assert controller % 4 == 0 and 0x10000 <= controller < 0x70000000 - 0x94
    assert client.read("read32", controller + 0x90) == 56
    spec = importlib.util.spec_from_file_location("summary047", ROOT / "P05-read-summary-definition002.py")
    summary = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(summary)
    initial = catalog(client)
    life = summary.select_sensor(initial, 16, 3, "808008a3")
    assert life["key"] == "4786c0e0"
    address = life["resource_address"] + 0x108
    phase = client.read("read8", address)
    assert phase == expected_phase, "actual native lifetime Phase differs"
    final = catalog(client)
    again = summary.select_sensor(final, 16, 3, "808008a3")
    assert {k: life[k] for k in FIELDS} == {k: again[k] for k in FIELDS}
    assert initial["activity_registry"] == final["activity_registry"]
    assert client.read("read32", 0x01ABC8AC) == controller
    assert client.read("read32", controller + 0x90) == 56
    assert client.read("read8", address) == phase
    assert [client.query_string(k) for k in ("id", "game-version", "uuid")] == metadata
    assert client.status()["status"] == "running" and process_identity() == process
    return {
        "started_unix": started,
        "finished_unix": time.time(),
        "process": process,
        "metadata": metadata,
        "Current": 56,
        "controller": controller,
        "F16": {k: life[k] for k in FIELDS},
        "phase_address": address,
        "phase": phase,
        "limits": "Exact native Phase recipient only; no screen name, Tag buffer, visible text, or final rendering inferred.",
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--phase", type=int, choices=(3, 9), required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = sample((args.pid, args.start_ticks), args.phase)
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps({"phase": result["phase"], "Current": result["Current"], "process": result["process"]}))


if __name__ == "__main__":
    main()
