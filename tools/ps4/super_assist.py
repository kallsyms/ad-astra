#!/usr/bin/env python3
"""One opt-in super refill for an owned build 56578 solo Guardian.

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

from assist_memory import Memory, PlayerChanged
from player_position import NoLiveBody

SUPER_COMPONENTS = {
    'golden-gun': (0x80A6A0AB, 0x1450, 0x808023E7),
    'hammer-of-sol': (0x80A7E2AC, 0x15D0, 0x808023E7),
}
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


def discover(memory, super_name='golden-gun', player=None, components=None):
    if player is None:
        player = memory.player()
    if components is None:
        components = memory.owned_components(player)
    candidates = [entry for entry in components
                  if (entry['definition'], entry['view'], entry['schema']) ==
                  SUPER_COMPONENTS[super_name]]
    if len(candidates) != 1:
        raise ValueError(f'expected one owned {super_name} component, found {len(candidates)}')
    return player, candidates[0]


def inspect(memory, player, component, *, allow_expiry=False):
    if (component['definition'], component['view'], component['schema']) not in SUPER_COMPONENTS.values():
        raise ValueError('unsupported super component')
    for address, expected in CODE:
        if memory.read(address, f'{len(expected)}s')[0] != expected:
            raise ValueError('native super instruction fingerprint changed')
    base = memory.component(component, player)
    energy = memory.read(base + ENERGY, 'f')[0]
    published = memory.read(base + PUBLISHED, 'f')[0]
    maximum, used = memory.u32(base + MAX_CHARGES), memory.u32(base + USED_CHARGES)
    if maximum != 1 or used not in (0, 1):
        raise ValueError('super charge counters differ from the qualified layout')
    # The Hammer's native publication briefly undershoots zero at expiry.
    # This state may be observed, but never qualifies as recharge.
    minimum = -.01 if allow_expiry and energy == 0 and used == 1 else 0
    if (not math.isfinite(energy) or not 0 <= energy <= 1.01 or
            not math.isfinite(published) or not minimum <= published <= 1.01):
        raise ValueError('super energy outside the qualified range')
    memory.component(component, player)
    return dict(player=memory.guard_player(player), component=component,
                energy=energy, published=published, available_charges=maximum - used)


def event(log, status, **fields):
    log.write(json.dumps(dict(time_unix=time.time(), status=status, **fields)) + '\n')
    log.flush()
    os.fsync(log.fileno())


def observe_recharge(memory, player, component):
    """The active supers drain this field; require actual native recharge."""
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


def native_ready(sample):
    return (sample['energy'] >= 1 and sample['published'] >= .99 and
            sample['available_charges'] == 1)


def write_refill(memory, player, component, charging, record):
    """Return the sample after one write, or None if native readiness won."""
    current = inspect(memory, player, component)
    if current['energy'] >= REFILL:
        return None
    if current['energy'] < charging['energy'] or current['available_charges'] != 0:
        raise ValueError('native recharge phase changed before the write')
    record('planned', before=current, offset=ENERGY, requested=REFILL)
    base = memory.component(component, player)
    energy = memory.read(base + ENERGY, 'f')[0]
    if energy >= REFILL:
        record('write_skipped', reason='native recharge reached the target at the write boundary')
        return None
    if not current['energy'] <= energy < REFILL or memory.u32(base + USED_CHARGES) != 1:
        raise ValueError('native recharge phase changed at the write boundary')
    memory.write(base + ENERGY, struct.pack('<f', REFILL))
    # An exception after this write is terminal. Never retry an uncertain write.
    try:
        after = inspect(memory, player, component)
    except (NoLiveBody, PlayerChanged) as error:
        raise ValueError(f'life changed after the super write; no retry: {error}') from error
    record('written', after=after)
    return after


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
        def record(status, **fields):
            event(log, status, **fields)

        after = write_refill(memory, player, component, charging, record)
        if after is None:
            current = inspect(memory, player, component)
            event(log, 'skipped', reason='native recharge reached the target before the write')
            return current
        deadline = time.monotonic() + 5
        while True:
            if native_ready(after):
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
    parser.add_argument('--super', choices=SUPER_COMPONENTS, default='golden-gun',
                        help='exact owned super to inspect or refill')
    parser.add_argument('--start-ticks', type=int, help='expected emulator process start ticks')
    parser.add_argument('--body', type=lambda value: int(value, 16), help='expected solo body handle in hex')
    parser.add_argument('--fill', action='store_true', help='one qualified charge refill')
    parser.add_argument('--output', type=Path, help='new JSONL journal, required for --fill')
    args = parser.parse_args()
    if args.fill != (args.output is not None):
        parser.error('--fill requires a new --output journal; --output requires --fill')
    memory = None
    try:
        memory = Memory(args.pid, writable=args.fill)
        player, component = discover(memory, args.super)
        if args.start_ticks is not None and player['start_ticks'] != args.start_ticks:
            raise ValueError('expected emulator process lifetime changed')
        if args.body is not None and player['body'] != args.body:
            raise ValueError('expected solo player body changed')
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
