#!/usr/bin/env python3
"""Read the original Splicer's Den devices and the current Guardian's protection."""

import argparse
from contextlib import closing
import hashlib
import json
import math
import os
from pathlib import Path
import struct
import time

from assist_memory import Memory
from damage_observe import GUEST_BASE, check_image, load_contract, observe
from player_position import ACCESSORS
from roi_siva_carry_observe import object_row
from route_follow import ActivityTrace, Stopped, guard_socket


CURRENT_SLICE = 192
LOCK_DEVICE = 0x817A474B
LOCK_DAMAGE = 0x817A474C
LIGHT_DEVICE = 0x80CEAB70
INVINCIBILITY = 0x80AAA3A5
GUARDIAN_DAMAGE = 0x80A6A128
DISPENSER_DEVICE = 0x817EB3F9
DISPENSER_GRAPH = 0x817EB400
ASSETS = {
    LOCK_DEVICE: (2120, 0x808025E3),
    LOCK_DAMAGE: (2208, 0x80AAC4E7),
    LIGHT_DEVICE: (2120, 0x808025E3),
    INVINCIBILITY: (600, 0x80802698),
    GUARDIAN_DAMAGE: (2600, 0x80AAC4E7),
    DISPENSER_DEVICE: (2120, 0x808025E3),
    DISPENSER_GRAPH: (5560, 0x80800610),
}
ROOMS = (
    (0xD14B246FB3B36423, 0x299B9F6CF050D33A, 218),
    (0x068E5C8E755E4F60D, 0xAC574E76E56EA47A, 224),
    (0x465075D6A4C96484, 0x8E1A2CB85F2EA0B2, 231),
    (0x9E620094A2DABA96, 0x92074A93F973316C, 244),
)
ROOM_IDENTITIES = frozenset(identity for lock, light, _ in ROOMS for identity in (lock, light))
# Authored 817a474c+0x8a0 meter rows at definition +0x2e8.
LOCK_DEFINITION = dict(definition='817a474c', view=2208, schema='80aac4e7',
                       meters=[dict(flags=0, scale=scale) for scale in (1.0, 0.0, 0.009999999776482582)])
DEVICE_FINGERPRINTS = (
    (0x322890, 0xB0, 'de794d1c8dc087232b981c8037b2f319673f61aa62e5bf403059db6e5c52ab12'),
    (0x32DDA1, 0x10, '6e28f1bcf3f914a2c44aa3ca510584205d01726690c2bb90a140cf8109d4adbd'),
    (0x403EA9, 0x25, '8ef904afb94cffced041455e39d3c9e240dbdcfe872b663136acc29e6105557a'),
    (0x5D2E00, 8, '649059c31cf414a5fd7386c2cf72d97aa4399d93a30d17131bb4f1da8f1eff39'),
    (0x4041D8, 0x32, '2ff0617b4a0e7621b77747792da9251c66704795beea85da80c0eb9a6fdde04d'),
    (0x4F6160, 0x19, 'ddf475db337ae6b54c7a8d008a8714586b76ac81a16bf6eb7a1f094ba609e4d0'),
)
DEFAULT_CONTRACT = (Path(__file__).resolve().parents[2] / 'progress_logs' /
                    'ps4-port' / 'orbis-damage-status-contract.json.gz')


def check_device_image(memory):
    for start, length, digest in DEVICE_FINGERPRINTS:
        raw, = memory.read(GUEST_BASE + start, f'{length}s')
        if hashlib.sha256(raw).hexdigest() != digest:
            raise ValueError(f'room observer fingerprint differs at {start:08x}')


def selected_components(memory, guardian, identities=ROOM_IDENTITIES):
    pool = memory.pointer(ACCESSORS + 8)
    if memory.u32(ACCESSORS + 0x10) != 0x20:
        raise ValueError('component pool stride changed')
    mask, = memory.read(ACCESSORS + 0x28, 'i')
    slots, = memory.read(pool, f'{8192 * 0x20}s')
    samples = {}
    coherent = True
    for index in range(8192):
        link, = struct.unpack_from('<Q', slots, index * 0x20 + 8)
        address = (pool + index * 0x20 - (link & mask)) % (1 << 64)
        if not 0x200000000 <= address < 0x400000000:
            continue
        try:
            header, = memory.read(address, '48s')
        except (OSError, ValueError):
            continue
        tag, view, schema = struct.unpack_from('<I4xQI', header)
        if ASSETS.get(tag) != (view, schema):
            continue
        handle, owner = struct.unpack_from('<I4xI', header, 0x24)
        personal = tag in (INVINCIBILITY, GUARDIAN_DAMAGE)
        if personal and owner != guardian:
            continue
        try:
            if (handle & 8191 != index or memory.resolve(handle) != address or
                    memory.read(address, '48s') != (header,)):
                raise ValueError('component lifetime changed during scan')
            row = object_row(memory, owner)
            if memory.u32(row + 4) & 1:
                continue
            identity = guardian if personal else memory.pointer(row + 0xA0)
            if not personal and identity not in identities:
                continue
            if object_row(memory, owner) != row:
                raise ValueError('live object changed during scan')
            samples.setdefault((identity, tag), []).append((address, handle, owner))
        except (OSError, ValueError, struct.error):
            coherent = False
    if memory.pointer(ACCESSORS + 8) != pool:
        raise ValueError('component pool moved during observation')
    return samples, coherent


def device_values(memory, component):
    address, handle, owner = component

    def read():
        current, target = memory.read(address + 0x2B8, 'f8xf')
        applied, immediate = memory.read(address + 0x740, 'II')
        return current, target, applied, immediate

    initial = read()
    if (memory.resolve(handle) != address or memory.u32(address + 0x2C) != owner or
            read() != initial or not all(math.isfinite(value) for value in initial[:2])):
        raise ValueError('device changed while sampling current and target')
    current, target, applied, immediate = initial
    return dict(entity=f'{owner:08x}', component=f'{handle:08x}', current=current,
                target=target, applied_revision=applied, immediate_revision=immediate)


def room_sample(memory, contract, components, room):
    lock, light, volume = ROOMS[room]
    result = dict(room=room, lock_identity=f'{lock:016x}', light_identity=f'{light:016x}',
                  force_field_f4=57 + 3 * room, force_field_f22=58 + 3 * room,
                  light_f22=59 + 3 * room, occupancy_f28=149 + room, volume_f58=volume)
    lock_device = components.get((lock, LOCK_DEVICE), [])
    lock_damage = components.get((lock, LOCK_DAMAGE), [])
    light_device = components.get((light, LIGHT_DEVICE), [])
    result['match_counts'] = dict(lock_device=len(lock_device), lock_damage=len(lock_damage),
                                  light_device=len(light_device))
    if any(len(matches) > 1 for matches in (lock_device, lock_damage, light_device)):
        result['status'] = 'ambiguous'
        return result
    if light_device:
        try:
            result['light'] = device_values(memory, light_device[0])
        except (ValueError, OSError, struct.error):
            result['light_status'] = 'transient'
    if len(lock_device) != 1 or len(lock_damage) != 1:
        result['status'] = 'lock-components-absent'
        return result
    if lock_device[0][2] != lock_damage[0][2]:
        result['status'] = 'different-lock-lifetimes'
        return result
    try:
        device = device_values(memory, lock_device[0])
        _, damage_component, owner = lock_damage[0]
        damage = observe(memory, contract, owner, damage_component, LOCK_DEFINITION)
        if (device_values(memory, lock_device[0]) != device or
                memory.pointer(object_row(memory, owner) + 0xA0) != lock):
            raise ValueError('room lock changed while sampling damage')
        result.update(status='observed', device=device, damage=damage_values(damage))
    except (ValueError, OSError, struct.error) as error:
        result.update(status='transient', detail=str(error))
    return result


def damage_values(damage):
    return {key: damage[key] for key in ('at_unix', 'component', 'native_dead_bit', 'base_vitality', 'meters')}


def dispenser_sample(memory, components, row):
    identity = int(row['identity'], 16)
    devices = components.get((identity, DISPENSER_DEVICE), [])
    graphs = components.get((identity, DISPENSER_GRAPH), [])
    result = dict(f22=row['index'], placement=row['identity'], device_count=len(devices),
                  graph_count=len(graphs), same_entity=False)
    if len(devices) == 1:
        try:
            result['device'] = device_values(memory, devices[0])
        except (ValueError, OSError, struct.error):
            result['device_status'] = 'transient'
    if len(graphs) == 1:
        address, handle, owner = graphs[0]
        try:
            if (memory.resolve(handle) == address and memory.u32(address + 0x2C) == owner and
                    memory.pointer(object_row(memory, owner) + 0xA0) == identity):
                result['graph_component'] = f'{handle:08x}'
                result['same_entity'] = 'device' in result and devices[0][2] == owner
        except (ValueError, OSError, struct.error):
            result['graph_status'] = 'transient'
    return result


def guardian_sample(memory, contract, components, player):
    guardian = player['owner']
    effects = components.get((guardian, INVINCIBILITY), [])
    damage = components.get((guardian, GUARDIAN_DAMAGE), [])
    protection = dict(attachment_components=[], effect_identifier='aab4e62c', damage_flags=None)
    for address, handle, owner in effects:
        try:
            if memory.resolve(handle) == address and memory.u32(address + 0x2C) == owner:
                protection['attachment_components'].append(f'{handle:08x}')
        except (ValueError, OSError, struct.error):
            protection['attachment_status'] = 'transient'
    if len(damage) == 1:
        address, handle, owner = damage[0]
        try:
            flags, = memory.read(address + 0x30C, 'B')
            meters = observe(memory, contract, owner, handle, contract['definitions'][0], player)
            if memory.read(address + 0x30C, 'B') != (flags,):
                raise ValueError('player damage flags changed while sampling damage')
            protection.update(damage_flags=flags, damage_invulnerable_bit=bool(flags & 2),
                              guardian_damage=damage_values(meters))
        except (ValueError, OSError, struct.error):
            protection['guardian_damage_status'] = 'transient'
    return protection


def run(args, memory, trace, contract):
    check_image(memory, contract)
    check_device_image(memory)
    if memory.start_ticks != args.start_ticks:
        raise ValueError('owned process lifetime differs')
    scene, player = trace.observe(), memory.player()
    if scene['current_slice'] != CURRENT_SLICE:
        raise ValueError('expected native Splicer’s Den Current 192')
    dispenser_rows = []
    if args.dispenser_contract:
        data = json.loads(args.dispenser_contract.read_text())
        dispenser_rows = data['controllers']
        if data['build'] != 56578 or [row['index'] for row in dispenser_rows] != list(range(37, 46)):
            raise ValueError('expected the nine build 56578 Nest dispenser placements')
    identities = ROOM_IDENTITIES.union(int(row['identity'], 16) for row in dispenser_rows)
    with args.output.open('x') as output:
        deadline = time.monotonic() + args.seconds
        sequence = 0
        while time.monotonic() < deadline:
            began = time.time_ns()
            if trace.observe() != scene:
                raise Stopped('raid admission or Current changed')
            frame_before = trace.order
            guard_socket(memory.proc, trace.endpoints)
            memory.guard_player(player)
            components, coherent = selected_components(memory, player['owner'], identities)
            rooms = [room_sample(memory, contract, components, room) for room in range(4)]
            dispensers = [dispenser_sample(memory, components, row) for row in dispenser_rows]
            protection = guardian_sample(memory, contract, components, player)
            position = memory.guard_player(player)['position']
            if trace.observe() != scene:
                raise Stopped('raid admission or Current changed during observation')
            sequence += 1
            print(json.dumps(dict(sample=sequence, began_unix_ns=began, ended_unix_ns=time.time_ns(),
                                  frame_before=frame_before, frame_after=trace.order, read_only=True,
                                  scene=scene, pid=memory.pid, start_ticks=memory.start_ticks,
                                  guardian=f"{player['owner']:08x}", body=f"{player['body']:08x}",
                                  position=position, coherent=coherent, rooms=rooms, protection=protection,
                                  dispensers=dispensers)),
                  file=output, flush=True)
            time.sleep(args.interval_ms / 1000)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('pid', type=int, help='host PID of the owned emulator')
    parser.add_argument('trace', type=Path, help='current owned activity BAP trace')
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--seconds', type=int, default=18)
    parser.add_argument('--interval-ms', type=int, default=125)
    parser.add_argument('--damage-contract', type=Path, default=DEFAULT_CONTRACT)
    parser.add_argument('--dispenser-contract', type=Path,
                        help='include the nine physical devices from roi-raid-vosik-dispenser-activation.json')
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    if not 1 <= args.seconds <= 30 or not 75 <= args.interval_ms <= 1000:
        parser.error('use 1–30 seconds and a 75–1000 ms interval')
    try:
        contract = load_contract(args.damage_contract)
        with closing(Memory(args.pid, writable=False)) as memory, args.trace.open('rb') as stream:
            started = (time.time() - time.clock_gettime(time.CLOCK_BOOTTIME)
                       + memory.start_ticks / os.sysconf('SC_CLK_TCK'))
            run(args, memory, ActivityTrace(args.trace, stream, started), contract)
    except (OSError, Stopped, ValueError, struct.error) as error:
        parser.exit(1, f'{error}\n')


if __name__ == '__main__':
    main()
