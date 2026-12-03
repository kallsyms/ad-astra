#!/usr/bin/env python3
"""Supervise qualified player-only assists for an owned build 56578 solo trial."""

import argparse
import math
from pathlib import Path
import signal
import struct
import time

from assist_memory import Memory, PlayerChanged
from damage_observe import check_image, load_contract
from player_position import NoLiveBody
import super_assist
import vitality_refresh

POLL_SECONDS = .15
LIFE_TRANSITION = (NoLiveBody, PlayerChanged, vitality_refresh.NativeLifeEnded)


class SuperWatch:
    def __init__(self):
        self.previous = None
        self.rises = 0
        self.pending_until = None

    def poll(self, memory, player, component, record):
        sample = super_assist.inspect(memory, player, component, allow_expiry=True)
        previous, self.previous = self.previous, sample
        if self.pending_until is not None:
            if super_assist.native_ready(sample):
                record('super_ready', source='refill', after=sample)
                self.pending_until = None
            elif time.monotonic() >= self.pending_until:
                raise ValueError('native readiness was not observed after refill; no retry')
            return
        if super_assist.native_ready(sample):
            self.rises = 0
            if previous is None or not super_assist.native_ready(previous):
                record('super_ready', source='native', after=sample)
            return
        if previous is not None and super_assist.native_ready(previous):
            record('super_spent', after=sample)
        if (previous is None or sample['available_charges'] != 0 or
                previous['available_charges'] != 0 or
                not 0 < previous['energy'] < sample['energy'] < super_assist.REFILL or
                not 0 < sample['published']):
            self.rises = 0
            return
        self.rises += 1
        if self.rises == 1:
            record('super_recharge_detected', after=sample)
        if self.rises < 3:
            return
        self.rises = 0

        def record_write(status, **fields):
            record(f'super_{status}', **fields)

        after = super_assist.write_refill(memory, player, component, sample, record_write)
        if after is None:
            return
        self.previous = after
        if super_assist.native_ready(after):
            record('super_ready', source='refill', after=after)
        else:
            self.pending_until = time.monotonic() + 5


def life_key(player):
    return player['body'], player['owner']


def supervise(memory, first_body, super_name, health_contract, seconds, record, stopping):
    player = memory.player()
    if player['body'] != first_body:
        raise ValueError('expected initial solo body changed')
    retired = set()
    deadline = time.monotonic() + seconds

    def record_health(status, **fields):
        record(f'health_{status}', **fields)

    while not stopping() and time.monotonic() < deadline:
        key = life_key(player)
        watch = SuperWatch()
        try:
            components = memory.owned_components(player)
            super_component = None
            damage_component = None
            if super_name:
                _, super_component = super_assist.discover(memory, super_name, player, components)
                super_assist.inspect(memory, player, super_component, allow_expiry=True)
            if health_contract is not None:
                check_image(memory, health_contract)
                _, damage_component = vitality_refresh.discover(memory, player, components)
                vitality_refresh.inspect(memory, player, damage_component)
            record('life_qualified', player=player, damage_component=damage_component,
                   super_component=super_component, super_name=super_name)
            while not stopping() and time.monotonic() < deadline:
                if damage_component is not None:
                    observed = vitality_refresh.inspect(memory, player, damage_component)
                    vitality_refresh.refresh(memory, player, damage_component, observed, record_health)
                if super_component is not None:
                    watch.poll(memory, player, super_component, record)
                time.sleep(min(POLL_SECONDS, max(0, deadline - time.monotonic())))
            if watch.pending_until is not None:
                raise ValueError('super readiness was unconfirmed at shutdown; inspect the journal')
            break
        except LIFE_TRANSITION as error:
            if watch.pending_until is not None:
                raise ValueError('life changed before native super readiness; no retry') from error
            retired.add(key)
            record('life_retired', body=key[0], owner=key[1], reason=str(error))
        while not stopping() and time.monotonic() < deadline:
            try:
                player = memory.player()
                if life_key(player) not in retired:
                    break
            except (NoLiveBody, PlayerChanged):
                pass
            time.sleep(min(POLL_SECONDS, max(0, deadline - time.monotonic())))
    record('stopped', reason='signal' if stopping() else 'elapsed')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('pid', type=int, help='host PID of the owned emulator')
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--body', type=lambda value: int(value, 16), required=True,
                        help='expected initial solo body handle in hex')
    parser.add_argument('--super', choices=super_assist.SUPER_COMPONENTS,
                        help='refill this super after native recharge resumes')
    parser.add_argument('--health-contract', type=Path,
                        help='opt in to qualified current-meter0 refresh')
    parser.add_argument('--seconds', type=float, required=True)
    parser.add_argument('--output', type=Path, required=True, help='new durable JSONL journal')
    args = parser.parse_args()
    if args.super is None and args.health_contract is None:
        parser.error('select --super, --health-contract or both')
    if not math.isfinite(args.seconds) or not 0 < args.seconds <= 600:
        parser.error('--seconds must be finite and within (0,600]')

    stop_requested = False

    def request_stop(signum, frame):
        nonlocal stop_requested
        stop_requested = True

    for number in (signal.SIGINT, signal.SIGTERM):
        signal.signal(number, request_stop)
    memory = None
    try:
        health_contract = load_contract(args.health_contract) if args.health_contract else None
        memory = Memory(args.pid, writable=True)
        if memory.start_ticks != args.start_ticks:
            raise ValueError('expected emulator process lifetime changed')
        with args.output.open('x') as journal:
            def record(status, **fields):
                super_assist.event(journal, status, **fields)
                if status in ('life_qualified', 'life_retired', 'super_ready', 'stopped', 'refused'):
                    print(status, flush=True)

            try:
                record('started', pid=args.pid, start_ticks=args.start_ticks, seconds=args.seconds,
                       super_name=args.super, current_meter0=health_contract is not None)
                supervise(memory, args.body, args.super, health_contract, args.seconds, record,
                          lambda: stop_requested)
            except (OSError, ValueError, struct.error) as error:
                record('refused', reason=str(error))
                raise
    except (OSError, ValueError, struct.error) as error:
        parser.exit(1, f'{error}\n')
    finally:
        if memory is not None:
            memory.close()


if __name__ == '__main__':
    main()
