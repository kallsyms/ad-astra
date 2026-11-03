#!/usr/bin/env python3
"""Bounded read-only discovery of the exact F15 clock's native world.

No guest calls, input, or memory writes. A matching WorldID is a candidate;
the virtual eligibility predicate still requires static qualification before
any candidate may be adopted as the interval recipient.
"""
import argparse
import importlib.util
import json
from pathlib import Path
import struct
import sys
import time

UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
CHARACTER = '200000000ef35ec8'
WORLD_REGISTRY = 0x01A20BF0
WORLD_RESOURCE = 0x01A20C70
ROOT = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT / 'tools'))


class ObservationRefused(RuntimeError):
    def __init__(self, message, partial):
        super().__init__(message)
        self.partial = partial


def require(value, message):
    if not value:
        raise RuntimeError(message)


def load_summary():
    spec = importlib.util.spec_from_file_location('summary019', ROOT / 'P05-read-summary-definition002.py')
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def pointer(value, extent=4):
    require(value % 4 == 0 and 0x10000 <= value <= 0x70000000 - extent,
            'pointer outside bounded native arena')
    return value


def words(client, address, count):
    return client.read_many([('read32', address + 4 * index) for index in range(count)])


def world_candidates(client, world_id):
    """Follow001d7a2c's typed active registry, capped at64 entries."""
    u = lambda address: client.read('read32', address)
    p, capacity = u(WORLD_REGISTRY), u(WORLD_REGISTRY + 0x10)
    pointer(p, 0x14)
    require(0 < capacity <= 64, f'unsupported typed world-registry capacity: {capacity}')
    base, bitmap_owner, stride = u(p), pointer(u(p + 8), 12), u(p + 0x10)
    require(0x640 <= stride <= 0x10000, 'unsupported typed world-entry stride')
    pointer(base, capacity * stride)
    bitmap = pointer(u(bitmap_owner + 8), 4 * ((capacity + 31) // 32))
    active = words(client, bitmap, (capacity + 31) // 32)
    header = {'registry': WORLD_REGISTRY, 'p': p, 'capacity': capacity,
              'base': base, 'bitmap_owner': bitmap_owner, 'bitmap': bitmap,
              'stride': stride, 'active_words': active}
    matches = []
    for index in range(capacity):
        if not active[index >> 5] & (1 << (index & 31)):
            continue
        entry = pointer(base + index * stride, 0x640)
        retained_id = client.read('read64', entry + 0x638)
        if retained_id != world_id:
            continue
        # The native call supplies O as r3, loads its vtable then OPD+0 EA.
        obj = pointer(u(entry + 4))
        vtable = pointer(u(obj), 16)
        opd = pointer(u(vtable + 12), 8)
        ea = pointer(u(opd))
        require(0x10000 <= ea < 0x01800000, 'predicate EA outside retained text')
        matches.append({'index': index, 'entry': entry, 'world_id': f'{retained_id:016x}',
                        'predicate_object': obj, 'predicate_vtable': vtable,
                        'predicate_opd': opd, 'predicate_ea': ea,
                        'predicate_first_16_words': words(client, ea, 16)})
    require(len(matches) == 1, 'exact F15 WorldID lacks one bounded active registry candidate')
    require(u(WORLD_REGISTRY) == p and u(WORLD_REGISTRY + 0x10) == capacity and
            u(p) == base and u(p + 8) == bitmap_owner and u(p + 0x10) == stride and
            u(bitmap_owner + 8) == bitmap and words(client, bitmap, len(active)) == active,
            'typed world registry changed during discovery')
    match = matches[0]
    require(client.read('read64', match['entry'] + 0x638) == world_id and
            u(match['entry'] + 4) == match['predicate_object'] and
            u(match['predicate_object']) == match['predicate_vtable'] and
            u(match['predicate_vtable'] + 12) == match['predicate_opd'] and
            u(match['predicate_opd']) == match['predicate_ea'],
            'world candidate/predicate binding changed during discovery')
    return {'header': header, 'candidate': match,
            'adopted': False, 'reason': 'static predicate qualification required'}


def resource_for_index(client, index, resolve):
    """Exact00108960's fresh generic-handle construction; not adoption."""
    require(0 <= index < 64 and index < 8192, 'world slot exceeds fixed discovery cap')
    u = lambda address: client.read('read32', address)
    descriptor = words(client, WORLD_RESOURCE, 13)
    data, offset, stride, mask, flags = (descriptor[2], descriptor[6], descriptor[7], descriptor[8], descriptor[12])
    require(0 < stride <= 0x10000, 'world resource generation stride outside bound')
    address = pointer(data + offset + index * stride, 4)
    generation_word = u(address)
    generation = generation_word & mask
    if flags & 0x40000000:
        handle = 0x80000000 | ((generation & 7) << 27) | ((flags & 0x3FFF) << 13) | index
    else:
        handle = ((generation & 0xFF) << 23) | ((flags & 0x3FF) << 13) | index
    # P05's source-qualified arithmetic mask retains the extended14-bit bank.
    recipient = resolve(client, handle)
    pointer(recipient, 0x18)
    require(words(client, WORLD_RESOURCE, 13) == descriptor and u(address) == generation_word,
            'world generic resource descriptor/generation changed')
    return {'descriptor_address': WORLD_RESOURCE, 'descriptor_words': descriptor,
            'generation_address': address, 'generation_word': generation_word,
            'handle': handle, 'candidate_recipient': recipient, 'adopted': False}


def qualified_sample(client, binding=None):
    """Adopt only the exact source-qualified predicate and retained WorldRef."""
    raw = discover(client, 7)
    try:
        summary = load_summary()
        candidate = raw['world_discovery']['candidate']
        expected_code = [0xA0630128, 0x546306B4, 0x7C630034, 0x5463DFFE, 0x68630001, 0x4E800020]
        require(candidate['predicate_ea'] == 0x00272C1C and
                candidate['predicate_first_16_words'][:6] == expected_code,
                'matched world predicate differs from qualified pristine six-instruction leaf')
        predicate_address = pointer(candidate['predicate_object'] + 0x128, 2)
        predicate_word = client.read('read16', predicate_address)
        raw['predicate_word'] = predicate_word
        require(predicate_word & 0x20 != 0, 'native world lookup predicate is false')
        resource = raw['generic_resource_candidate']
        world = pointer(resource['candidate_recipient'], 0x18)
        unknown, period_word = client.read_many([('read8', world + 0x10), ('read32', world + 0x14)])
        period = struct.unpack('>f', period_word.to_bytes(4, 'big'))[0]
        raw.update(native_world=world, native_unknown00=unknown, interval_word=period_word,
                   interval_milliseconds=period)
        require(unknown == 1 and period in (50.0, 100.0, 200.0), 'native S02 leaf outside fixed contrast values')
        entries = {}
        keys = ('key', 'variant', 'index', 'resource_handle', 'resource_address', 'sensor_address',
                'auth_schema', 'sense_schema', 'activity')
        for family, index, schema in ((15, 0, '808008d0'), (16, 3, '808008a3')):
            entry = summary.select_sensor(raw['catalog'], family, index, schema)
            entries[str(family)] = {key: entry[key] for key in keys}
        definition = {key: value for key, value in raw['definition'].items() if key != 'limit'}
        static = {key: raw[key] for key in ('process', 'metadata', 'controller', 'current', 'actor_address',
                                          'actor_owner', 'phase', 'world_id', 'ticks_address')}
        static.update(entries=entries, definition=definition, world_registry=raw['world_discovery'],
                      generic_resource=resource, native_world=world, native_unknown00=unknown)
        static = json.loads(json.dumps(static))
        if binding is not None:
            require(static == binding, 'same-owner F15/F16/WorldRef/source binding changed')
        else:
            require(period == 100, 'initial adopted native world is not original100ms')
        require(resource_for_index(client, candidate['index'], summary.resolve) == resource,
                'world resource changed after native interval read')
        require(client.read('read16', predicate_address) == predicate_word and
                client.read('read64', candidate['entry'] + 0x638) == int(raw['world_id'], 16) and
                client.read('read32', candidate['entry'] + 4) == candidate['predicate_object'] and
                client.read('read32', candidate['predicate_object']) == candidate['predicate_vtable'] and
                client.read('read32', candidate['predicate_vtable'] + 12) == candidate['predicate_opd'] and
                client.read('read32', candidate['predicate_opd']) == candidate['predicate_ea'],
                'world predicate/reference changed in final sample bracket')
        require(client.read('read64', raw['ticks_address'] + 8) == int(raw['world_id'], 16),
                'F15 changed world reference in final sample bracket')
        require(client.read_many([('read8', world + 0x10), ('read32', world + 0x14)]) == [unknown, period_word],
                'S02 native authority changed during interval observation')
        result = {key: raw[key] for key in ('started_unix', 'finished_unix', 'process', 'metadata', 'current',
                                          'actor_owner', 'phase', 'ticks', 'world_id', 'native_world',
                                          'native_unknown00', 'interval_word', 'interval_milliseconds', 'predicate_word')}
        result['actor_before'] = raw['actor_before']['position']
        result['actor_after'] = raw['actor_after']['position']
        result['adopted'] = True
        result['predicate_source'] = 'infrastructure/world-ref-registry-predicate-source019.json'
        return result, static
    except Exception as error:
        raise ObservationRefused(str(error), raw) from error


def discover(client, expected_phase):
    from rpcs3_assist_probe import process_identity
    from rpcs3_memory import actor_snapshot, discover_actor_address
    from rpcs3_sensor_catalog import catalog
    from rpcs3_transition_state import verify_peer
    raw = {'started_unix': time.time(), 'mode': 'read_only_discovery'}
    try:
        summary = load_summary()
        process = process_identity()
        raw['process'] = process
        verify_peer(28012, process[0])
        metadata = [client.query_string(key) for key in ('id', 'game-version', 'uuid')]
        raw['metadata'] = metadata
        require(client.status()['status'] == 'running' and metadata == ['NPUB31202', '01.24', UUID],
                'owned native metadata differs')
        controller = pointer(client.read('read32', 0x01ABC8AC), 0x94)
        current = client.read('read32', controller + 0x90)
        require(current == 56, 'actual native Restoration Current56 required')
        actor_address = discover_actor_address(client)
        actor = actor_snapshot(client, actor_address)
        owner_address = pointer(actor_address - 0x90 + 12)
        owner = client.read('read32', owner_address)
        raw.update(controller=controller, current=current, actor_address=actor_address,
                   actor_owner=owner, actor_before=actor)
        require(actor['uuid'] == UUID and owner != 0xFFFFFFFF, 'owned avatar source absent')
        initial = catalog(client)
        board = summary.select_sensor(initial, 15, 0, '808008d0')
        life = summary.select_sensor(initial, 16, 3, '808008a3')
        phase = client.read('read8', life['resource_address'] + 0x108)
        require(phase == expected_phase, 'native lifetime phase differs')
        definition = summary.definition_snapshot(client, initial, CHARACTER)
        ticks_address = board['resource_address'] + 0x4570
        tick_word = client.read('read32', ticks_address)
        world_id = client.read('read64', ticks_address + 8)
        require(0 <= tick_word < 0x80000000 and world_id != 0, 'F15 clock reference absent/outside positive bound')
        raw.update(catalog=initial, definition=definition, phase=phase, ticks=tick_word,
                   world_id=f'{world_id:016x}', ticks_address=ticks_address)
        world = world_candidates(client, world_id)
        raw['world_discovery'] = world
        raw['generic_resource_candidate'] = resource_for_index(client, world['candidate']['index'], summary.resolve)
        final = catalog(client)
        keys = ('key', 'variant', 'index', 'resource_handle', 'resource_address', 'sensor_address', 'auth_schema', 'sense_schema', 'activity')
        for family, index, schema in ((15, 0, '808008d0'), (16, 3, '808008a3')):
            before = summary.select_sensor(initial, family, index, schema)
            after = summary.select_sensor(final, family, index, schema)
            require({key: before[key] for key in keys} == {key: after[key] for key in keys},
                    'F15/F16 source/header changed during discovery')
        after_actor = actor_snapshot(client, actor_address)
        raw['actor_after'] = after_actor
        require(initial['activity_registry'] == final['activity_registry'] and
                client.read('read32', 0x01ABC8AC) == controller and client.read('read32', controller + 0x90) == current and
                client.read('read8', life['resource_address'] + 0x108) == phase and
                client.read('read64', ticks_address + 8) == world_id and
                client.read('read32', owner_address) == owner and after_actor['uuid'] == UUID,
                'native Current/lifetime/world/owner changed in final bracket')
        require(process_identity() == process and
                [client.query_string(key) for key in ('id', 'game-version', 'uuid')] == metadata,
                'native process/metadata changed in final bracket')
        verify_peer(28012, process[0])
        raw['finished_unix'] = time.time()
        return raw
    except Exception as error:
        raw['finished_unix'] = time.time()
        raise ObservationRefused(str(error), raw) from error


def main():
    from runtime020 import apply
    apply()
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--phase', type=int, choices=(3, 7), default=3)
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    from rpcs3ctl import PineClient
    try:
        result = discover(PineClient(28012), args.phase)
    except ObservationRefused as error:
        args.output.write_text(json.dumps({'status': 'refused', 'error': str(error), 'partial': error.partial}, indent=2) + '\n')
        raise
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'output': str(args.output), 'world_id': result['world_id'],
                      'candidate': result['world_discovery']['candidate'], 'adopted': False}))


if __name__ == '__main__':
    main()
