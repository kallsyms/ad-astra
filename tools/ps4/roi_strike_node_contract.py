#!/usr/bin/env python3
"""Retain Wretched Eye's six selected destructible nodes and native F4 limits.

This exports installed death requests and report suppression. It does not turn
an arbitrary missing managed object into a destruction witness.
"""

import argparse
from pathlib import Path
import struct

from dynamic_type import decode
from orbis_ownership_contract import Image
from roi_strike_collectible_layout import legacy_fields, native_fields_for_schema, native_type_index
from roi_strike_contract import Tags, pointer, read_json, rows, u32, write_json


def export(source, directories, image_path, legacy_path):
    image = Image(image_path)
    index = native_type_index(image.blob)
    tags = Tags(directories[0])
    for directory in directories[1:]:
        for tag, entry in Tags(directory).paths.items():
            if tag in tags.paths and tags.paths[tag][0].read_bytes() != entry[0].read_bytes():
                raise ValueError('conflicting node installation revisions')
            tags.paths[tag] = entry

    selected = []
    for letter, registry, ordinal in [('a', 'f71dac2a', 107), ('b', 'f71dac2a', 110),
                                     ('c', 'f71dac2a', 113), ('d', 'fa12681a', 113),
                                     ('e', 'fa12681a', 116), ('f', 'fa12681a', 119)]:
        matches = [row for row in source['controllers'] if row['key'] == registry
                   and row['variant'] == 4 and row['index'] == ordinal]
        if len(matches) != 1 or len(matches[0]['placements']) != 1:
            raise ValueError('selected node has no unique installed placement')
        row = matches[0]
        if row['name'] != f'nanite_colony_{letter}[0].o_siva_tendril_cloud':
            raise ValueError('selected node name changed')
        if row['placements'][0]['template'] != '817c2435':
            raise ValueError('selected node no longer uses the qualified destructible')
        selected.append(dict(letter=letter, registry=registry, index=ordinal,
                             config=row['config_tag'], name=row['name'],
                             placement=row['placements'][0]))

    entity = tags.get(0x817C2435, 0x80800734)
    components = [u32(entity, at) for at in rows(entity, 32, 0x80800715, 12)]
    if len(components) != 22 or 0x817C2440 not in components:
        raise ValueError('selected node damage component changed')
    damage = tags.get(0x817C2440, 0x80800861)
    root = pointer(damage, 24)
    if u32(damage, root - 4) != 0x80AAC4E7:
        raise ValueError('node damage definition changed')
    metadata = decode(tags.get(0x80AAC4E7, 0x80800000))
    names = {row['name']: row for row in metadata['members']}
    if [(names[name]['ordinal_or_offset'], names[name]['kind']) for name in
            ['base_vitality', 'damage_sections', 'kill_incident_dead_object_data']] != [
                (448, 9), (456, 23), (1252, 25)]:
        raise ValueError('named damage fields changed')
    vitality = struct.unpack_from('<f', damage, root + 448)[0]
    if vitality != 100:
        raise ValueError('node base vitality changed')

    layouts = {}
    for schema, guid, descriptor, old_array_pointer in [
            (0x808029BC, 0x90E7E196, 0x11D2F40, 72),
            (0x808029B6, 0x52E047ED, 0x1113DE0, 128)]:
        old_descriptor, old = legacy_fields(legacy_path, descriptor, guid)
        new_descriptor, table, native = native_fields_for_schema(image.blob, schema, index)
        if [(v['kind'], v['extra']) for v in old] != [(v['kind'], v['extra']) for v in native]:
            raise ValueError('complete damage response typed order changed')
        fields = [v['index'] for v in old if v['offset'] == old_array_pointer and v['kind'] == 3]
        if len(fields) != 1:
            raise ValueError('damage response array has no unique typed join')
        layouts[f'{schema:08x}'] = dict(legacy_descriptor=old_descriptor,
            native_descriptor=new_descriptor, native_table=table, legacy=old, native=native,
            array_header=native[fields[0]]['offset'] - 8,
            complete_typed_order_equal=True, native_size=index[schema]['size'])
    sections = []
    requests = []
    for section in rows(damage, root + 456, 0x808029BC, index[0x808029BC]['size']):
        responses = []
        for response in rows(damage, section + layouts['808029bc']['array_header'],
                             0x808029B6, index[0x808029B6]['size']):
            actions = []
            for field in rows(damage, response + layouts['808029b6']['array_header'], 0x8080270F, 8):
                at = pointer(damage, field)
                schema = u32(damage, at - 4)
                action = dict(offset=at, schema=f'{schema:08x}')
                if schema == 0x80802375:
                    action['request_death'] = damage[at] & 1 != 0
                    action['unknown_flags'] = damage[at] & ~1
                    requests.append((struct.unpack_from('<f', damage, response + 8)[0],
                                     damage[response + 12], damage[at]))
                actions.append(action)
            responses.append(dict(offset=response, name_hash=f'{u32(damage, response):08x}',
                vitality_threshold=struct.unpack_from('<f', damage, response + 8)[0],
                crossing_mode=damage[response + 12], actions=actions))
        sections.append(dict(offset=section, name_hash=f'{u32(damage, section + 24):08x}', responses=responses))
    if requests != [(0.0, 0, 1)]:
        raise ValueError('node no longer has exactly the qualified zero-crossing death request')

    expected = {
        0x123E47: ('call', '0x71f60'),
        0x123E4C: ('cmp', 'eax, -1'),
        0x123E5F: ('call', '0x12aa980'),
        0x123E6B: ('mov', 'byte ptr [r15 + 0x2a4], 0'),
        0x123EB0: ('and', 'ebx, 4'),
        0x123ED2: ('mov', 'byte ptr [r15 + 0x2a4], 0'),
        0x123EE9: ('call', '0x240100'),
        0x123EEE: ('xor', 'al, 1'),
        0x123EF0: ('mov', 'byte ptr [r15 + 0x2a4], al'),
    }
    getter = image.function(0x123DB0)
    actual = {int(row['rva'], 16): (row['operation'], row['operands']) for row in getter['instructions']}
    if any(actual.get(at) != value for at, value in expected.items()):
        raise ValueError('native managed-object getter changed')
    if index[0x8080092E]['guid'] != 'cf83f60b' or image.relative[0x1916EA8] != 0x123DB0:
        raise ValueError('native F4 type/method registration changed')
    return dict(version=1, build=56578, executable_sha256=image.sha256,
        selected_nodes=selected, entity='817c2435', components=[f'{v:08x}' for v in components],
        damage=dict(component='817c2440', root=root, metadata=metadata, base_vitality=vitality,
                    kill_incident_dead_object_data_raw=damage[root + 1252], sections=sections),
        layouts=layouts, native_getter=getter, sources=tags.sources,
        limits=['A missing/removed entity clears all requested argument responses, including the bound-entity getter.',
                'The installed zero-vitality death request does not make every possible managed-object removal a death.',
                'A mission-local retirement policy still needs continuous native encounter/life ownership and controlled observation.'])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--source', type=Path, required=True)
    parser.add_argument('--tags', type=Path, action='append', required=True)
    parser.add_argument('--image', type=Path, required=True)
    parser.add_argument('--legacy-image', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    write_json(args.output, export(read_json(args.source), args.tags, args.image, args.legacy_image))


if __name__ == '__main__':
    main()
