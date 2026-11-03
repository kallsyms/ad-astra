#!/usr/bin/env python3
"""Private, one-shot 80801a7b receiver lookup; no guest calls or writes.

Source contract: hair-material-source-followup-004.json. Pool and OPD bounds
retain infrastructure/p12_readonly_receiver.py's qualified strict domain.
Unsupported layouts terminate this attempt; they do not trigger a scan.
"""

import argparse
import hashlib
import json
from pathlib import Path
import signal
import struct
import time

from rpcs3_assist_probe import process_identity
from rpcs3_memory import actor_snapshot
from rpcs3ctl import PineClient


GUID = 0x59DEEAD8
ARENA_START, ARENA_END = 0x60000000, 0x68000000
CODE_GUARDS = {
    0x004C84F0: 0x4BC7EE51,
    0x001FC420: 0x8084003C,
    0x0096B8D0: 0x80C70048,
    0x0096B8D4: 0x80E7004C,
}


def address(value, size=4):
    if value % 4 or not 0x10000 <= value <= 0x70000000 - size:
        raise ValueError('unaligned or out-of-range metadata address')
    return value


def resource_bank(handle):
    """Native001fb938..001fb958, including signed asset handles.

    Positive component handles use ten bank bits. Signed installed handles
    retain additional bank bits through the native arithmetic-shift mask.
    """
    if not 0 <= handle < 0xFFFFFFFF:
        raise ValueError('invalid resource handle')
    signed = handle - 0x100000000 if handle & 0x80000000 else handle
    shifted = (signed >> 13) & 0xFFFFFFFF
    return shifted & ((shifted >> 18) | 0x3FF)


class Observation:
    def __init__(self, client):
        self.client = client
        self.deadline = time.monotonic() + 3
        self.bytes_read = 0
        self.resource_attempts = []

    def words(self, start, count):
        address(start, count * 4)
        if time.monotonic() >= self.deadline or self.bytes_read + count * 4 > 65536:
            raise ValueError('bounded metadata deadline or byte budget exhausted')
        self.bytes_read += count * 4
        return self.client.read_many([('read32', start + i * 4) for i in range(count)])

    def word(self, start):
        return self.words(start, 1)[0]

    def blob(self, start, size):
        if size % 4:
            raise ValueError('unaligned metadata extent')
        values = []
        for offset in range(0, size, 512):
            values.extend(self.words(start + offset, min(512, size - offset) // 4))
        return b''.join(struct.pack('>I', value) for value in values)

    def resource(self, handle):
        if not 0 <= handle < 0xFFFFFFFF:
            raise ValueError('invalid resource handle')
        root = self.word(0x01896D50)
        tables = self.word(address(root))
        table = address(tables + resource_bank(handle) * 64, 64)
        data, stride, mask = [self.word(table + off) for off in (0x10, 0x30, 0x34)]
        attempt = dict(handle=handle, table=table, data=data, stride=stride, mask=mask)
        self.resource_attempts.append(attempt)
        if not ARENA_START <= data < ARENA_END or not 0 < stride <= 1 << 20:
            raise ValueError('unsupported resource pool')
        slot = data + (handle & 0x1FFF) * stride
        if not ARENA_START <= slot <= ARENA_END - 12:
            raise ValueError('resource slot outside qualified arena')
        indirection = self.word(slot + 8)
        resolved = (slot - (indirection & mask)) & 0xFFFFFFFF
        attempt.update(slot=slot, indirection=indirection, resolved=resolved)
        if resolved % 4 or not ARENA_START <= resolved <= ARENA_END - 0x20:
            raise ValueError('resolved resource outside qualified arena')
        return dict(handle=handle, table=table, data=data, stride=stride,
                    mask=mask, slot=slot, indirection=indirection, resolved=resolved)


def owner_guard(client, expected):
    if list(process_identity()) != expected['process']:
        raise ValueError('RPCS3 process lifetime differs from qualification')
    if (client.query_string('id') != 'NPUB31202'
            or client.query_string('game-version') != '01.24'
            or client.query_string('uuid') != expected['uuid']
            or client.status()['status'] != 'running'):
        raise ValueError('native game identity differs from qualification')
    actual = client.read_many([('read32', key) for key in CODE_GUARDS])
    if actual != list(CODE_GUARDS.values()):
        raise ValueError('native code windows differ')
    actor = actor_snapshot(client, expected['actor_address'])
    row = actor['address'] - 0x90
    owner = client.read('read32', row + 0xC)
    if owner != expected['owner']:
        raise ValueError('full player owner generation differs')
    return dict(process=expected['process'], uuid=expected['uuid'],
                actor_address=actor['address'], owner=owner,
                camera_mode=actor['camera']['camera_mode'],
                object_head=client.read('read32', row + 0x3C))


def exports(blob):
    word = lambda offset: struct.unpack_from('>I', blob, offset)[0]
    if word(0) != len(blob) or word(8) != 0x80800906:
        raise ValueError('unsupported entity definition layout')
    base = 0x28
    seed, capacity, relative, _, export_relative, count = struct.unpack_from('>6I', blob, base)
    if not capacity or capacity & (capacity - 1) or capacity > 65536:
        raise ValueError('invalid interface hash capacity')
    hashes, rows = base + relative + 0x18, base + export_relative + 0x20
    if hashes < base or hashes + capacity * 8 > len(blob) or rows < base or rows + count * 28 > len(blob):
        raise ValueError('interface table outside definition')
    value = ((GUID ^ seed) + (GUID << 4)) & 0xFFFFFFFF
    value ^= value >> 10
    value = (value + (value << 7)) & 0xFFFFFFFF
    value ^= value >> 13
    bucket = value & (capacity - 1)
    for _ in range(capacity):
        found, packed = struct.unpack_from('>2I', blob, hashes + bucket * 8)
        if found == GUID:
            first, length = packed >> 16, packed & 0x7FFF
            if first >= 0x8000 or not length or first + length > count:
                raise ValueError('interface export extent outside definition')
            return [dict(offset=rows + index * 28,
                         words=list(struct.unpack_from('>7I', blob, rows + index * 28)))
                    for index in range(first, first + length)]
        if not packed & 0x8000:
            return []
        bucket = (bucket + 1) & (capacity - 1)
    raise ValueError('unterminated interface hash probe')


def receiver(observation, export, object_handle):
    row = export['words']
    metadata = observation.resource(row[6])
    body = observation.resource(object_handle)
    component = body['resolved'] + row[1]
    if not body['resolved'] <= component <= body['resolved'] + body['stride'] - 4:
        raise ValueError('runtime component offset outside body resource')
    relative = observation.word(metadata['resolved'] + 0x10)
    interface = address((metadata['resolved'] + relative) & 0xFFFFFFFF, 0x50)
    method, adjustment = observation.words(interface + 0x48, 2)
    adjusted = address((component + adjustment) & 0xFFFFFFFF)
    if not body['resolved'] <= adjusted <= body['resolved'] + body['stride'] - 4:
        raise ValueError('adjusted component outside body resource')
    pointer = method
    indirect = bool(method & 1)
    if indirect:
        vtable = observation.word(adjusted)
        pointer = observation.word(address((vtable + method - 1) & 0xFFFFFFFF))
    if not 0x01800000 <= pointer < 0x018A0000:
        raise ValueError('method descriptor outside qualified OPD range')
    code, toc = observation.words(pointer, 2)
    if code % 4 or not 0x10000 <= code < 0x01200000 or toc != 0x01891798:
        raise ValueError('method entry or TOC differs from executable')
    if observation.resource(row[6]) != metadata or observation.resource(object_handle) != body:
        raise ValueError('receiver resource moved during read')
    return dict(export=export, object_handle=object_handle,
                metadata_resource=metadata, body_resource=body,
                runtime_component=component, interface=interface,
                method=method, adjustment=adjustment, indirect=indirect,
                adjusted_component=adjusted, opd=pointer, code=code, toc=toc)


def observe(client, expected, result):
    before = owner_guard(client, expected)
    result['before'] = before
    observation = Observation(client)
    result['resource_attempts'] = observation.resource_attempts
    data, stride = observation.words(0x01A21CB8, 2)
    mask = observation.word(0x01A21CD4)
    if not ARENA_START <= data < ARENA_END or not 0x18 <= stride <= 1 << 20:
        raise ValueError('unsupported object table')
    result['object_table'] = dict(data=data, stride=stride, mask=mask)
    current, seen = before['object_head'], set()
    result['objects'] = []
    for _ in range(16):
        if current == 0xFFFFFFFF:
            break
        if current in seen:
            raise ValueError('object chain repeats a handle')
        seen.add(current)
        slot = data + (current & 0x1FFF) * stride
        if not ARENA_START <= slot <= ARENA_END - 24:
            raise ValueError('object slot outside qualified arena')
        indirection = observation.word(slot + 8)
        next_handle = observation.word(slot + 0x14)
        root = address((slot - (indirection & mask)) & 0xFFFFFFFF, 24)
        if not ARENA_START <= root <= ARENA_END - 24:
            raise ValueError('object root outside qualified arena')
        header = observation.words(root, 6)
        item = dict(handle=current, slot=slot, indirection=indirection,
                    next_handle=next_handle, resolved=root, header=header)
        result['objects'].append(item)
        if not header[0] & 2:
            definition = observation.resource(header[1])
            if header[2] != 0xC:
                raise ValueError('unsupported entity definition view')
            extent = observation.word(definition['resolved'])
            if extent % 4 or not 0x40 <= extent <= 32768:
                raise ValueError('unsupported entity definition extent')
            blob = observation.blob(definition['resolved'], extent)
            if observation.resource(header[1]) != definition:
                raise ValueError('entity definition moved during read')
            matches = exports(blob)
            item.update(definition=definition, definition_bytes=extent,
                        definition_hex=blob.hex(),
                        definition_sha256=hashlib.sha256(blob).hexdigest(),
                        matching_exports=matches)
            if matches:
                result['receiver'] = receiver(observation, matches[0], current)
        if (observation.words(root, 6) != header
                or observation.word(slot + 8) != indirection
                or observation.word(slot + 0x14) != next_handle):
            raise ValueError('object header changed during read')
        if 'receiver' in result:
            break
        current = next_handle
    else:
        raise ValueError('bounded object chain limit exhausted')
    result['metadata_bytes_read'] = observation.bytes_read
    if observation.words(0x01A21CB8, 2) != [data, stride] or observation.word(0x01A21CD4) != mask:
        raise ValueError('object table changed during read')
    after = owner_guard(client, expected)
    result['after'] = after
    if after != before:
        raise ValueError('player owner or object head changed during read')
    result['status'] = 'receiver recorded' if 'receiver' in result else 'no matching export in completed owned chain'


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--qualification', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    expected = json.loads(args.qualification.read_text())
    # Claim the output before any native observation; existing evidence refuses.
    with args.output.open('x') as output:
        result = dict(status='refused', writes=0, native_calls=0, inputs=0,
                      qualification_sha256=hashlib.sha256(args.qualification.read_bytes()).hexdigest(),
                      interface_guid=f'{GUID:08x}')
        try:
            def deadline(_signal, _frame):
                raise TimeoutError('three-second observation deadline expired')

            signal.signal(signal.SIGALRM, deadline)
            signal.setitimer(signal.ITIMER_REAL, 3)
            client = PineClient(expected.get('ipc_port', 28012), timeout=0.3)
            observe(client, expected, result)
        except Exception as error:
            result['refusal'] = f'{type(error).__name__}: {error}'
            # A fast layout refusal may still leave a useful original object
            # header. Requalify it within the same timer; a timeout retains no
            # claim that the partial metadata shares the final owner lifetime.
            if 'before' in result and not isinstance(error, TimeoutError):
                try:
                    result['after_refusal'] = owner_guard(client, expected)
                    result['refusal_owner_stable'] = result['after_refusal'] == result['before']
                except Exception as guard_error:
                    result['refusal_guard_error'] = f'{type(guard_error).__name__}: {guard_error}'
        finally:
            signal.setitimer(signal.ITIMER_REAL, 0)
        output.write(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(status=result['status'], refusal=result.get('refusal'),
                          receiver_code=result.get('receiver', {}).get('code'))))


if __name__ == '__main__':
    main()
