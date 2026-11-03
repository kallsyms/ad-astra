#!/usr/bin/env python3
"""Same-owner ordinary movement and active-world clock qualification."""
import json
import math
from pathlib import Path
import struct
import subprocess
import sys
import time
from runtime020 import ROOT, BUNDLE, TOOLS, apply, environment
apply()
sys.path.insert(0, str(TOOLS))
from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity, player_snapshot
from rpcs3_transition_state import verify_peer

client = PineClient(28012)
expected = process_identity()
verify_peer(28012, expected[0])
controller = client.read('read32', 0x01ABC8AC)
assert controller % 4 == 0 and 0x10000 <= controller < 0x70000000 - 0x94
assert client.read('read32', controller + 0x90) == 56
initial, owner = player_snapshot(client)
clock = client.read('read32', 0x01AB6710)
assert clock % 4 == 0 and 0x10000 <= clock < 0x70000000 - 16
samples = []


def snapshot(label):
    assert process_identity() == expected
    actor, actual_owner = player_snapshot(client, owner)
    assert actual_owner == owner and client.read('read32', 0x01ABC8AC) == controller
    assert client.read('read32', controller + 0x90) == 56 and client.read('read32', 0x01AB6710) == clock
    hz, conversion, tick = client.read_many([('read32', clock + offset) for offset in (4, 8, 12)])
    scalar = struct.unpack('>f', conversion.to_bytes(4, 'big'))[0]
    assert 1 <= hz <= 240 and math.isfinite(scalar) and scalar > 0
    value = {'label': label, 'time': time.time(), 'monotonic': time.monotonic(),
             'actor': actor, 'owner': owner, 'hz': hz, 'conversion_word': conversion, 'tick': tick}
    samples.append(value)
    return value


def control(*arguments):
    subprocess.run(['python3', str(BUNDLE / 'control020.py'), *arguments],
                   env=environment(), capture_output=True, check=True, timeout=5)


try:
    before = snapshot('before')
    time.sleep(1)
    clock_after = snapshot('clock-wall-second')
    assert clock_after['tick'] > before['tick']
    control('pad', 'stick', 'left', '--x', '-0.5', '--y', '0', '--duration', '0.25')
    walked = snapshot('walked')
    distance = math.dist(before['actor']['position'], walked['actor']['position'])
    assert 0.05 < distance < 5
    control('pad', 'stick', 'left', '--x', '0.5', '--y', '0', '--duration', '0.25')
    returned = snapshot('returned')
    control('pad', 'press', 'cross', '--duration', '0.12')
    time.sleep(0.3)
    jumped = snapshot('jumped')
    assert math.dist(returned['actor']['position'], jumped['actor']['position']) > 0.1
    time.sleep(1.5)
    landed = snapshot('landed')
    assert math.dist(returned['actor']['position'], landed['actor']['position']) < 3
    assert process_identity() == expected
    verify_peer(28012, expected[0])
    receipt = {'passed': True, 'process': expected, 'owner': owner, 'native_current': 56,
               'native_clock_address': clock, 'samples': samples, 'ordinary_walk_distance': distance,
               'clock_ticks_per_wall_second': (clock_after['tick'] - before['tick']) /
                 (clock_after['monotonic'] - before['monotonic']),
               'assistance_or_memory_writes': False}
except Exception as error:
    receipt = {'passed': False, 'error': repr(error), 'process': expected, 'owner': owner, 'samples': samples}
    raise
finally:
    control('pad', 'clear', '--all')
    (ROOT / 'native019/ordinary-world-qualification023-before.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps({key: value for key, value in receipt.items() if key != 'samples'}))
