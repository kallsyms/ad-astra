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
REFILL = struct.unpack('>f', struct.pack('>f', .9999))[0]


def inspect_energy(client, probe=None):
    state = (probe.read() if probe is not None else
             inspect(client, DEFINITION, SCHEMA, (ENERGY, PUBLISHED)))
    if any(not math.isfinite(v) for v in state['limits']):
        raise RuntimeError(f"non-finite super energy state: {state['limits']!r}")
    if any(not 0 <= v <= 1.01 for v in state['limits']):
        message = f"super energy outside supported range: {state['limits']!r}"
        if probe is not None:
            # An ongoing read may catch a native energy transition. Do not
            # clamp it or write through it: retain the original owner/deadline
            # and wait for a fresh, fully validated sample. Initial discovery
            # still requires supported values before assistance can start.
            from rpcs3_assist_probe import AssistSuspended
            raise AssistSuspended(message)
        raise RuntimeError(message)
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
    run_refills(client, initial, args.maintain_seconds, args.output)


def run_refills(client, initial, seconds, output):
    from rpcs3_assist_probe import AssistSuspended, OwnedComponentProbe
    if seconds is not None and not 0 < seconds <= 600:
        raise ValueError('maintenance must be in (0,600] seconds')
    deadline = time.monotonic()+(seconds or 0)
    probe = OwnedComponentProbe(client, initial, DEFINITION, SCHEMA, (ENERGY, PUBLISHED))
    with output.open('x') as log:
        first = True
        while first or time.monotonic() < deadline:
            first = False
            try:
                state = inspect_energy(client, probe)
                probe.guard(state)
            except AssistSuspended as exc:
                # Retain the original deadline; no write follows this read.
                log.write(json.dumps(dict(time=time.time(), status='suspended', reason=str(exc)))+'\n')
                log.flush()
            else:
                # Never treat an exception after entering refill as a retryable
                # read suspension, including a failure after its write.
                refill(client, state, log)
            if seconds is None or time.monotonic() >= deadline:
                return
            time.sleep(.25)


if __name__ == '__main__':
    main()
