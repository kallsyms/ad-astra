#!/usr/bin/env python3
"""Replay combat031's measured no-attack route for the isolated XP fixture.

This narrow successor of route824 changes the selected-character key and uses
the complete eight-hop031 route. Standard actor relocation guards own writes.
Reaching a pose does not establish a mission transition, live enemy or kill.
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
from rpcs3_assist_probe import player_snapshot


PRIVATE = Path("/run/private")
CHARACTER = 0x200000000EF35EC8
ROUTE_SHA = "19bd8b738f12b1c4dfe562bb5cb47010d352e51852542387b3279e4e7dedc5d6"


def load(path, name):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--label", required=True)
    parser.add_argument("--start-index", type=int, required=True)
    parser.add_argument("--end-index", type=int, required=True)
    args = parser.parse_args()
    if (not args.label.replace("-", "").isalnum()
            or not 0 <= args.start_index < args.end_index <= 8):
        parser.error("a unique label and one retained route extent are required")
    output = Path("/run/evidence/client") / args.label
    output.mkdir(exist_ok=False)
    loader = load(PRIVATE / "P39-source-readiness794.py", "loader794")
    base = loader.load(PRIVATE / "P12-direct-wrapper-read192.py", loader.BASE_SHA, "base192")
    binding = loader.load(PRIVATE / "read_binding001.py", loader.BINDING_SHA, "binding060")
    client = rpcs3ctl.PineClient(28012, timeout=3)
    route_path = PRIVATE / "P40-route-no-attack011.json"
    if hashlib.sha256(route_path.read_bytes()).hexdigest() != ROUTE_SHA:
        raise ValueError("retained031 route changed")
    route = json.loads(route_path.read_text())
    if len(route["hops"]) != 8:
        raise ValueError("exact eight-hop no-attack route required")
    result = {"id": "P40-known-route1412", "started_unix": time.time(),
              "status": "started", "hops": [], "steps": []}

    def control(*argv):
        started = time.time()
        call = subprocess.run(
            [sys.executable, "/run/tools/rpcs3ctl.py", *map(str, argv)],
            capture_output=True, text=True, timeout=30,
        )
        result["steps"].append({"argv": [str(arg) for arg in argv], "started_unix": started,
                                "finished_unix": time.time(), "returncode": call.returncode,
                                "stdout": call.stdout, "stderr": call.stderr})
        if call.returncode:
            raise RuntimeError(call.stderr.strip() or call.stdout.strip())
        return call.stdout

    def current():
        base.process_guard(args.pid, args.start_ticks)
        if client.query_string("uuid") != base.UUID:
            raise RuntimeError("executable changed")
        outer = base.pointer(client.read("read32", 0x01ABC8AC), 0x94)
        return client.read("read32", outer + 0x90)

    try:
        for hop in route["hops"][args.start_index:args.end_index]:
            if current() != hop["from_bubble"]:
                raise RuntimeError("source Current differs before measured hop")
            _, owner = player_snapshot(client)
            selected = binding.snapshot(client, CHARACTER, owner)
            actor = json.loads(control("memory", "actor", "--physics-component", "auto"))
            if actor["camera"]["camera_mode"] != 4:
                raise RuntimeError("playable first-person actor required")
            item = {"id": hop["id"], "started_unix": time.time(), "guardian": owner,
                    "selected_character": selected["character"], "before": actor}
            result["hops"].append(item)
            player_snapshot(client, expected_owner=owner)
            binding.snapshot(client, CHARACTER, owner)
            if current() != hop["from_bubble"]:
                raise RuntimeError("source Current changed before relocation")
            control("memory", "actor", "--physics-component", "auto",
                    "--expect", *actor["position"], "--position", *hop["position"],
                    "--expect-angles", *actor["angles"], "--angles", *hop["angles"],
                    "--output", output / (hop["id"] + "-write.json"))
            for action in hop["actions"]:
                if action["kind"] == "stick":
                    control("pad", "stick", action["control"], "--x", action["x"],
                            "--y", action["y"], "--duration", action["seconds"])
                elif action["kind"] == "press":
                    control("pad", "press", action["control"], "--duration", action["seconds"])
                elif action["kind"] == "wait":
                    time.sleep(action["seconds"])
                else:
                    raise RuntimeError("unsupported retained action")
            deadline = time.monotonic() + 20
            while current() != hop["to_bubble"]:
                if time.monotonic() >= deadline:
                    raise TimeoutError("measured destination Current not observed")
                time.sleep(0.2)
            time.sleep(min(hop.get("dwell_seconds", 0), 3))
            item.update(finished_unix=time.time(), current=current())
            control("screenshot", output / (hop["id"] + ".png"), "--full-screen")
        result["status"] = "measured_route_complete_requires_actual_trigger_and_live_target_review"
        result["current"] = current()
        result["owned_player"] = player_snapshot(client)
    except Exception as error:
        result.update(status="refused_or_incomplete", error=f"{type(error).__name__}: {error}")
    finally:
        try:
            control("pad", "clear", "--all")
        except Exception as error:
            result["pad_clear_error"] = str(error)
        result["finished_unix"] = time.time()
        (output / "route1412.json").write_text(json.dumps(result, indent=2) + "\n")
    return 0 if result["status"].startswith("measured_route_complete") else 2


if __name__ == "__main__":
    raise SystemExit(main())
