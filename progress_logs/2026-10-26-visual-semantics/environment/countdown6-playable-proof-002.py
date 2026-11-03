"""One ordinary jump with existing strict readonly owner/pose helpers."""

import argparse
import json
import math
from pathlib import Path
import subprocess
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3ctl import PineClient
from rpcs3_assist_probe import AssistReadRace, player_snapshot, process_identity

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("label", choices=("A-playable", "A2-playable"))
label = parser.parse_args().label
root = Path("/run/evidence/countdown6-002")
binding = json.loads((root / "setup/expected-process.json").read_text())
expected = (binding["pid"], binding["start_ticks"])
ready = json.loads((root / "native/admission-ready.json").read_text())
saved = json.loads((root / "server/prepared-case.json").read_text())
client = PineClient(28012)
assert process_identity() == expected
before, owner = player_snapshot(client, ready["owner"])
assert before["uuid"] == binding["uuid"]
with (root / "client" / (label + ".samples.jsonl")).open("x") as output:
    def emit(value):
        output.write(json.dumps(dict(time=time.time(), **value)) + "\n")
        output.flush()

    emit(dict(stage="before", process=expected, owner=owner, actor=before))
    command = [sys.executable, "/run/tools/rpcs3ctl.py", "pad", "press", "cross", "--duration", "0.12"]
    start = time.time()
    result = subprocess.run(command, check=True, capture_output=True, text=True)
    emit(dict(stage="input", command=command, start=start, finish=time.time(), stdout=result.stdout))
    samples = []
    deadline = time.monotonic() + 3
    while time.monotonic() < deadline:
        try:
            actor, fresh_owner = player_snapshot(client, owner)
        except AssistReadRace as error:
            emit(dict(stage="read-refused", type=type(error).__name__, representation=repr(error)))
            continue
        assert process_identity() == expected and fresh_owner == owner
        samples.append(actor)
        emit(dict(stage="sample", actor=actor))
        time.sleep(0.05)
    height = max(actor["position"][2] for actor in samples) - before["position"][2]
    distance = math.dist(samples[-1]["position"], before["position"])
    proof = dict(time=time.time(), process=expected, owner=owner, session=saved["session"],
                 before=before, after=samples[-1], jump_height=height, landing_distance=distance,
                 sample_count=len(samples), qualified=height > 0.5 and distance < 0.2)
    emit(dict(stage="result", **proof))
with (root / "client" / (label + ".json")).open("x") as output:
    json.dump(proof, output, indent=2)
    output.write("\n")
print(json.dumps({key: proof[key] for key in ("process", "owner", "session", "jump_height", "landing_distance", "qualified")}))
if not proof["qualified"]:
    raise RuntimeError("ordinary jump responsiveness not established; no field continuation")
