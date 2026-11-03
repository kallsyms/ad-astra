#!/usr/bin/env python3
"""Read the exact owned Tower F39 authority, cursor and bounded NUX interface.

No guest calls, pause, writes, inputs or heap search. The loaded sensor catalog
and both resource links qualify the712-byte native authority at+10c.
"""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import time

from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity
from rpcs3_sensor_catalog import catalog
from rpcs3_transition_state import verify_peer


def resolve(client, handle):
    if handle == 0xffffffff:
        raise RuntimeError('absent native resource handle')
    tables = client.read('read32', client.read('read32', 0x01896d50))
    # Native002be1cc/002beae8 uses arithmetic >>13, then the sign-derived
    # bank mask. Static tag80aa3eb3 selects bank551; a fixed3ff mask is valid
    # only for the positive runtime handles used by the old Count reader.
    signed = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = signed >> 13
    bank = shifted & (((shifted & 0xffffffff) >> 18) | 0x3ff)
    table = tables + bank * 64
    data, size, mask = client.read_many([('read32', table + o) for o in (0x10, 0x30, 0x34)])
    if not 0x10000 <= data < 0xbfffff00 or not 0 < size <= 1 << 20:
        raise RuntimeError('native resource pool unsupported')
    slot = data + (handle & 0x1fff) * size
    return slot - (client.read('read32', slot + 8) & mask)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--character', required=True)
    parser.add_argument('--hardware-sha256', required=True)
    parser.add_argument('--group', type=int, required=True)
    parser.add_argument('--entry', type=Path)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        raise RuntimeError('preserve previous evidence; output must be new')
    started = time.time()
    verify_peer(28012, args.pid)
    process = process_identity()
    client = PineClient(28012)
    if process[0] != args.pid or client.query_string('uuid') != 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a':
        raise RuntimeError('owned PID/executable changed')
    if client.query_string('id') != 'NPUB31202' or client.query_string('game-version') != '01.24':
        raise RuntimeError('owned game/version changed')
    roots = client.read_many([('read32', a) for a in (0x01a1d714, 0x01a1d728, 0x01a1d72c)])
    mapping, players, stride = roots
    if stride != 0x1b0 or not 0x60000000 <= players < 0x68000000 or not 0x30000000 <= mapping < 0x70000000:
        raise RuntimeError('native player mapping/stride changed')
    matches = []
    for index in range(20):
        row = players + index * stride
        identity = client.read_many([('read8', row + 4), ('read64', row + 8), ('read64', row + 0x18)])
        group = identity[0] - 256 if identity[0] >= 128 else identity[0]
        hardware_sha = hashlib.sha256(identity[1].to_bytes(8, 'big')).hexdigest()
        if identity[2] == int(args.character, 16) and group == args.group and hardware_sha == args.hardware_sha256:
            matches.append((index, row, identity))
    if len(matches) != 1:
        raise RuntimeError('fresh C03/reserved group does not join exactly one native player')
    pool, player, identity = matches[0]
    owner = client.read('read32', mapping + 8 + pool * 4)
    if owner in (0, 0xffffffff):
        raise RuntimeError('owned player has no resource generation')
    if args.entry:
        cached = json.loads(args.entry.read_text())
        if cached['process'] != list(process) or cached['identity_join']['owner'] != owner:
            raise RuntimeError('cached entry belongs to a different process/player generation')
        entry, registry = cached['entry'], cached['activity_registry']
    else:
        loaded = catalog(client)
        rows = [e for e in loaded['sensors'] if (e['key'], e['variant'], e['index']) == ('40aebf90', 39, 3)]
        if len(rows) != 1:
            raise RuntimeError('need exactly one loaded owned Tower F39')
        entry, registry = rows[0], loaded['activity_registry']
    if entry['auth_schema'] != '80802aef' or entry['sense_schema'] != '80802b18':
        raise RuntimeError('Tower F39 schemas differ')
    resource, sensor = entry['resource_address'], entry['sensor_address']

    def guard():
        header = client.read_many([('read32', resource + o) for o in (0, 4, 8, 0x104)])
        native = client.read_many([('read32', sensor + o) for o in (0, 4, 8, 12)])
        if native != [0x40aebf90, 39 << 24 | 3, 0x80802b18, 0x80802aef]:
            raise RuntimeError('F39 native identity changed')
        parent = resolve(client, entry['resource_handle'])
        if not 0 <= resource - parent < 0x100000 or resolve(client, header[3]) != sensor:
            raise RuntimeError('F39 resource generation/link changed')
        if client.read('read8', sensor + 0x15):
            raise RuntimeError('F39 awaits initial authority')
        return header, native, parent

    before = guard()
    clock = client.read('read32', 0x01ab6710)
    if not 0x10000 <= clock < 0xbfffff00 or clock % 4:
        raise RuntimeError('native clock pointer unsupported')
    timing_before = client.read_many([('read32', clock + 12), ('read32', 0x0189b33c)])
    read_auth = lambda: b''.join(v.to_bytes(4, 'big') for v in client.read_many(
        [('read32', resource + 0x10c + offset) for offset in range(0, 712, 4)]))
    authority = read_auth()
    cursor = client.read('read32', resource + 0x108)
    count = int.from_bytes(authority[:4], 'big')
    if count > 32 or cursor > count:
        raise RuntimeError('F39 count/cursor exceeds source-qualified bounds')
    entries = []
    for index in range(count):
        raw = authority[4 + 20 * index:4 + 20 * (index + 1)]
        entries.append(dict(index=index, raw_hex=raw.hex(), Unknown00=struct.unpack_from('>b', raw)[0],
                            Unknown01=struct.unpack_from('>b', raw, 1)[0], DefinitionHash=f'{int.from_bytes(raw[4:8], "big"):08x}',
                            Unknown08=raw[8], Unknown0C=raw[12], Unknown10=struct.unpack_from('>b', raw, 16)[0], Unknown11=bool(raw[17])))
    second_count = int.from_bytes(authority[644:648], 'big')
    if second_count > 16:
        raise RuntimeError('F39 second vector exceeds capacity')
    interface = client.read('read32', 0x01ab683c)
    if not 0x10000 <= interface < 0x70000000 or interface % 4:
        raise RuntimeError('exact NUX interface global absent/invalid')
    nux = b''.join(v.to_bytes(4, 'big') for v in client.read_many([('read32', interface + o) for o in range(0, 160, 4)]))
    sequence = int.from_bytes(nux[:4], 'big')
    timing_after = client.read_many([('read32', clock + 12), ('read32', 0x0189b33c)])
    authority_after = read_auth()
    if authority_after != authority or cursor != client.read('read32', resource + 0x108) or before != guard():
        raise RuntimeError('F39 authority/cursor changed across bounded read')
    if roots != client.read_many([('read32', a) for a in (0x01a1d714, 0x01a1d728, 0x01a1d72c)]):
        raise RuntimeError('native player roots changed')
    if identity != client.read_many([('read8', player + 4), ('read64', player + 8), ('read64', player + 0x18)]) or owner != client.read('read32', mapping + 8 + pool * 4):
        raise RuntimeError('native player identity/generation changed')
    if registry != client.read('read16', 0x01a1dec0) or interface != client.read('read32', 0x01ab683c) or process_identity() != process:
        raise RuntimeError('process/activity/interface changed')
    verify_peer(28012, args.pid)
    result = dict(start_unix=started, end_unix=time.time(), mode='read-only', atomic_guest_snapshot=False,
                  process=process, entry=entry, activity_registry=registry,
                  identity_join=dict(character_key_hex=args.character, group=args.group, hardware_sha256=args.hardware_sha256, pool_index=pool, owner=owner),
                  header=before, authority_before_hex=authority.hex(), authority_after_hex=authority_after.hex(),
                  cursor=cursor, count=count, entries=entries, second_count=second_count,
                  second_values=[f'{int.from_bytes(authority[648 + 4*i:652 + 4*i], "big"):08x}' for i in range(second_count)],
                  timing_before=timing_before, timing_after=timing_after,
                  nux_interface=dict(address=interface, raw_hex=nux.hex(), sequence_tag=f'{sequence:08x}',
                                     row_index=int.from_bytes(nux[4:8], 'big'), queue_count=int.from_bytes(nux[56:60], 'big')),
                  limit='Complete712-byte exact F39 authority read coherently twice. NUX160-byte interface is a bounded non-atomic source-qualified context, not proof of rendered text; original screenshots/video remain required.')
    with args.output.open('x') as stream:
        json.dump(result, stream, indent=2)
        stream.write('\n')


if __name__ == '__main__':
    main()
