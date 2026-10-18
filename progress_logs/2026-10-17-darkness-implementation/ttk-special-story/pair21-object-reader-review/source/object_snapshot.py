#!/usr/bin/env python3
"""Single read-only F4 lifecycle witness; run beside maintained /run/tools.

Missing entity is a valid observation. Changed identities/fields stop the read.
No controller input, guest call, pause, memory write, or automatic retry.
"""
import argparse
import json
import struct
import sys
import time


def words(client, address, count):
    return client.read_many([('read32', address + 4 * i) for i in range(count)])


def signed(value):
    return struct.unpack('>i', value.to_bytes(4, 'big'))[0]


def object_fields(client, entry):
    if (entry['variant'] != 4 or entry['auth_schema'] != '808007d9'
            or entry['sense_schema'] != '80800387'):
        raise RuntimeError('unsupported object sensor schemas')
    resource, sensor = entry['resource_address'], entry['sensor_address']
    if not all(0x60000000 <= p < 0x70000000 for p in (resource, sensor)):
        raise RuntimeError('object pointers outside supported arena')

    def observe():
        return dict(resource_header=words(client, resource, 8),
                    sensor_header=words(client, sensor, 4),
                    sensor_handle=client.read('read32', resource + 0x104),
                    activity=client.read('read32', sensor + 0x3c),
                    auth_generation=client.read('read32', resource + 0x110),
                    enabled=client.read('read8', resource + 0x114),
                    sensed=words(client, resource + 0x1f0, 5),
                    entity_reference=words(client, resource + 0x2e0, 2),
                    initial_pending=client.read('read8', sensor + 0x15),
                    update_pending=client.read('read8', sensor + 0x42))

    before = observe()
    expected = [int(entry['key'], 16), (4 << 24) | entry['index'],
                0x80800387, 0x808007d9]
    if (before['sensor_header'] != expected
            or before['resource_header'][2] != 0x808007dd
            or before['activity'] != entry['activity']
            or before['enabled'] not in (0, 1)
            or before['sensed'][1] >> 24 not in (0, 1)):
        raise RuntimeError('object identity/layout changed')
    return before, observe


def capture(client, pid, verify_peer, sensor_catalog, read_target, interactables):
    from rpcs3_interaction_target import UUID
    started_at = time.time()
    verify_peer(28012, pid)
    if client.query_string('uuid') != UUID:
        raise RuntimeError('unsupported executable')
    snapshot = sensor_catalog(client)
    matches = [r for r in snapshot['sensors']
               if (r['key'], r['variant'], r['index']) == ('41d61614', 4, 46)]
    if len(matches) != 1:
        raise RuntimeError('expected exactly one loaded object46')
    entry = matches[0]
    before, observe = object_fields(client, entry)
    target = None
    components = []
    if before['entity_reference'][1] != 0xffffffff:
        target = read_target(client, entry, before['resource_header'][0])
        generic = interactables(client)
        for component in generic['components']:
            if component['entity_owner'] != target['entity_handle']:
                continue
            address = component['component_address']
            header = words(client, address, 8)
            if (header[0] != int(component['definition_tag'], 16)
                    or header[2] != int(component['type_tag'], 16)
                    or header[5] != int(component['handle'], 16)
                    or header[7] != int(target['entity_handle'], 16)):
                raise RuntimeError('registered interaction identity changed')
            raw = words(client, address + 0x1b8, 8) if header[2] == 0x808028db else None
            if (words(client, address, 8) != header
                    or (raw is not None and words(client, address + 0x1b8, 8) != raw)):
                raise RuntimeError('registered interaction changed during read')
            components.append(dict(component, header_words=header,
                                   filter_activation_raw_1b8_1d7=raw))
    if observe() != before:
        raise RuntimeError('object lifecycle changed during read')
    current = sensor_catalog(client)
    fresh = [r for r in current['sensors']
             if (r['key'], r['variant'], r['index']) == ('41d61614', 4, 46)]
    identity_fields = ('resource_handle', 'resource_address', 'sensor_address',
                       'key', 'variant', 'index', 'sense_schema', 'auth_schema', 'activity')
    if (any(k not in entry for k in identity_fields)
            or len(fresh) != 1 or current['activity_registry'] != snapshot['activity_registry']
            or any(fresh[0].get(k) != entry.get(k) for k in identity_fields)):
        raise RuntimeError('object catalog resource replaced during read')
    if target is not None:
        final_components = [r for r in interactables(client)['components']
                            if r['entity_owner'] == target['entity_handle']]
        component_fields = ('handle', 'component_address', 'definition_tag',
                            'type_tag', 'entity_owner')
        identities = lambda rows: sorted(tuple(r[k] for k in component_fields) for r in rows)
        if identities(final_components) != identities(components):
            raise RuntimeError('object interaction association changed during read')
        for component in components:
            address = component['component_address']
            raw = component['filter_activation_raw_1b8_1d7']
            if (words(client, address, 8) != component['header_words']
                    or (raw is not None and words(client, address + 0x1b8, 8) != raw)):
                raise RuntimeError('associated interaction changed after object bracket')
    if observe() != before:
        raise RuntimeError('object lifecycle changed after catalog resolution')
    if (client.status()['status'] != 'running' or client.query_string('uuid') != UUID
            or client.read('read16', 0x01a1dec0) != snapshot['activity_registry']):
        raise RuntimeError('native activity changed during read')
    verify_peer(28012, pid)
    return dict(started_at=started_at, timestamp=time.time(), pid=pid, uuid=UUID,
                activity_registry=snapshot['activity_registry'], sensor=entry,
                raw=before, auth_generation_signed=signed(before['auth_generation']),
                sensed_generation_signed=signed(before['sensed'][0]),
                sensed_live=bool(before['sensed'][1] >> 24),
                bound_entity_present=target is not None,
                target=target, associated_components=components,
                memory_writes=0, inputs_sent=0,
                semantics='raw native lifecycle fields; pending flags retained; no interaction eligibility conclusion')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', type=int, required=True)
    args = parser.parse_args()
    if args.pid <= 0:
        parser.error('positive owned PID required')
    sys.path.insert(0, '/run/tools')
    from rpcs3ctl import PineClient
    from rpcs3_transition_state import verify_peer
    from rpcs3_sensor_catalog import catalog
    from rpcs3_interaction_target import read_target
    from rpcs3_interactables import catalog as interactables
    try:
        result = capture(PineClient(), args.pid, verify_peer, catalog, read_target, interactables)
    except Exception as error:
        print(json.dumps(dict(timestamp=time.time(), pid=args.pid,
                              guard_failure=str(error), memory_writes=0, inputs_sent=0)))
        raise SystemExit(1) from None
    print(json.dumps(result, indent=2))


if __name__ == '__main__':
    main()
