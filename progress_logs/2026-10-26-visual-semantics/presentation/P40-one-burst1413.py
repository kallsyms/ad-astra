#!/usr/bin/env python3
"""One ordinary031 R1 burst at a freshly observed, supervisor-selected Thrall.

No enemy writes, kill synthesis or blind retry. Target discovery and a visible
living-Thrall original precede this call; the caller records that association,
while native identity and the actual terminal incident establish the outcome.
"""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import time

import rpcs3ctl
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_mission_aim import camera_assist
from rpcs3_mission_target import current_target


PRIVATE = Path("/run/private")
CHARACTER = 0x200000000EF35EC8


def load(path, name):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=lambda text: int(text, 0), required=True)
    parser.add_argument("--target-observation", type=Path, required=True)
    parser.add_argument("--visible-thrall-frame", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    args = parser.parse_args()
    target = json.loads(args.target_observation.read_text())
    # This is the standard mission_target --list row selected from the current
    # original. Its flags do not themselves establish life or the enemy name.
    if (set(("owner", "address", "position", "definition")) - set(target)
            or not args.visible_thrall_frame.is_file()):
        parser.error("current target row and original living-Thrall frame required")
    owner = target["owner"]
    definition = int(target["definition"], 16)
    args.output_dir.mkdir(parents=True, exist_ok=False)
    result = {"id": "P40-one-burst1413", "started_unix": time.time(),
              "status": "started", "fire_attempted": False, "steps": [],
              "supervisor_visible_association": "living Thrall; not inferred from native flags",
              "target_observation_sha256": hashlib.sha256(args.target_observation.read_bytes()).hexdigest(),
              "visible_frame_sha256": hashlib.sha256(args.visible_thrall_frame.read_bytes()).hexdigest()}
    loader = load(PRIVATE / "P39-source-readiness794.py", "loader794")
    base = loader.load(PRIVATE / "P12-direct-wrapper-read192.py", loader.BASE_SHA, "base192")
    binding = loader.load(PRIVATE / "read_binding001.py", loader.BINDING_SHA, "binding060")
    client = rpcs3ctl.PineClient(28012, timeout=3)

    def control(*argv):
        started = time.time()
        call = subprocess.run(
            [sys.executable, "/run/tools/rpcs3ctl.py", *map(str, argv)],
            capture_output=True, text=True, timeout=15,
        )
        result["steps"].append({"argv": [str(arg) for arg in argv],
                                "started_unix": started, "finished_unix": time.time(),
                                "returncode": call.returncode,
                                "stdout": call.stdout, "stderr": call.stderr})
        if call.returncode:
            raise RuntimeError(call.stderr.strip() or call.stdout.strip())
        return call.stdout

    def qualify():
        base.process_guard(args.pid, args.start_ticks)
        if process_identity() != (args.pid, args.start_ticks) or client.query_string("uuid") != base.UUID:
            raise RuntimeError("native process/executable lifetime changed")
        player_snapshot(client, expected_owner=args.guardian)
        selected = binding.snapshot(client, CHARACTER, args.guardian)
        outer = base.pointer(client.read("read32", 0x01ABC8AC), 0x94)
        if client.read("read32", outer + 0x90) != 64:
            raise RuntimeError("same loaded Current64 required")
        observed = current_target(client, owner, definition)
        if observed["entity"] + 0x90 != target["address"]:
            raise RuntimeError("observed target slot changed")
        base.process_guard(args.pid, args.start_ticks)
        return {"selected": selected, "target": observed}

    try:
        before = qualify()
        result["before_aim"] = before
        # Aim-only uses the existing guarded camera writer. Ordinary fire is
        # separately the proven0.7s R1 action, not its optional L1+R1 fire loop.
        camera_assist(target, 1.0, 0, args.output_dir / "aim-only.jsonl")
        result["after_aim"] = qualify()
        if result["after_aim"]["target"] != before["target"]:
            raise RuntimeError("target resource binding changed during aim")
        control("screenshot", args.output_dir / "before-fire.png", "--full-screen")
        result["immediate_pre_fire"] = qualify()
        if result["immediate_pre_fire"]["target"] != before["target"]:
            raise RuntimeError("target resource binding changed before fire")
        result["fire_attempted"] = True
        result["fire_started_unix"] = time.time()
        control("pad", "press", "r1", "--duration", 0.7)
        result["fire_finished_unix"] = time.time()
        control("pad", "clear", "--all")
        control("screenshot", args.output_dir / "after-fire.png", "--full-screen")
        result["status"] = "one_burst_complete_requires_actual_owned_terminal_XP_DB_wire_and_UI_review"
    except Exception as error:
        result.update(status="refused_or_incomplete", error=f"{type(error).__name__}: {error}")
    finally:
        try:
            control("pad", "clear", "--all")
        except Exception as error:
            result["pad_clear_error"] = str(error)
        result["finished_unix"] = time.time()
        (args.output_dir / "burst1413.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: value for key, value in result.items() if key != "steps"}))
    return 0 if result["status"].startswith("one_burst_complete") else 2


if __name__ == "__main__":
    raise SystemExit(main())
