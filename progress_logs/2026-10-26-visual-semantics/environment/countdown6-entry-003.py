#!/usr/bin/env python3
"""Fixed Countdown6 retry entry: original006 liveness path, no field or guest-memory writes."""
import argparse
import importlib.util
import json
import math
from pathlib import Path
import subprocess
import sys
import time


CLIENT = 'd1-visual-semantics-environment-20261026-client'
SERVER = 'd1-visual-semantics-environment-20261026-server'
HOST_ROOT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/countdown6-002')
CLIENT_ROOT = Path('/run/evidence/countdown6-002')
UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'


def write_new(path, value):
    with path.open('x') as output:
        json.dump(value, output, indent=2)
        output.write('\n')


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def checked(argv, output):
    result = subprocess.run(argv, capture_output=True, text=True, timeout=20)
    write_new(output, dict(argv=argv, returncode=result.returncode,
                          stdout=result.stdout, stderr=result.stderr, time=time.time()))
    if result.returncode:
        raise RuntimeError(f'checked command refused; no retry: {output.name}')
    return result


def client_entry():
    sys.path.insert(0, '/run/tools')
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity, player_snapshot
    from rpcs3_transition_state import verify_peer

    root = CLIENT_ROOT
    binding = json.loads((root / 'setup/expected-process.json').read_text())
    expected = (binding['pid'], binding['start_ticks'])
    assert time.time() - binding['time'] < 1200
    assert process_identity() == expected
    pine = PineClient(28012)
    verify_peer(28012, expected[0])
    assert pine.query_string('uuid') == UUID
    tool = [sys.executable, '/run/tools/rpcs3ctl.py']
    write_new(root / 'native/entry-armed.json', dict(time=time.time(), expected=expected))
    checked(tool + ['pad', 'press', 'cross', '--duration', '0.12'],
            root / 'native/launch-cross.json')

    # Loading is read-only. The first qualified Current32/owned-physics sample
    # starts the short in-world budget, before the more expensive barrier join.
    deadline = time.monotonic() + 120
    rejections = []
    with (root / 'native/admission-rejections.jsonl').open('x') as rejected:
        while True:
            assert process_identity() == expected, 'native process lifetime changed'
            try:
                player, owner = player_snapshot(pine)
                assert player['camera']['player_index'] == 0
                assert player['camera']['camera_mode'] == 4
                outer = pine.read('read32', 0x01abc8ac)
                assert 0x10000 <= outer < 0x70000000 - 0x94 and outer % 4 == 0
                assert pine.read('read32', outer + 0x90) == 56
            except (AssertionError, RuntimeError) as error:
                refusal = dict(time=time.time(), type=type(error).__name__,
                               representation=repr(error))
                rejections.append(refusal)
                rejected.write(json.dumps(refusal) + '\n')
                rejected.flush()
                assert time.monotonic() < deadline, 'native Restoration admission deadline'
                time.sleep(0.25)
            else:
                break
    ready_mono, ready_unix = time.monotonic(), time.time()
    write_new(root / 'native/admission-ready.json', dict(time=ready_unix,
              monotonic=ready_mono, player=player, owner=owner,
              process=expected, loading_rejections=rejections))

    clock = pine.read('read32', 0x01ab6710)
    assert 0x10000 <= clock < 0x70000000 - 16 and clock % 4 == 0
    ticks_before, flip_before = pine.read_many([('read32', clock + 12), ('read64', 0x0189b348)])
    write_new(root / 'native/ordinary-clock-before.json', dict(time=time.time(), ticks=ticks_before, flip=flip_before, clock=clock))
    checked(tool + ['pad', 'press', 'r1', '--duration', '0.12'], root / 'native/ordinary-r1.json')
    checked(tool + ['pad', 'stick', 'left', '--x', '0.65', '--y', '0', '--duration', '0.15'],
            root / 'native/ordinary-left.json')
    moved, fresh_owner = player_snapshot(pine, owner)
    write_new(root / 'native/ordinary-moved.json', dict(time=time.time(), player=moved, owner=fresh_owner))
    assert fresh_owner == owner and math.dist(player['position'], moved['position']) > 0.05
    checked(tool + ['pad', 'stick', 'left', '--x', '-0.65', '--y', '0', '--duration', '0.15'],
            root / 'native/ordinary-return.json')
    time.sleep(0.35)
    fresh, fresh_owner = player_snapshot(pine, owner)
    ticks_after, flip_after = pine.read_many([('read32', clock + 12), ('read64', 0x0189b348)])
    write_new(root / 'native/ordinary-after.json', dict(time=time.time(), player=fresh, owner=fresh_owner, ticks=ticks_after, flip=flip_after))
    assert fresh_owner == owner and process_identity() == expected
    assert ticks_after > ticks_before and flip_after != flip_before
    write_new(root / 'native/ordinary-liveness.json', dict(time=time.time(), before=player,
              moved=moved, after=fresh, owner=owner, ticks=[ticks_before, ticks_after],
              flips=[flip_before, flip_after], source_clock_pointer=clock))
    assert time.monotonic() - ready_mono < 15, 'prompt entry liveness budget'
    checked(tool + ['screenshot', str(root / 'client/entry-world.png'), '--full-screen'],
            root / 'native/entry-world-command.json')
    write_new(root / 'native/entry-complete.json', dict(time=time.time(),
              readiness_to_liveness_seconds=time.monotonic()-ready_mono,
              process=expected, owner=owner, no_field_publication=True))


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('client',))
    parser.parse_args()
    client_entry()
