"""Bounded current-meter0 refill of one exact, live build 56578 Guardian.

Source and limits: notes/ps4-damage-observation.md. Incoming damage remains
native; this diagnostic assist refills only the first current resource float.
It never changes maxima, secondary meters, death flags, targets or mission state.
"""
import argparse
import hashlib
import json
import math
import os
import signal
from pathlib import Path
import struct
import time

from assist_memory import Memory, PlayerChanged
from damage_observe import array, check_image, load_contract
from player_position import NoLiveBody
from vitality_assist import discover


class NativeLifeEnded(ValueError):
    """The damage component has reached a boundary that cannot be healed."""


def inspect(memory, player, component):
    base = memory.component(component, player)
    if memory.u32(base + 0x30C) & 1:
        raise NativeLifeEnded('native player dead bit is set')
    raw = array(memory, base, 0x2F0, 4, 0x808028DF, 4)
    values = struct.unpack('<4f', raw)
    if not all(math.isfinite(value) and 0 <= value <= 1 for value in values):
        raise ValueError('current meter fractions are outside source bounds')
    # Incoming damage can empty meter0 while the Guardian remains alive.
    if values[1] <= 0:
        raise NativeLifeEnded('current meter1 is depleted; no revival is permitted')
    secondary = array(memory, base, 0x318, 4, 0x80802C31, 40)
    if memory.component(component, player) != base:
        raise ValueError('damage component moved during observation')
    if memory.u32(base + 0x30C) & 1:
        raise NativeLifeEnded('native death began during observation')
    header = base + 0x2F8 + memory.read(base + 0x2F8, 'q')[0]
    return base, header + 16, raw, secondary, values


def refresh(memory, player, component, observed, record):
    base, address, raw, secondary, values = observed
    if values[0] == 1:
        return False
    if inspect(memory, player, component)[:4] != (base, address, raw, secondary):
        record('native-changed-before-write', attempted=False)
        return False
    record('planned', meter=0, before=values[0], requested=1.0,
           current_array_address=address)
    if inspect(memory, player, component)[:4] != (base, address, raw, secondary):
        record('native-changed-at-boundary', attempted=False)
        return False
    if memory.read(address, 'f')[0] != values[0]:
        record('native-changed-at-boundary', attempted=False)
        return False
    memory.write(address, struct.pack('<f', 1.0))
    immediate = memory.read(address, 'f')[0]
    record('immediate-readback', meter=0, value=immediate)
    if immediate != 1.0:
        raise ValueError('immediate refresh readback differs; no retry')
    try:
        after = inspect(memory, player, component)
    except (NativeLifeEnded, NoLiveBody, PlayerChanged) as error:
        raise ValueError(f'life changed after the vitality write; no retry: {error}') from error
    record('post-write-observation', fractions=after[4],
           same_base=after[0] == base, same_address=after[1] == address,
           secondary_before_sha256=hashlib.sha256(secondary).hexdigest(),
           secondary_after_sha256=hashlib.sha256(after[3]).hexdigest())
    if after[:2] != (base, address):
        raise ValueError('current array identity changed after write; no retry')
    record('verified', meter=0, written_value=immediate,
           observed_after=after[4], native_dead_bit=False,
           native_changed_after=(after[3] != secondary or after[4] != (1.0, *values[1:])))
    return True


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('pid', type=int)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--body', required=True)
    parser.add_argument('--contract', type=Path, required=True)
    parser.add_argument('--refresh', action='store_true')
    parser.add_argument('--once', action='store_true')
    parser.add_argument('--seconds', type=float, default=0)
    parser.add_argument('--output', type=Path)
    args = parser.parse_args()
    if not math.isfinite(args.seconds) or not 0 <= args.seconds <= 600:
        parser.error('duration must be finite and within 0..600 seconds')
    if args.refresh != (args.output is not None):
        parser.error('refresh requires a new output journal')

    stop_requested = False

    def request_stop(signum, frame):
        nonlocal stop_requested
        stop_requested = True

    memory = Memory(args.pid, writable=args.refresh)
    journal = None
    old_handlers = {number: signal.getsignal(number) for number in (signal.SIGINT, signal.SIGTERM)}
    try:
        for number in old_handlers:
            signal.signal(number, request_stop)
        if memory.start_ticks != args.start_ticks:
            raise ValueError('owned process lifetime changed')
        check_image(memory, load_contract(args.contract))
        player, component = discover(memory)
        if f"{player['body']:08x}" != args.body:
            raise ValueError('owned body changed')
        if args.output:
            journal = args.output.open('x', buffering=1)

        def record(kind, **fields):
            row = dict(time_unix=time.time(), kind=kind, **fields)
            if journal:
                journal.write(json.dumps(row) + '\n')
                journal.flush()
                if kind in ('planned', 'verified', 'stopped'):
                    os.fsync(journal.fileno())
            print(json.dumps(row), flush=True)

        record('started', player=player, component=component, seconds=args.seconds,
               operation='owned current-meter0 only' if args.refresh else 'read-only')
        deadline = time.monotonic() + args.seconds
        while not stop_requested:
            observed = inspect(memory, player, component)
            record('observed', fractions=observed[4], native_dead_bit=False)
            if not args.refresh:
                break
            if refresh(memory, player, component, observed, record) and args.once:
                break
            if time.monotonic() >= deadline:
                break
            time.sleep(min(.25, max(0, deadline - time.monotonic())))
        record('stopped', restoration='current resource retains the heal; no old damage is reapplied')
    finally:
        memory.close()
        if journal:
            journal.close()
        for number, handler in old_handlers.items():
            signal.signal(number, handler)


if __name__ == '__main__':
    main()
