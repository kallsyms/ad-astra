#!/usr/bin/env python3
"""Exercise the real one-burst entrypoint with substituted I/O boundaries.

These controls test late target/player rejection before ordinary fire. They
neither emulate native guard internals nor establish gameplay or pixels.
"""

import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import tempfile
from types import ModuleType, SimpleNamespace


HELPER = Path(__file__).with_name("P40-one-burst1413.py")


class Client:
    def __init__(self, *args, **kwargs):
        pass

    def query_string(self, key):
        assert key == "uuid"
        return "fixture-uuid"

    def read(self, kind, address):
        assert kind == "read32"
        return 0x10000 if address == 0x01ABC8AC else 64


def run_case(root, scenario):
    calls = []
    observations = 0
    target = {"owner": 0x12345678, "address": 0x60010090,
              "position": [0, 1, 2], "definition": "80d00001"}
    selected = {"character": "200000000ef35ec8"}

    def player_snapshot(client, expected_owner):
        nonlocal observations
        assert expected_owner == 123
        observations += 1
        if scenario == "late_player_retired" and observations == 3:
            raise RuntimeError("player lifetime changed")
        return {}, expected_owner

    def current_target(client, owner, definition):
        assert owner == target["owner"] and definition == int(target["definition"], 16)
        return {"owner": owner, "entity": 0x60010000, "unit": 0x60020000,
                "unit_handle": 2 if scenario == "late_target_replaced" and observations == 3 else 1,
                "definition": definition}

    def command(argv, **kwargs):
        calls.append(argv)
        return subprocess.CompletedProcess(argv, 0, "", "")

    module_specs = {
        "rpcs3ctl": {"PineClient": Client},
        "rpcs3_assist_probe": {"player_snapshot": player_snapshot,
                               "process_identity": lambda: (10, 20)},
        "rpcs3_mission_target": {"current_target": current_target},
        "rpcs3_mission_aim": {"camera_assist": lambda *args: calls.append(["aim-only"])},
    }
    saved = {name: sys.modules.get(name) for name in module_specs}
    original_argv = sys.argv
    for name, members in module_specs.items():
        module = ModuleType(name)
        module.__dict__.update(members)
        sys.modules[name] = module
    try:
        spec = importlib.util.spec_from_file_location("burst_control1415", HELPER)
        helper = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(helper)
        loader = SimpleNamespace(BASE_SHA="fixture", BINDING_SHA="fixture")
        base = SimpleNamespace(UUID="fixture-uuid", process_guard=lambda *args: None,
                               pointer=lambda value, size: value)
        binding = SimpleNamespace(snapshot=lambda *args: selected)
        loader.load = lambda path, sha, name: base if name == "base192" else binding
        helper.load = lambda path, name: loader
        helper.subprocess = SimpleNamespace(run=command)
        target_file = root / "target.json"
        target_file.write_text(json.dumps(target))
        frame = root / "visible.png"
        frame.write_bytes(b"synthetic-I/O-control-not-an-original")
        output = root / "result"
        sys.argv = [str(HELPER), "--pid", "10", "--start-ticks", "20", "--guardian", "123",
                    "--target-observation", str(target_file), "--visible-thrall-frame", str(frame),
                    "--output-dir", str(output)]
        status = helper.main()
        result = json.loads((output / "burst1413.json").read_text())
        fire = [call for call in calls if "press" in call]
        if scenario == "coherent":
            assert status == 0 and len(fire) == 1 and result["fire_attempted"]
            assert fire[0][-4:] == ["press", "r1", "--duration", "0.7"]
        else:
            assert status == 2 and fire == [] and not result["fire_attempted"]
        return {"case": scenario, "status": "pass", "entrypoint_exit": status,
                "R1_calls": len(fire), "fire_attempted": result["fire_attempted"],
                "error": result.get("error"), "qualified_observation_calls": observations}
    finally:
        sys.argv = original_argv
        for name, module in saved.items():
            if module is None:
                sys.modules.pop(name, None)
            else:
                sys.modules[name] = module


def main():
    results = []
    with tempfile.TemporaryDirectory(prefix="P40-caller1415-") as directory:
        for scenario in ("coherent", "late_target_replaced", "late_player_retired"):
            root = Path(directory) / scenario
            root.mkdir()
            results.append(run_case(root, scenario))
    output = Path(__file__).with_suffix(".json")
    output.write_text(json.dumps({"id": "P40-burst-caller-controls1415", "results": results,
                                  "limit": "Substituted I/O; not native guard or game proof."}, indent=2) + "\n")
    print(output)


if __name__ == "__main__":
    main()
