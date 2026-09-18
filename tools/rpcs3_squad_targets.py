#!/usr/bin/env python3
"""Read positions of members of one loaded Destiny 1.24 authored squad.

Membership is not proof of life; dead members can remain. Positions are not
safe player landing points. Only bounded PINE reads, no guest calls or writes.
"""
import argparse
import json
import math
import struct
import time

UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'


def read_squad(client, entry):
    if (entry['variant'] != 1 or entry.get('sense_schema') != '80800357'
            or entry.get('auth_schema') != '8080071e'):
        raise RuntimeError('unsupported squad sensor schemas')
    def words(address, count):
        return client.read_many([('read32', address+4*i) for i in range(count)])
    def u(address):
        return client.read('read32', address)
    resource, sensor = entry['resource_address'], entry['sensor_address']
    header = words(resource, 3)
    if header[1:] != [0x3e4, 0x808005a7]:
        raise RuntimeError('unsupported squad component layout')
    sensor_handle = u(resource+0x104)
    identity = words(sensor, 4)
    if identity != [int(entry['key'], 16), 0x01000000 | entry['index'], 0x80800357, 0x8080071e]:
        raise RuntimeError('squad sensor identity changed')
    activity = u(sensor+0x3c)
    if activity != entry['activity']:
        raise RuntimeError('squad activity changed')
    # 24555c bounds iterator with +1d8; 24553c returns +1e0+i*8.
    count = u(resource+0x1d8)
    if not 0 <= count <= 32:
        raise RuntimeError('unsupported squad member count')
    members = words(resource+0x1dc, 2*count)
    actors, actor_stride = words(0x01a1e168, 2)
    entities, entity_stride = words(0x01a1d9e8, 2)
    if (actor_stride != 0x28e0 or entity_stride != 0xc0
            or not 0x60000000 <= actors < 0x68000000
            or not 0x60000000 <= entities < 0x68000000):
        raise RuntimeError('unsupported actor/entity tables')
    targets, unresolved, guards = [], [], []
    for index in range(count):
        token, handle = members[2*index:2*index+2]
        if handle == 0xffffffff:
            unresolved.append(dict(member=index, reason='absent actor handle'))
            continue
        actor = actors+(handle & 8191)*actor_stride
        # 21aee4 indexes this actor table; +2c is the exact generation handle.
        squad, _, actual_handle, owner = words(actor+0x24, 4)
        if actual_handle != handle or squad != entry['resource_handle']:
            raise RuntimeError('stale actor handle or different owning squad')
        guards.append((actor+0x24, [squad, 0, handle, owner]))
        if owner == 0xffffffff:
            unresolved.append(dict(member=index, actor_handle=f'{handle:08x}', reason='absent entity owner'))
            continue
        entity = entities+(owner & 8191)*entity_stride
        row = words(entity, entity_stride//4)
        if row[3] != owner:
            raise RuntimeError('stale entity owner')
        position = list(struct.unpack('>3f', struct.pack('>3I', *row[36:39])))
        if not all(math.isfinite(v) and abs(v) < 10000 for v in position):
            raise RuntimeError('invalid member position')
        guards.append((entity+12, [owner]))
        targets.append(dict(member=index, member_token=f'{token:08x}', actor_handle=f'{handle:08x}',
                            actor_address=actor, owner=owner, entity_address=entity,
                            entity_flags=f'{row[1]:08x}', position=position, alive=None))
    # Recheck generations and ownership without requiring moving coordinates to
    # remain fixed. A membership/lifetime race invalidates the entire sample.
    for address, expected in guards:
        actual = words(address, len(expected))
        if len(expected) == 4:
            actual[1] = 0  # +28 has no identity claim here.
        if actual != expected:
            raise RuntimeError('member identity changed during read')
    if (words(resource, 3) != header or u(resource+0x104) != sensor_handle
            or u(resource+0x1d8) != count or words(resource+0x1dc, 2*count) != members
            or words(sensor, 4) != identity or u(sensor+0x3c) != activity
            or words(0x01a1e168, 2) != [actors, actor_stride]
            or words(0x01a1d9e8, 2) != [entities, entity_stride]):
        raise RuntimeError('squad lifetime changed during read')
    return dict(key=entry['key'], variant=1, index=entry['index'], activity=activity,
                definition=f'{header[0]:08x}', resource_address=resource, member_count=count,
                targets=targets, unresolved=unresolved, safe_player_landing=False,
                alive_status_known=False)


def main():
    from rpcs3ctl import PineClient, read_pid
    from rpcs3_sensor_catalog import catalog
    from rpcs3_transition_state import verify_peer
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', type=int, help='defaults to the owned RPCS3 PID; PINE peer is still verified')
    parser.add_argument('--port', type=int, default=28012)
    parser.add_argument('--key', required=True, type=lambda value: int(value, 16))
    parser.add_argument('--index', required=True, type=int, action='append')
    args = parser.parse_args()
    args.pid = args.pid or read_pid()
    if not args.pid or args.pid <= 0 or not 1 <= len(args.index) <= 32 or len(set(args.index)) != len(args.index) or any(not 0 <= i <= 65535 for i in args.index) or not 0 <= args.key <= 0xffffffff:
        parser.error('require positive PID and valid key/index')
    verify_peer(args.port, args.pid)
    client = PineClient(args.port)
    if client.query_string('uuid') != UUID:
        raise RuntimeError('unsupported executable UUID')
    snapshot = catalog(client)
    samples = []
    for index in args.index:
        matches = [entry for entry in snapshot['sensors'] if int(entry['key'], 16) == args.key
                   and entry['variant'] == 1 and entry['index'] == index]
        if len(matches) != 1:
            raise RuntimeError(f'expected one loaded squad{index}, found {len(matches)}')
        samples.append(read_squad(client, matches[0]))
    result = samples[0] if len(samples) == 1 else {'squads': samples}
    if (client.query_string('uuid') != UUID or client.status()['status'] != 'running'
            or client.read('read16', 0x01a1dec0) != snapshot['activity_registry']):
        raise RuntimeError('game activity changed during sample')
    verify_peer(args.port, args.pid)
    print(json.dumps(dict(timestamp=time.time(), pid=args.pid, uuid=UUID, **result), indent=2))


if __name__ == '__main__':
    main()
