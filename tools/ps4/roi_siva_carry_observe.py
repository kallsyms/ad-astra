#!/usr/bin/env python3
"""Read the original SIVA and cannon allocations in an owned solo 56578 raid trial."""

import argparse
from contextlib import closing
import hashlib
import json
import os
from pathlib import Path
import struct
import time

from assist_memory import ABSENT, Memory
from damage_observe import GUEST_BASE, resource
from player_position import ACCESSORS, OBJECTS
from route_follow import ActivityTrace, Stopped, guard_socket


# The native 021 observation supplies carry/effect views. The Aksis impact
# source contract supplies the view of the event on the shared contact entity.
CARRY = 0x817EC384
CONTACT_EVENT = 0x817EC3A1
# Each installed Captain drop has a distinct carry component. Its held child
# is shared. The projectile components independently resolve the three barrels.
CANNON_CARRIES = {0x8179E5E0: 'arc', 0x8179E5E2: 'solar', 0x8179E5E4: 'void'}
CANNON_PROJECTILES = {0x817A9A7E: 'arc', 0x817A84F9: 'solar', 0x817A8558: 'void'}
# The cannon release effect and the held SIVA effect share identifier 4d0ea064.
# Only the release component has the authored 30-second lifetime.
CANNON_RELEASE_LOCKOUT = 0x817A9BB2
CANNON_RELEASE_LOCKOUT_VIEW = (600, 0x80802698)
# 8179f1e3's installed definition begins at offset 720. Its identifier at
# definition +0x28c is 22ea417b, which the station tests on the player.
MAX_VOLTAGE = 0x8179F1E3
MAX_VOLTAGE_VIEW = (720, 0x80802698)
VIEWS = {CARRY: (1464, 0x80802580), 0x817EC398: (600, 0x80802698),
         0x817EC399: (600, 0x80802698), CONTACT_EVENT: (1488, 0x80800610),
         0x817A9BA8: (600, 0x80802698), 0x816E6A06: (720, 0x80802698),
         **dict.fromkeys(CANNON_CARRIES, (1464, 0x80802580)),
         **dict.fromkeys(CANNON_PROJECTILES, (2256, 0x808020AC)),
         MAX_VOLTAGE: MAX_VOLTAGE_VIEW}
FINGERPRINTS = (
    # Ownership callback, two descriptor resolvers, object handle getter, reset.
    (0x660780, 0x400, '6f049453fa52d054f46f8e73aa01188f33dbf0bab35a9e3f59087e658fafaa83'),
    (0x325CB0, 0x50, 'b0367da6adc50f746cec82c9ded60f9169b34350c2948297eeeacd60375ae3c1'),
    (0x325D00, 0x130, 'ac5951fce8dcedc643d1b75674b35108d969990610811fbd9750f9e6e5343f29'),
    (0x336440, 0x20, '64f0a3324b49e32c98f5611b4ccd430fbd447a65e6e215b8839f628d86f4ce07'),
    (0x1D3770, 0x60, '7d0e15d261109b47c8b731315354de3c76790fbdec7d549da7e9f4fe9d97295d'),
)
OBJECT_REFERENCE_CLASS = GUEST_BASE + 0x26921E8
ENTITY_REFERENCE_TABLE = GUEST_BASE + 0x1A23898
ENTITY_REFERENCE_FINGERPRINT = (
    0x72050, 0x60, 'd0fc962c3635eefd32803cdd302a17d2655e9a123f83e569a2ae6986c2b18978')


def check_image(memory, entity_refs=False):
    fingerprints = (*FINGERPRINTS, ENTITY_REFERENCE_FINGERPRINT) if entity_refs else FINGERPRINTS
    for start, length, digest in fingerprints:
        (code,) = memory.read(GUEST_BASE + start, f'{length}s')
        if hashlib.sha256(code).hexdigest() != digest:
            raise ValueError(f'carry ownership fingerprint differs at {start:08x}')


def object_row(memory, handle):
    if handle == ABSENT or memory.u32(OBJECTS + 0x10) != 0xF0:
        raise ValueError('invalid object handle or pool')
    row = memory.pointer(OBJECTS + 8) + (handle & 8191) * 0xF0
    if memory.u32(row + 12) != handle:
        raise ValueError('object lifetime changed')
    return row


def guest_pointer(address):
    if not 0x200000000 <= address < 0x400000000:
        raise ValueError('descriptor target is outside the supported guest arena')
    return address


def entity_ref(memory, handle):
    """Read both 32-bit words of the live-object EntityRef built by 72050."""
    current = object_row(memory, handle)

    def lookup():
        manager = memory.pointer(ENTITY_REFERENCE_TABLE)
        tables = memory.pointer(manager)
        table_stride = memory.u32(manager + 0x10)
        bank_mask = 0x3FFF if handle >> 31 else 0x3FF
        bank = (handle >> 13) & bank_mask
        if not 0x20 <= table_stride <= 0x1000:
            raise ValueError('EntityRef table stride differs')
        table = memory.pointer(tables + bank * table_stride + 0x18)
        rows = memory.pointer(table + 8)
        offset, stride = memory.read(table + 0x1C, 'II')
        if not 0 < stride <= 4096 or offset > stride - 4:
            raise ValueError('EntityRef lookup field lies outside its row')
        word = memory.u32(rows + (handle & 8191) * stride + offset)
        return manager, tables, table, rows, table_stride, offset, stride, word

    first = lookup()
    if lookup() != first or object_row(memory, handle) != current:
        raise ValueError('EntityRef lookup or object life changed during observation')
    # Preserve native in-memory byte order and the full lifetime handle.
    return struct.pack('<II', first[-1], handle).hex()


def carrier_entity(memory, descriptor):
    """Mirror the qualified 660780/325d00 fields, checking complete live handles."""
    handle = struct.unpack_from('<I', descriptor, 0x18)[0]
    if handle == ABSENT:
        return 'descriptor-empty', None
    displacement, reference_class = struct.unpack_from('<qI', descriptor, 0x20)
    direct_reference = reference_class == memory.u32(OBJECT_REFERENCE_CLASS)
    if not direct_reference and handle & 0xC0000000 == 0x80000000:
        return 'static-reference', None
    try:
        target = guest_pointer(resource(memory, handle) + displacement)
        if direct_reference:
            # 336440 resolves the direct object-reference case.
            row = guest_pointer(target - 0x70)
            flags, owner = memory.read(row + 4, 'I4xI')
            if flags & 1 or object_row(memory, owner) != row:
                raise ValueError('direct object reference changed')
        else:
            # 325d00 walks relative subobject links to a component accessor.
            for _ in range(8):
                (offset,) = memory.read(target + 0x18, 'q')
                if offset == 0:
                    break
                target = guest_pointer(target + 0x18 + offset)
            else:
                raise ValueError('descriptor relative chain exceeds sampling bound')
            component = memory.u32(target + 0x24)
            base = memory.resolve(component)
            owner = memory.u32(base + 0x2C)
            object_row(memory, owner)
            if base != target:
                raise ValueError('resolved accessor does not match the descriptor target')
        return 'live-reference', owner
    except (OSError, ValueError, struct.error):
        return 'unresolved-reference', None


def sample(memory, player, entity_refs=False, *, aksis=False):
    pool = memory.pointer(ACCESSORS + 8)
    if memory.u32(ACCESSORS + 0x10) != 0x20:
        raise ValueError('component pool stride changed')
    (mask,) = memory.read(ACCESSORS + 0x28, 'i')
    (slots,) = memory.read(pool, f'{8192 * 0x20}s')
    charges, cannons, projectiles, effects, contact_entities, voltage = [], [], [], [], [], []
    lockout_effects = []
    coherent = True
    for index in range(8192):
        link = struct.unpack_from('<Q', slots, index * 0x20 + 8)[0]
        base = (pool + index * 0x20 - (link & mask)) % (1 << 64)
        if not 0x200000000 <= base < 0x400000000:
            continue
        try:
            (header,) = memory.read(base, '48s')
        except (OSError, ValueError):
            continue
        definition, view, schema = struct.unpack_from('<I4xQI', header)
        expected_view = (CANNON_RELEASE_LOCKOUT_VIEW
                         if aksis and definition == CANNON_RELEASE_LOCKOUT else VIEWS.get(definition))
        if expected_view != (view, schema):
            continue
        handle, owner = struct.unpack_from('<I4xI', header, 0x24)
        try:
            if handle & 8191 != index or memory.resolve(handle) != base:
                raise ValueError('component allocation changed')
            row = object_row(memory, owner)
            entry = {'source': f'{definition:08x}', 'component': f'{handle:08x}',
                     'entity': f'{owner:08x}'}
            carry = definition == CARRY or definition in CANNON_CARRIES
            if entity_refs and (carry or definition == CONTACT_EVENT or definition in CANNON_PROJECTILES):
                entry['entity_ref_le'] = entity_ref(memory, owner)
            if carry:
                (state,) = memory.read(base + 0x488, '56s')
                status, carrier = carrier_entity(memory, state[8:])
                if (state,) != memory.read(base + 0x488, '56s'):
                    raise ValueError('carry descriptor changed during observation')
                entry.update(flag=state[0], resolution=status,
                             carrier=f'{carrier:08x}' if carrier is not None else None,
                             current_guardian=carrier == player['owner'])
                if entity_refs and carrier is not None:
                    entry['carrier_ref_le'] = entity_ref(memory, carrier)
                    if (state,) != memory.read(base + 0x488, '56s'):
                        raise ValueError('carry descriptor changed while sampling EntityRef')
            if (header,) != memory.read(base, '48s') or row != object_row(memory, owner):
                raise ValueError('component identity changed during observation')
            if definition == CARRY:
                charges.append(entry)
            elif definition in CANNON_CARRIES:
                cannons.append(dict(entry, element=CANNON_CARRIES[definition]))
            elif definition in CANNON_PROJECTILES:
                projectiles.append(dict(entry, element=CANNON_PROJECTILES[definition]))
            elif definition == CONTACT_EVENT:
                contact_entities.append(entry)
            elif definition == MAX_VOLTAGE:
                if owner == player['owner']:
                    voltage.append(entry)
            elif definition == CANNON_RELEASE_LOCKOUT:
                if owner == player['owner']:
                    lockout_effects.append(entry)
            elif owner == player['owner']:
                effects.append(entry)
        except (OSError, ValueError, struct.error):
            coherent = False
    if memory.pointer(ACCESSORS + 8) != pool:
        raise ValueError('component pool moved during observation')
    memory.guard_player(player)
    object_row(memory, player['owner'])
    result = dict(charges=charges, held_effects=effects, contact_entities=contact_entities,
                  guardian_max_voltage=voltage, cannons=cannons, cannon_projectiles=projectiles,
                  coherent=coherent)
    if aksis:
        result['guardian_cannon_lockout'] = lockout_effects
    if entity_refs:
        result['guardian_ref_le'] = entity_ref(memory, player['owner'])
        memory.guard_player(player)
    return result


def run(args, memory, trace):
    check_image(memory, args.entity_refs)
    if memory.start_ticks != args.start_ticks:
        raise ValueError('owned process lifetime differs')
    scene, player = trace.observe(), memory.player()
    if scene['current_slice'] != args.current_slice:
        raise ValueError(f'expected native raid Current {args.current_slice}')
    with args.output.open('x') as output:
        deadline = time.monotonic() + args.seconds
        while time.monotonic() < deadline:
            began = time.time()
            if trace.observe() != scene:
                raise Stopped('raid admission or Current changed')
            guard_socket(memory.proc, trace.endpoints)
            memory.guard_player(player)
            entry = sample(memory, player, args.entity_refs, aksis=args.current_slice == 72)
            if trace.observe() != scene:
                raise Stopped('raid admission or Current changed during observation')
            print(json.dumps(dict(began=began, ended=time.time(), read_only=True,
                                  pid=memory.pid, start_ticks=memory.start_ticks,
                                  scene=scene, body=f"{player['body']:08x}",
                                  guardian=f"{player['owner']:08x}", **entry)),
                  file=output, flush=True)
            time.sleep(args.interval_ms / 1000)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('pid', type=int, help='host PID of the owned emulator')
    parser.add_argument('trace', type=Path, help='current owned activity BAP trace')
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--seconds', type=int, default=18)
    parser.add_argument('--interval-ms', type=int, default=125)
    parser.add_argument('--current-slice', type=int, choices=(168, 192, 72), default=168,
                        help='expected Foundry (168), Splicer’s Den (192), or Aksis (72) Current slice')
    parser.add_argument('--entity-refs', action='store_true',
                        help='sample both native EntityRef words for carry, carrier, contact and projectile allocations')
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    if not 1 <= args.seconds <= 30 or not 75 <= args.interval_ms <= 1000:
        parser.error('use 1–30 seconds and a 75–1000 ms interval')
    try:
        with closing(Memory(args.pid, writable=False)) as memory, args.trace.open('rb') as stream:
            started = (time.time() - time.clock_gettime(time.CLOCK_BOOTTIME)
                       + memory.start_ticks / os.sysconf('SC_CLK_TCK'))
            run(args, memory, ActivityTrace(args.trace, stream, started))
    except (OSError, Stopped, ValueError, struct.error) as error:
        parser.exit(1, f'{error}\n')


if __name__ == '__main__':
    main()
