#!/usr/bin/env python3
"""Observe the exact native Siege rig's damage meters, motion and player position."""

import argparse
from contextlib import closing
import json
import math
import os
from pathlib import Path
import struct
import time

from assist_memory import ABSENT, Memory
from damage_observe import GUEST_BASE, check_image, load_contract, managed_binding, observe, resource
from player_position import ACCESSORS
from roi_siva_carry_observe import object_row
from roi_vosik_room_observe import check_device_image, device_values
from route_follow import ActivityTrace, Stopped, guard_socket


CURRENT_SLICE = 184
CONFIG = 0x8179F62E
DAMAGE = 0x8179F6A1
DEVICE = 0x8179F69E
COMPONENTS = {DAMAGE: (2384, 0x80AAC4E7), DEVICE: (2120, 0x808025E3)}
MANAGER = GUEST_BASE + 0x25D9B50
DEFAULT_CONTRACT = (Path(__file__).resolve().parents[2] / 'progress_logs' /
                    'ps4-port' / 'roi-raid-siege-observation-source.json.gz')


def find_rig(memory, contract):
    count, capacity = memory.u32(MANAGER + 0x98), memory.u32(MANAGER + 0x94)
    if memory.u32(MANAGER + 0x90) != 56 or not 0 < count <= capacity <= 1024:
        raise ValueError('Siege allocation array differs')
    pool = memory.pointer(MANAGER + 0x88)
    slots, = memory.read(pool, f'{count * 56}s')
    result = []
    for index in range(count):
        tag, displacement = struct.unpack_from('<I4xQ', slots, index * 56 + 32)
        if tag == ABSENT:
            continue
        try:
            runtime = resource(memory, tag) + displacement
            if memory.u32(runtime) != CONFIG:
                continue
            handle, owner = memory.u32(runtime + 32), memory.u32(runtime + 0x394)
            if owner == ABSENT or handle & 8191 != index:
                continue
            binding = managed_binding(memory, contract, CONFIG, handle, owner)
            row = object_row(memory, owner)
            if binding[0] == runtime and not memory.u32(row + 4) & 1:
                result.append((handle, owner, binding))
        except (OSError, ValueError, struct.error):
            continue
    if memory.pointer(MANAGER + 0x88) != pool or len(result) != 1:
        raise ValueError('need one exact current native bound Siege rig')
    return result[0]


def find_components(memory, owner):
    if memory.u32(ACCESSORS + 0x10) != 0x20:
        raise ValueError('Siege component pool stride differs')
    pool = memory.pointer(ACCESSORS + 8)
    mask, = memory.read(ACCESSORS + 0x28, 'i')
    slots, = memory.read(pool, f'{8192 * 0x20}s')
    result = {}
    for index in range(8192):
        link, = struct.unpack_from('<Q', slots, index * 0x20 + 8)
        address = (pool + index * 0x20 - (link & mask)) % (1 << 64)
        if not 0x200000000 <= address < 0x400000000:
            continue
        try:
            header, = memory.read(address, '48s')
            tag, view, schema = struct.unpack_from('<I4xQI', header)
            handle, holder = struct.unpack_from('<I4xI', header, 0x24)
            if (holder != owner or COMPONENTS.get(tag) != (view, schema) or
                    handle & 8191 != index or memory.resolve(handle) != address or
                    memory.read(address, '48s') != (header,)):
                continue
        except (OSError, ValueError, struct.error):
            continue
        result.setdefault(tag, []).append((address, handle, owner))
    if (memory.pointer(ACCESSORS + 8) != pool or
            any(len(result.get(tag, ())) != 1 for tag in COMPONENTS)):
        raise ValueError('need exact damage and device identities for the bound rig')
    return {tag: result[tag][0] for tag in COMPONENTS}


def rig_sample(memory, contract, rig, components):
    managed, owner, expected = rig
    if managed_binding(memory, contract, CONFIG, managed, owner) != expected:
        raise Stopped('owned Siege allocation changed')
    row = object_row(memory, owner)
    position = memory.read(row + 0xE0, 'fff')
    if memory.u32(row + 4) & 1 or not all(map(math.isfinite, position)):
        raise Stopped('native Siege rig retired')
    definition = contract['siege_binding']['damage']
    damage = observe(memory, contract, owner, components[DAMAGE][1], definition)
    address, handle, _ = components[DEVICE]
    tag, view, schema = memory.read(address, 'I4xQI')
    if tag != DEVICE or (view, schema) != COMPONENTS[DEVICE] or memory.resolve(handle) != address:
        raise Stopped('native Siege device generation or definition changed')
    motion = device_values(memory, components[DEVICE])
    if managed_binding(memory, contract, CONFIG, managed, owner) != expected or object_row(memory, owner) != row:
        raise Stopped('owned Siege allocation changed during observation')
    return dict(managed=f'{managed:08x}', owner=f'{owner:08x}', position=position,
                dead=damage['native_dead_bit'], meters=damage['meters'], motion=motion)


def run(args, memory, trace, contract):
    if memory.start_ticks != args.start_ticks:
        raise ValueError('owned process lifetime differs')
    check_image(memory, contract)
    check_device_image(memory)
    scene, player = trace.observe(), memory.player()
    if scene['current_slice'] != CURRENT_SLICE or player['body'] != args.body:
        raise ValueError('expected native Siege Current 184 and the operator’s supplied Guardian body')
    guard_socket(memory.proc, trace.endpoints)
    rig = find_rig(memory, contract)
    components = find_components(memory, rig[1])
    with args.output.open('x') as output:
        deadline = time.monotonic() + args.seconds
        while time.monotonic() < deadline:
            began = time.time_ns()
            if trace.observe() != scene:
                raise Stopped('Siege admission or Current changed')
            frame_before = trace.order
            guard_socket(memory.proc, trace.endpoints)
            memory.guard_player(player)
            try:
                sample = rig_sample(memory, contract, rig, components)
                status = 'sampled'
            except (OSError, ValueError, struct.error) as error:
                sample, status = None, str(error)
            position = memory.guard_player(player)['position']
            if trace.observe() != scene:
                raise Stopped('Siege admission or Current changed during observation')
            print(json.dumps(dict(began_unix_ns=began, ended_unix_ns=time.time_ns(),
                                  frame_before=frame_before, frame_after=trace.order, read_only=True,
                                  scene=scene, pid=memory.pid, start_ticks=memory.start_ticks,
                                  body=f"{player['body']:08x}", position=position, rig=sample, status=status)),
                  file=output, flush=True)
            time.sleep(args.interval_ms / 1000)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('pid', type=int)
    parser.add_argument('trace', type=Path)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--body', type=lambda value: int(value, 16), required=True)
    parser.add_argument('--seconds', type=int, default=22)
    parser.add_argument('--interval-ms', type=int, default=125)
    parser.add_argument('--contract', type=Path, default=DEFAULT_CONTRACT)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    if not 1 <= args.seconds <= 60 or not 75 <= args.interval_ms <= 1000:
        parser.error('use 1–60 seconds and a 75–1000 ms interval')
    try:
        contract = load_contract(args.contract)
        with closing(Memory(args.pid, writable=False)) as memory, args.trace.open('rb') as stream:
            started = (time.time() - time.clock_gettime(time.CLOCK_BOOTTIME)
                       + memory.start_ticks / os.sysconf('SC_CLK_TCK'))
            run(args, memory, ActivityTrace(args.trace, stream, started), contract)
    except (OSError, Stopped, ValueError, KeyError, struct.error) as error:
        parser.exit(1, f'{error}\n')


if __name__ == '__main__':
    main()
