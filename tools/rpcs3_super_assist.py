#!/usr/bin/env python3
"""Opt-in owned Striker super refill for the supported Destiny 1.24 test ELF.

Run inside the custom Linux RPCS3 container. Inspect by default; --fill performs
one refill, --maintain-seconds repeats for a bounded interval. Does not cast,
change enemies, or advance mission state. Stops if the player identity changes.
"""
import argparse
import json
import math
from pathlib import Path
import struct
import time

from rpcs3_vitality_assist import inspect, component_is_current

DEFINITION, SCHEMA = 0x80A73E7B, 0x80802AFE
ENERGY, PUBLISHED = 0x19C, 0x8B0
# Exactly1 bypasses the game's final charging tick and leaves the published
# value stale. One native tick from here clamps to1 and signals super readiness.
REFILL = .9999


def inspect_energy(client):
    state = inspect(client, DEFINITION, SCHEMA, (ENERGY, PUBLISHED))
    if any(not math.isfinite(v) or not 0 <= v <= 1.01 for v in state['limits']):
        raise RuntimeError('unexpected super energy state')
    state['energy'], state['published'] = state.pop('limits')
    return state


def refill(client, state, log):
    base = state['component']
    guard = client.read_many([('read32', base+i) for i in (0, 8, 0x1C)])
    if guard != [DEFINITION, SCHEMA, state['owner']] or not component_is_current(client, base):
        raise RuntimeError('owned super component changed before refill')
    if state['energy'] >= REFILL:
        return False
    bits = struct.unpack('>I', struct.pack('>f', REFILL))[0]
    log.write(json.dumps(dict(time=time.time(), status='planned', before=state,
                             address=base+ENERGY, value=REFILL))+'\n')
    log.flush()
    client.write_many([('write32', base+ENERGY, bits)])
    # The simulation may already have consumed this value. Validate identity,
    # not exact equality with a charging float that legitimately changes.
    if client.read_many([('read32', base+i) for i in (0, 8, 0x1C)]) != guard or not component_is_current(client, base):
        raise RuntimeError('component moved during refill; inspect receipt')
    log.write(json.dumps(dict(time=time.time(), status='written', owner=state['owner']))+'\n')
    log.flush()
    return True


def main():
    from rpcs3ctl import PineClient
    ap = argparse.ArgumentParser(description=__doc__)
    modes = ap.add_mutually_exclusive_group()
    modes.add_argument('--fill', action='store_true')
    modes.add_argument('--maintain-seconds', type=float)
    ap.add_argument('--output', type=Path)
    ap.add_argument('--ipc-port', type=int, default=28012)
    args = ap.parse_args()
    if args.maintain_seconds is not None and not 0 < args.maintain_seconds <= 600:
        ap.error('maintenance must be in (0,600] seconds')
    client = PineClient(args.ipc_port)
    initial = inspect_energy(client)
    print(json.dumps(initial), flush=True)
    if not args.fill and args.maintain_seconds is None:
        return
    if args.output is None:
        ap.error('writes require a new --output receipt')
    deadline = time.monotonic()+(args.maintain_seconds or 0)
    last_valid = time.monotonic()
    with args.output.open('x') as log:
        state = initial
        while True:
            if (state['pid'], state['owner']) != (initial['pid'], initial['owner']):
                raise RuntimeError('emulator/player changed; refill stopped')
            refill(client, state, log)
            if args.fill or time.monotonic() >= deadline:
                break
            while True:
                time.sleep(.25)
                if time.monotonic() >= deadline:
                    return
                try:
                    state = inspect_energy(client)
                    last_valid = time.monotonic()
                    break
                except RuntimeError:
                    # Super animation temporarily uses a different camera. No
                    # writes until the same living first-person owner returns.
                    if time.monotonic()-last_valid > 12:
                        raise


if __name__ == '__main__':
    main()
