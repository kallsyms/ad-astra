#!/usr/bin/env python3
"""Bounded maximum-vitality scaling for the owned build 56578 solo Guardian.

Inspect by default. Scaling requires a new journal and restores the same native
component before exit. Maximum-stat scaling is not verified invincibility.
"""

import argparse
import json
import math
import os
from pathlib import Path
import struct
import time

from assist_memory import Memory

DEFINITION, VIEW, SCHEMA = 0x80A6A128, 0xA28, 0x80AAC4E7
LIMIT_OFFSETS = (0x30, 0x34, 0xC0, 0xC4)
BASELINE = (65.0, 65.0, 85.0, 85.0)  # Observed level-one and equipped level-40 Hunters.


def discover(memory, player=None, components=None):
    if player is None:
        player = memory.player()
    if components is None:
        components = memory.owned_components(player)
    candidates = [entry for entry in components
                  if (entry['definition'], entry['view'], entry['schema']) ==
                  (DEFINITION, VIEW, SCHEMA)]
    if len(candidates) != 1:
        raise ValueError(f'expected one owned damage component, found {len(candidates)}')
    return player, candidates[0]


def inspect(memory, player, component):
    base = memory.component(component, player)
    limits = tuple(memory.read(base + offset, 'f')[0] for offset in LIMIT_OFFSETS)
    if not all(math.isfinite(value) and value > 0 for value in limits):
        raise ValueError('invalid vitality limits')
    for field, schema in ((0x2F0, 0x808028DF), (0x318, 0x80802C31)):
        header = base + field + 8 + memory.read(base + field + 8, 'q')[0]
        if (memory.pointer(base + field) != 4 or
                memory.u32(header - 4) != 0x80800184 or
                memory.pointer(header) != 4 or memory.u32(header + 8) != schema):
            raise ValueError('owned damage arrays differ from the qualified layout')
    memory.component(component, player)
    return dict(component=base, limits=limits, player=memory.guard_player(player))


def event(log, status, **fields):
    log.write(json.dumps(dict(time_unix=time.time(), status=status, **fields)) + '\n')
    log.flush()
    os.fsync(log.fileno())


def write_limits(memory, player, component, expected, requested, log, operation):
    before = inspect(memory, player, component)
    if tuple(before['limits']) != tuple(expected):
        raise ValueError('vitality changed before writing')
    event(log, 'planned', operation=operation, before=before, requested=requested,
          offsets=LIMIT_OFFSETS)
    base = memory.component(component, player)
    if tuple(memory.read(base + off, 'f')[0] for off in LIMIT_OFFSETS) != tuple(expected):
        raise ValueError('vitality changed at the write boundary')
    memory.write(base + 0x30, struct.pack('<ff', *requested[:2]))
    # A failed write is terminal; never retry an uncertain write.
    base = memory.component(component, player)
    memory.write(base + 0xC0, struct.pack('<ff', *requested[2:]))
    after = inspect(memory, player, component)
    if tuple(after['limits']) != tuple(requested):
        raise ValueError('vitality write did not verify')
    event(log, 'verified', operation=operation, after=after)


def run(memory, player, component, scale, seconds, output):
    if not math.isfinite(scale) or not 1 < scale <= 100:
        raise ValueError('scale must be finite and in (1,100]')
    if not math.isfinite(seconds) or not 0 < seconds <= 600:
        raise ValueError('duration must be finite and in (0,600] seconds')
    original = inspect(memory, player, component)
    if tuple(original['limits']) != BASELINE:
        raise ValueError('unqualified baseline or existing vitality modification')
    target = tuple(struct.unpack('<f', struct.pack('<f', value * scale))[0]
                   for value in original['limits'])
    with output.open('x') as log:
        event(log, 'started', build='56578.17.04.12.1251.evil', player=player,
              identity=component, original=original, seconds=seconds, scale=scale)
        attempted = False
        try:
            attempted = True
            write_limits(memory, player, component, original['limits'], target, log, 'scale')
            deadline = time.monotonic() + seconds
            while time.monotonic() < deadline:
                time.sleep(min(0.25, max(0, deadline - time.monotonic())))
                if tuple(inspect(memory, player, component)['limits']) != target:
                    raise ValueError('native vitality stats changed; assistance stopped')
        finally:
            if attempted:
                try:
                    current = inspect(memory, player, component)
                    if any(value not in (old, new) for value, old, new in
                           zip(current['limits'], original['limits'], target)):
                        raise ValueError('restoration found an unrelated vitality change')
                    write_limits(memory, player, component, current['limits'],
                                 original['limits'], log, 'restore')
                    event(log, 'restored')
                except (OSError, ValueError, struct.error) as error:
                    event(log, 'restore_refused', reason=str(error))
                    raise


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('pid', type=int, help='host PID of the owned emulator')
    parser.add_argument('--scale', type=float)
    parser.add_argument('--seconds', type=float)
    parser.add_argument('--output', type=Path)
    args = parser.parse_args()
    writing = args.scale is not None
    if writing and (not math.isfinite(args.scale) or not 1 < args.scale <= 100):
        parser.error('scale must be finite and in (1,100]')
    if writing and (args.seconds is None or not math.isfinite(args.seconds) or
                    not 0 < args.seconds <= 600 or args.output is None):
        parser.error('scaling requires --seconds in (0,600] and a new --output journal')
    if not writing and (args.seconds is not None or args.output is not None):
        parser.error('--seconds and --output require --scale')
    memory = None
    try:
        memory = Memory(args.pid, writable=writing)
        player, component = discover(memory)
        print(json.dumps(dict(identity=component, **inspect(memory, player, component))), flush=True)
        if writing:
            run(memory, player, component, args.scale, args.seconds, args.output)
    except (OSError, ValueError, struct.error) as error:
        parser.exit(1, f'{error}\n')
    finally:
        if memory is not None:
            memory.close()


if __name__ == '__main__':
    main()
