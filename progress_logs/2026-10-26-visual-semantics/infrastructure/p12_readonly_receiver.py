#!/usr/bin/env python3
"""Bounded P12 owner-associated receiver lookup; reads only, no native calls."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import struct
import time

from rpcs3_assist_probe import process_identity
from rpcs3_memory import actor_snapshot, discover_actor_address
from rpcs3_vitality_assist import (
    DEFINITION, SCHEMA, OFFSETS, discover_owned_component,
)
from rpcs3_vitals import snapshot as cache_snapshot
from rpcs3ctl import PineClient, rpcs3_runtime_log_path


ARENA_START, ARENA_END = 0x60000000, 0x68000000
CODE_GUARDS = {
    0x00292690: 0x80C500E8,
    0x00292694: 0x80A500EC,
    0x002DB10C: 0xC0250010,
    0x002DB13C: 0xC0250024,
}


class RejectedCandidate(ValueError):
    pass


def bounded_address(address, size=4):
    if address % 4 or not 0x10000 <= address <= 0x70000000 - size:
        raise RejectedCandidate('unaligned or out-of-range candidate address')
    return address


def resource(client, handle):
    """Replay the retained native pool/compaction arithmetic without calling it."""
    if not 0 <= handle < 0xFFFFFFFF:
        raise RejectedCandidate('invalid resource handle')
    root = client.read('read32', 0x01896D50)
    tables = client.read('read32', bounded_address(root))
    table = bounded_address(tables + ((handle >> 13) & 0x3FF) * 64, 64)
    data, stride, mask = client.read_many(
        [('read32', table + offset) for offset in (0x10, 0x30, 0x34)])
    if not ARENA_START <= data < ARENA_END or not 0 < stride <= 1 << 20:
        raise RejectedCandidate('unsupported resource pool')
    slot = data + (handle & 0x1FFF) * stride
    if not ARENA_START <= slot <= ARENA_END - 12:
        raise RejectedCandidate('resource slot outside arena')
    indirection = client.read('read32', slot + 8)
    resolved = (slot - (indirection & mask)) & 0xFFFFFFFF
    if resolved % 4 or not ARENA_START <= resolved <= ARENA_END - 0x20:
        raise RejectedCandidate('resolved resource outside arena')
    return dict(handle=handle, table=table, data=data, stride=stride,
                mask=mask, slot=slot, indirection=indirection, resolved=resolved)


def qualified_owner(client, expected):
    if list(process_identity()) != expected['process']:
        raise RuntimeError('process lifetime differs from owner qualification')
    if str(rpcs3_runtime_log_path()) != expected['runtime_log']:
        raise RuntimeError('runtime log differs from owned profile qualification')
    words = client.read_many([('read32', address) for address in CODE_GUARDS])
    if words != list(CODE_GUARDS.values()):
        raise RuntimeError('native getter/producer code differs')
    actor = actor_snapshot(client, discover_actor_address(client))
    if actor['uuid'] != 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a':
        raise RuntimeError('unsupported executable')
    if actor['camera']['camera_mode'] != expected['camera_mode']:
        raise RuntimeError('camera differs from owner qualification')
    # actor_snapshot uses its existing strict social-owner path for mode0.
    owner = client.read('read32', actor['address'] - 0x90 + 0xC)
    if owner != expected['owner']:
        raise RuntimeError('full actor owner differs')
    roots = client.read_many([('read32', address) for address in
                             (0x01A1D714, 0x01A1D728, 0x01A1D72C, 0x01B294F0)])
    mapping, players, stride, local = roots
    if stride != 0x1B0 or not ARENA_START <= players < ARENA_END:
        raise RuntimeError('native player pool differs')
    bounded_address(mapping, 88)
    bounded_address(local, 0x10100)
    handles = client.read_many([('read32', mapping + 8 + index * 4)
                               for index in range(20)])
    matches = [index for index, value in enumerate(handles) if value == owner]
    if len(matches) != 1 or matches[0] >= 16:
        raise RuntimeError('no unique full native player owner')
    row = players + matches[0] * stride
    hardware, character, datum = client.read_many(
        [('read64', row + 8), ('read64', row + 0x18), ('read32', row + 0x4C)])
    if character != int(expected['character_key_hex'], 16):
        raise RuntimeError('selected native character differs')
    hardware_hash = hashlib.sha256(hardware.to_bytes(8, 'big')).hexdigest()
    if hardware_hash != expected['hardware_sha256']:
        raise RuntimeError('native hardware identity differs')
    reverse = client.read('read32', local + 0xCC)
    membership = client.read('read8', local + (datum & 0xFFFF) + 0xD4)
    if datum == 0xFFFFFFFF or datum != reverse or membership != 1:
        raise RuntimeError('full player datum/local cache join differs')
    cache = cache_snapshot(client)
    pid, component = discover_owned_component(client, owner, DEFINITION, SCHEMA)
    limits = client.read_many([('read32', component + off) for off in OFFSETS])
    values = [struct.unpack('>f', word.to_bytes(4, 'big'))[0] for word in limits]
    if values != expected['component_limits']:
        raise RuntimeError('owned component baseline differs')
    if [cache['maximum_health'], cache['maximum_shield']] != expected['cache_maxima']:
        raise RuntimeError('cache maximum baseline differs')
    handle = client.read('read32', component + 0x14)
    if resource(client, handle)['resolved'] != component or pid != expected['process'][0]:
        raise RuntimeError('owned component lifetime differs')
    return dict(process=expected['process'], owner=owner, actor_address=actor['address'],
                camera_mode=cache['camera_mode'], player_row=row, player_roots=roots,
                player_datum=datum, character_key_hex=f'{character:016x}',
                hardware_sha256=hardware_hash, component=component,
                resource_handle=handle, limits=values, cache=cache)


def owner_candidates(client, qualification):
    """Read at most128MiB from the existing guest arena, retaining addresses only."""
    pid = qualification['process'][0]
    log = rpcs3_runtime_log_path()
    with log.open(errors='replace') as stream:
        match = re.search(r'vm::g_base_addr = ([0-9a-fA-F]+)', stream.read(1024 * 1024))
    if not match:
        raise RuntimeError('owned guest mapping unavailable')
    base = int(match[1], 16)
    pattern = struct.pack('>I', qualification['owner'])
    found, total = set(), 0
    deadline = time.monotonic() + 8
    fd = os.open(f'/proc/{pid}/mem', os.O_RDONLY)
    try:
        if os.pread(fd, 4, base + 0x10000) != struct.pack('>I', client.read('read32', 0x10000)):
            raise RuntimeError('PINE/guest mapping differs')
        for line in Path(f'/proc/{pid}/maps').read_text().splitlines():
            extent, permissions, *_ = line.split()
            low, high = (int(value, 16) for value in extent.split('-'))
            low, high = max(low, base + ARENA_START), min(high, base + ARENA_END)
            if 'r' not in permissions:
                continue
            for start in range(low, high, 4 * 1024 * 1024):
                if time.monotonic() >= deadline:
                    raise RuntimeError('bounded owner scan deadline expired')
                data = os.pread(fd, min(4 * 1024 * 1024, high - start), start)
                total += len(data)
                position = data.find(pattern)
                while position >= 0:
                    address = start - base + position - 0x1C
                    if address % 16 == 0 and ARENA_START <= address <= ARENA_END - 0x260:
                        found.add(address)
                        if len(found) > 256:
                            raise RuntimeError('owner-associated candidate bound exceeded')
                    position = data.find(pattern, position + 4)
    finally:
        os.close(fd)
    return sorted(found), total


def inspect_receiver(client, address, qualification):
    offsets = (0x14, 0x1C, 0x250, 0x254, 0x258, 0x25C)
    before = client.read_many([('read32', address + offset) for offset in offsets])
    if before[1] != qualification['owner']:
        raise RejectedCandidate('candidate owner changed')
    # The object itself must still occupy its current resource slot.
    self_resource = resource(client, before[0])
    if self_resource['resolved'] != address or self_resource['stride'] < 0x260:
        raise RejectedCandidate('not a current sufficiently sized resource object')
    descriptor, body = resource(client, before[2]), resource(client, before[3])
    receiver = (body['resolved'] + before[4]) & 0xFFFFFFFF
    if not body['resolved'] <= receiver < body['resolved'] + body['stride']:
        raise RejectedCandidate('receiver offset outside body resource')
    relative = client.read('read32', bounded_address(descriptor['resolved'] + 0x10))
    interface = bounded_address((descriptor['resolved'] + relative) & 0xFFFFFFFF, 0xF0)
    method, adjustment = client.read_many([('read32', interface + off) for off in (0xE8, 0xEC)])
    adjusted = bounded_address((receiver + adjustment) & 0xFFFFFFFF)
    pointer = method
    indirect = bool(method & 1)
    if indirect:
        vtable = client.read('read32', adjusted)
        pointer = client.read('read32', bounded_address((vtable + method - 1) & 0xFFFFFFFF))
    if not 0x01800000 <= pointer < 0x018A0000:
        raise RejectedCandidate('method does not name a qualified OPD range')
    code, toc = client.read_many([('read32', pointer), ('read32', pointer + 4)])
    if code % 4 or not 0x10000 <= code < 0x01200000 or toc != 0x01891798:
        raise RejectedCandidate('method entry/TOC outside this executable')
    after = client.read_many([('read32', address + offset) for offset in offsets])
    if after != before or resource(client, before[0]) != self_resource:
        raise RuntimeError('candidate resource moved during receiver lookup')
    return dict(object=address, object_words=before, self_resource=self_resource,
                descriptor_resource=descriptor, body_resource=body,
                interface=interface, method=method, adjustment=adjustment,
                unadjusted_receiver=receiver, adjusted_receiver=adjusted,
                indirect=indirect, opd=pointer, entry=code, toc=toc,
                body_is_owned_vitality=body['resolved'] == qualification['component'],
                role='owner-associated candidate; actual HUD callback/source join still needs native code review')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--qualification', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    expected = json.loads(args.qualification.read_text())
    with args.output.open('x') as stream:
        outcome = dict(status='partial', native_calls=0, writes=0, controller_actions=0,
                       qualification_sha256=hashlib.sha256(args.qualification.read_bytes()).hexdigest())
        try:
            deadline = time.monotonic() + 20
            client = PineClient(28012)
            before = qualified_owner(client, expected)
            outcome['before'] = before
            addresses, total = owner_candidates(client, before)
            outcome.update(owner_candidate_count=len(addresses), scan_bytes=total,
                           receiver_candidates=[], rejections=[])
            for address in addresses:
                if time.monotonic() >= deadline:
                    raise RuntimeError('bounded read-only receiver deadline expired')
                try:
                    result = inspect_receiver(client, address, before)
                    outcome['receiver_candidates'].append(result)
                    if len(outcome['receiver_candidates']) > 16:
                        raise RuntimeError('resolved receiver candidate bound exceeded')
                except RejectedCandidate as error:
                    outcome['rejections'].append(dict(address=address, reason=str(error)))
            after = qualified_owner(client, expected)
            keys = ('process', 'owner', 'actor_address', 'camera_mode', 'player_row',
                    'player_roots', 'player_datum', 'character_key_hex',
                    'hardware_sha256', 'resource_handle', 'limits')
            if any(before[key] != after[key] for key in keys):
                raise RuntimeError('owner/player/cache lifetime changed during read-only lookup')
            outcome.update(after=after, status='read-only candidates recorded; native source review required')
        except Exception as error:
            outcome['refusal'] = repr(error)
        finally:
            json.dump(outcome, stream, indent=2)
            stream.write('\n')
    print(json.dumps(dict(status=outcome['status'], refusal=outcome.get('refusal'),
                          candidates=len(outcome.get('receiver_candidates', [])))))
    return 1 if 'refusal' in outcome else 0


if __name__ == '__main__':
    raise SystemExit(main())
