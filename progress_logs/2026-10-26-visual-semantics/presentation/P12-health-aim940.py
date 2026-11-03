"""Fresh exact SABER boss camera aim; no enemy-state write or firing."""
import argparse
import json
from pathlib import Path
import subprocess

from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity, player_snapshot
from rpcs3_mission_target import current_target
from rpcs3_mission_aim import camera_assist

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--original", type=Path, required=True)
parser.add_argument("--output-dir", type=Path, required=True)
args = parser.parse_args()
original = json.loads(args.original.read_text())
client = PineClient(28012)
assert process_identity() == tuple(original["lifetime"][key] for key in ("pid", "start_ticks"))
_, owner = player_snapshot(client, original["lifetime"]["owner"])
assert owner == original["lifetime"]["owner"]
outer = client.read("read32", 0x01ABC8AC)
assert 0x10000 <= outer < 0x80000000 - 0x94
assert client.read("read32", outer + 0x90) == 40
rows = json.loads(subprocess.check_output(["python3", "/run/private/rpcs3_mission_target.py", "--list"], text=True))
matching = [row for row in rows if row["definition"] == "80cc20be"]
assert len(matching) == 1
row = matching[0]
binding = current_target(client, row["owner"], 0x80CC20BE)
(args.output_dir / "aim-target.json").open("x").write(json.dumps(row, indent=2) + "\n")
camera_assist(row, 1.0, 0, str(args.output_dir / "aim-camera.jsonl"), "/run/tools/rpcs3ctl.py")
assert current_target(client, row["owner"], 0x80CC20BE)["unit_handle"] == binding["unit_handle"]
