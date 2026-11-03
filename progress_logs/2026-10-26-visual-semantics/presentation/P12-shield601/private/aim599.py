"""Aim only at the fresh observed SABER unit; no enemy state or firing."""
import json
from pathlib import Path
import subprocess
from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity, player_snapshot
from rpcs3_mission_target import current_target
from rpcs3_mission_aim import camera_assist

client = PineClient(28012)
original = json.loads(Path('/run/evidence/client/inspect530.json').read_text())
assert process_identity() == (original['lifetime']['pid'], original['lifetime']['start_ticks'])
player, owner = player_snapshot(client, original['lifetime']['owner'])
assert owner == original['lifetime']['owner']
outer = client.read('read32', 0x01abc8ac)
assert client.read('read32', outer + 0x90) == 40
binding = current_target(client, 989561381, 0x80cc20be)
rows = json.loads(subprocess.check_output(['python3', '/run/private/rpcs3_mission_target.py', '--list'], text=True))
matching = [row for row in rows if row['owner'] == 989561381 and row['definition'] == '80cc20be']
assert len(matching) == 1
Path('/run/evidence/client/aim-target599.json').write_text(json.dumps(matching[0], indent=2) + '\n')
camera_assist(matching[0], 1.0, 0, '/run/evidence/client/aim-camera599.jsonl', '/run/tools/rpcs3ctl.py')
assert current_target(client, 989561381, 0x80cc20be)['unit_handle'] == binding['unit_handle']
