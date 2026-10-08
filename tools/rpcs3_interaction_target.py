#!/usr/bin/env python3
"""Read a loaded interaction object's position; never a safe player landing pose.

Run beside rpcs3ctl.py and rpcs3_sensor_catalog.py in the custom emulator
container. The supported 1.24 object component binds an entity handle at+0x2e4.
Validate the entity's current owner and both live references before returning.
No controller input, guest calls, pause, or memory writes are performed.
"""
import argparse
import json
import math
import struct
import time

UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
ENTITY_STRIDE = 0xc0


def read_target(client, entry, expected_config=None):
    if (entry['variant'] != 4 or entry.get('auth_schema') != '808007d9'
            or entry.get('sense_schema') != '80800387'):
        raise RuntimeError('unsupported interaction sensor schemas')
    resource, sensor = entry['resource_address'], entry['sensor_address']
    def words(address, count):
        return client.read_many([('read32', address+4*i) for i in range(count)])
    def u(address):
        return client.read('read32', address)
    header = words(resource, 3)
    definition, _, component = header
    if component != 0x808007dd:
        raise RuntimeError('unsupported interaction component layout')
    if expected_config is not None and definition != expected_config:
        raise RuntimeError('interaction controller definition differs from expected config')
    sensor_handle = u(resource+0x104)
    activity = u(sensor+0x3c)
    if 'activity' in entry and activity != entry['activity']:
        raise RuntimeError('interaction activity changed')
    # 0021546c produces this full 80800387 header at component+1f0.
    # The live byte combines entity presence and the native damage-death bit;
    # an absent object is not independently a combat destruction notification.
    sensed = words(resource+0x1f0, 5)
    generation = struct.unpack('>i', struct.pack('>I', sensed[0]))[0]
    live = sensed[1] >> 24
    if generation < 0 or live not in (0, 1):
        raise RuntimeError('unsupported object sensed generation or presence')
    owner = u(resource+0x2e4)
    if owner == 0xffffffff:
        raise RuntimeError('interaction has no entity')
    table, stride = words(0x01a1d9e8, 2)
    if stride != ENTITY_STRIDE or not 0x60000000 <= table < 0x68000000:
        raise RuntimeError('unexpected entity table')
    address = table+(owner & 0x1fff)*stride
    row = words(address, stride//4)
    if row[3] != owner:
        raise RuntimeError('interaction entity owner changed or stale')
    position = list(struct.unpack('>3f', struct.pack('>3I', *row[36:39])))
    rotation = list(struct.unpack('>4f', struct.pack('>4I', *row[32:36])))
    if not all(math.isfinite(v) for v in rotation) or abs(sum(v*v for v in rotation)-1) > 0.001:
        raise RuntimeError('invalid interaction rotation')
    if not all(math.isfinite(v) and abs(v) < 10000 for v in position):
        raise RuntimeError('invalid interaction position')
    key, identity, sense, auth = words(sensor, 4)
    if (key != int(entry['key'], 16) or identity >> 24 != 4
            or identity & 0xffff != entry['index']
            or sense != 0x80800387 or auth != 0x808007d9):
        raise RuntimeError('interaction sensor identity changed')
    if (u(resource+0x104) != sensor_handle or u(resource+0x2e4) != owner
            or u(address+12) != owner or words(resource, 3) != header
            or words(sensor, 4) != [key, identity, sense, auth]
            or u(sensor+0x3c) != activity or words(resource+0x1f0, 5) != sensed
            or words(0x01a1d9e8, 2) != [table, stride]):
        raise RuntimeError('interaction references changed during read')
    return dict(key=entry['key'], variant=4, index=entry['index'],
                definition=f'{definition:08x}', resource_address=resource,
                sensor_address=sensor, entity_handle=f'{owner:08x}',
                entity_address=address, entity_flags=f'{row[1]:08x}',
                position=position, rotation_quaternion=rotation, safe_player_landing=False,
                sensed_generation=generation, sensed_has_live_entity=bool(live),
                sensed_selected_placement=struct.unpack('>i', struct.pack('>I', sensed[2]))[0],
                sensed_used_placements=sensed[3:5], combat_destruction_proven=False)


def main():
    from rpcs3ctl import PineClient, read_pid
    from rpcs3_sensor_catalog import catalog
    from rpcs3_transition_state import verify_peer
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--key', required=True, type=lambda x: int(x, 16))
    parser.add_argument('--index', required=True, type=int)
    parser.add_argument('--pid', type=int, help='expected owned RPCS3 PID; defaults to rpcs3ctl PID')
    parser.add_argument('--port', type=int, default=28012)
    parser.add_argument('--expected-config', type=lambda x: int(x, 16),
                        help='require this object controller definition, not the spawned entity tag')
    args = parser.parse_args()
    args.pid = args.pid or read_pid()
    if (not args.pid or args.pid <= 0 or not 0 <= args.key <= 0xffffffff
            or not 0 <= args.index <= 65535
            or (args.expected_config is not None and not 0 <= args.expected_config <= 0xffffffff)):
        parser.error('require positive PID and valid key, index and optional config')
    verify_peer(args.port, args.pid)
    client = PineClient(args.port)
    if client.query_string('uuid') != UUID:
        raise RuntimeError('unsupported executable')
    snapshot = catalog(client)
    matches = [r for r in snapshot['sensors'] if int(r['key'], 16) == args.key
               and r['variant'] == 4 and r['index'] == args.index]
    if len(matches) != 1:
        raise RuntimeError(f'expected one loaded interaction, found {len(matches)}')
    result = read_target(client, matches[0], args.expected_config)
    if (client.query_string('uuid') != UUID or client.status()['status'] != 'running'
            or client.read('read16', 0x01a1dec0) != snapshot['activity_registry']):
        raise RuntimeError('game activity changed during observation')
    verify_peer(args.port, args.pid)
    print(json.dumps(dict(timestamp=time.time(), pid=args.pid, uuid=UUID, **result), indent=2))


if __name__ == '__main__':
    main()
