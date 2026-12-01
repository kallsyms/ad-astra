#!/usr/bin/env python3
"""One opt-in Golden Gun refill for an owned build 56578 solo Guardian.

Inspect by default. --fill requires a new durable journal, writes only the
qualified charge float once, and waits at most five seconds for native readiness.
It does not cast, alter ammunition or timers, or advance mission state.
"""

import argparse
import json
import math
import os
from pathlib import Path
import struct
import time

from assist_memory import Memory

DEFINITION, VIEW, SCHEMA = 0x80A6A0AB, 0x1450, 0x808023E7
ENERGY, PUBLISHED = 0x1FC, 0xBEC
MAX_CHARGES, USED_CHARGES = 0x198, 0x1F8
# A native charging tick must cross the threshold and release the used charge.
# Setting exactly one can skip that tick and leave readiness stale.
REFILL = struct.unpack('<f', struct.pack('<f', .9999))[0]
CODE = (
    (0x9B2604, bytes.fromhex('c4c17a1196fc010000')),  # Native charge store.
    (0x9B23F0, bytes.fromhex('c5fa1087ec0b0000c3')),  # Published energy getter.
    (0x9B293C, bytes.fromhex('c4c17a1186ec0b0000')),  # Native publication store.
)


def discover(memory):
    player = memory.player()
    candidates = [entry for entry in memory.owned_components(player)
                  if (entry['definition'], entry['view'], entry['schema']) ==
                  (DEFINITION, VIEW, SCHEMA)]
    if len(candidates) != 1:
        raise ValueError(f'expected one owned Golden Gun component, found {len(candidates)}')
    return player, candidates[0]


def inspect(memory, player, component):
    if (component['definition'], component['view'], component['schema']) != (
            DEFINITION, VIEW, SCHEMA):
        raise ValueError('unsupported super component')
    for address, expected in CODE:
        if memory.read(address, f'{len(expected)}s')[0] != expected:
            raise ValueError('native super instruction fingerprint changed')
    base = memory.component(component, player)
    energy = memory.read(base + ENERGY, 'f')[0]
    published = memory.read(base + PUBLISHED, 'f')[0]
    if not all(math.isfinite(value) and 0 <= value <= 1.01
               for value in (energy, published)):
        raise ValueError('super energy outside the qualified range')
    maximum, used = memory.u32(base + MAX_CHARGES), memory.u32(base + USED_CHARGES)
    if maximum != 1 or used not in (0, 1):
        raise ValueError('super charge counters differ from the qualified layout')
    memory.component(component, player)
    return dict(player=memory.guard_player(player), component=component,
                energy=energy, published=published, available_charges=maximum - used)


def event(log, status, **fields):
    log.write(json.dumps(dict(time_unix=time.time(), status=status, **fields)) + '\n')
    log.flush()
    os.fsync(log.fileno())


def observe_recharge(memory, player, component):
    """Golden Gun drains this field while active; require actual native recharge."""
    previous = inspect(memory, player, component)
    for _ in range(3):
        time.sleep(.15)
        current = inspect(memory, player, component)
        if current['energy'] >= REFILL:
            return current
        if (current['energy'] <= previous['energy'] or
                current['available_charges'] != 0):
            raise ValueError('native recharge is not advancing; active or stalled cast refused')
        previous = current
    return current


def refill(memory, player, component, output):
    before = inspect(memory, player, component)
    with output.open('x') as log:
        event(log, 'started', build='56578.17.04.12.1251.evil', before=before)
        if before['energy'] >= REFILL:
            event(log, 'skipped', reason='native charge is already at or above refill target')
            return before
        try:
            charging = observe_recharge(memory, player, component)
        except (OSError, ValueError, struct.error) as error:
            event(log, 'refused', reason=str(error))
            raise
        event(log, 'recharge_observed', after=charging)
        # Revalidate the same player and component immediately before the one write.
        current = inspect(memory, player, component)
        if current['energy'] >= REFILL:
            event(log, 'skipped', reason='native recharge reached the target before the write')
            return current
        if (current['energy'] < charging['energy'] or
                current['available_charges'] != 0):
            raise ValueError('native recharge phase changed before the write')
        event(log, 'planned', before=current, offset=ENERGY, requested=REFILL)
        base = memory.component(component, player)
        memory.write(base + ENERGY, struct.pack('<f', REFILL))
        # An exception after this write is terminal. Never retry an uncertain write.
        after = inspect(memory, player, component)
        event(log, 'written', after=after)
        deadline = time.monotonic() + 5
        while True:
            if (after['energy'] >= 1 and after['published'] >= .99 and
                    after['available_charges'] == 1):
                event(log, 'native_ready', after=after)
                return after
            if time.monotonic() >= deadline:
                event(log, 'native_ready_not_observed', after=after)
                raise ValueError('native readiness was not observed; do not repeat the write')
            time.sleep(.1)
            after = inspect(memory, player, component)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('pid', type=int, help='host PID of the owned emulator')
    parser.add_argument('--fill', action='store_true', help='one qualified charge refill')
    parser.add_argument('--output', type=Path, help='new JSONL journal, required for --fill')
    args = parser.parse_args()
    if args.fill != (args.output is not None):
        parser.error('--fill requires a new --output journal; --output requires --fill')
    memory = None
    try:
        memory = Memory(args.pid, writable=args.fill)
        player, component = discover(memory)
        print(json.dumps(inspect(memory, player, component)), flush=True)
        if args.fill:
            print(json.dumps(refill(memory, player, component, args.output)), flush=True)
    except (OSError, ValueError, struct.error) as error:
        parser.exit(1, f'{error}\n')
    finally:
        if memory is not None:
            memory.close()


if __name__ == '__main__':
    main()
