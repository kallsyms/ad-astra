#!/usr/bin/env python3
"""Four original same-view frames bracketed by exact owned device observations."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3_assist_probe import player_snapshot, process_identity, resolve_component
from rpcs3_interaction_target import read_target
from rpcs3_sensor_catalog import catalog
from rpcs3_transition_state import verify_peer
from rpcs3_vitality_assist import discover_owned_component
from rpcs3ctl import PineClient

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("phase")
args = parser.parse_args()
if not args.phase.replace("-", "").isalnum():
    parser.error("bounded phase name required")
root = Path("/run/evidence/probe/f4-council-shield001") / args.phase
root.mkdir(exist_ok=False)
spec = importlib.util.spec_from_file_location("shield_reader", "/run/evidence/tools/read_council_shield.py")
probe = importlib.util.module_from_spec(spec)
spec.loader.exec_module(probe)
client = PineClient(28012)
identity = (202596, 462929435)
if process_identity() != identity:
    raise RuntimeError("wrong owned process")

def observe():
    player, owner = player_snapshot(client, 821788672)
    native = probe.capture(client, *identity, owner, 147, identity=process_identity,
        verify_peer=verify_peer, catalog=catalog, read_target=read_target,
        discover=discover_owned_component, resolve=resolve_component,
        player_snapshot=player_snapshot)
    if (not native["bound_entity_present"] or native["target"]["entity_handle"] != "78fb8004"
            or native["device_handle"] != 1643825768):
        raise RuntimeError("exact warm shield binding changed")
    return {"time": time.time(), "player": player, "guardian": owner, "native": native}

samples = []
for index in range(4):
    before = observe()
    path = root / f"{index:02d}.png"
    subprocess.run([sys.executable, "/run/tools/rpcs3ctl.py", "screenshot", str(path),
                    "--full-screen"], check=True, stdout=subprocess.DEVNULL)
    after = observe()
    samples.append({"image": path.name, "sha256": hashlib.sha256(path.read_bytes()).hexdigest(),
                    "before": before, "after": after})
    with (root / "samples.json").open("w") as output:
        json.dump(samples, output, indent=2)
        output.write("\n")
    print(json.dumps({"phase": args.phase, "frame": index, "sha256": samples[-1]["sha256"]}), flush=True)
    time.sleep(0.5)
