#!/usr/bin/env python3
"""Export Vosik's authored monitor/room entity and event/expression closure.

The source contains timers, operands and native bindings. Their presence does
not assign gameplay meaning to an unnamed event or qualify a charge impact.
"""

import argparse
import hashlib
from pathlib import Path
import struct

from roi_raid_foundry_contract import endpoint
from roi_strike_collectible_layout import native_fields_for_schema, native_type_index
from roi_strike_contract import Tags, pointer, read_json, rows, u32, write_json
from item_visuals import BUILD_56578_IMAGES


ENTITIES = (0x817A470F, 0x817A4714, 0x817A4716)


def events(blob, root):
    result = {}
    for namespace, field in [('triggers', 0x110), ('sustained', 0x120), ('one_shots', 0x130)]:
        values = []
        for index, entry in enumerate(rows(blob, root + field, 0x80800629, 8)):
            at = pointer(blob, entry)
            value = dict(index=index, offset=at, schema=f'{u32(blob, at - 4):08x}',
                         name_hash=f'{u32(blob, at):08x}', dispatch_kind=blob[at + 28],
                         delay_seconds=struct.unpack_from('<2f', blob, at + 12),
                         duration_seconds=struct.unpack_from('<2f', blob, at + 20))
            if namespace == 'triggers':
                value['children'] = [dict(namespace=blob[p], index=struct.unpack_from('<H', blob, p + 2)[0])
                                     for p in rows(blob, at + 32, 0x8080052C, 4)]
            else:
                value['unnamed_operand_20'] = f'{u32(blob, at + 32):08x}'
            values.append(value)
        result[namespace] = values
    result['inputs'] = [dict(index=index, resource=f'{u32(blob, at):08x}',
                             view_offset=struct.unpack_from('<Q', blob, at + 8)[0],
                             schema=f'{u32(blob, at + 16):08x}', name_hash=f'{u32(blob, at + 32):08x}')
                        for index, at in enumerate(rows(blob, root + 0x150, 0x80800927, 40))]
    return result


def expressions(blob, root):
    channels = []
    for index, at in enumerate(rows(blob, root + 0xB8, 0x80800883, 112)):
        code = bytes(blob[p] for p in rows(blob, at + 8, 0x80800009, 1))
        constants = [struct.unpack_from('<4f', blob, p) for p in rows(blob, at + 24, 0x80800090, 16)]
        channels.append(dict(index=index, name_hash=f'{u32(blob, at):08x}', bytecode=code.hex(), constants=constants,
                             input_indices=[struct.unpack_from('<h', blob, p)[0]
                                            for p in rows(blob, at + 56, 0x80800007, 2)],
                             writable_slot=struct.unpack_from('<h', blob, at + 72)[0],
                             unnamed_4a=struct.unpack_from('<h', blob, at + 74)[0]))
    result = dict(channels=channels)
    for name, field in [('writable_names', 0xD8), ('native_input_names', 0xF8)]:
        result[name] = [dict(scope=f'{u32(blob, at):08x}', name_hash=f'{u32(blob, at + 4):08x}', channel=u32(blob, at + 8))
                        for at in rows(blob, root + field, 0x8080087B, 12)]
    return result


def export(source, tags, image):
    if hashlib.sha256(image).hexdigest() not in BUILD_56578_IMAGES:
        raise ValueError('unsupported native executable; expected supplied build56578')
    types = native_type_index(image)
    result = dict(version=1, build=56578, registry='9d51e118', map_bubble=24,
                  scope='normal Vosik source graph; unnamed operands/timers are not gameplay completion proof',
                  controllers=[r for r in source['controllers'] if r.get('key') == '9d51e118'],
                  entities={}, components={}, layouts={}, dynamic_types={})
    schemas = {0x80800610, 0x808008F6, 0x80800883, 0x8080054E}
    for tag in ENTITIES:
        blob = tags.get(tag, 0x80800734)
        if blob is None:
            continue
        components = [u32(blob, at) for at in rows(blob, 32, 0x80800715, 12)]
        result['entities'][f'{tag:08x}'] = dict(
            components=[f'{c:08x}' for c in components],
            bindings=[dict(input=endpoint(blob, at), output=endpoint(blob, at + 40), output_index=u32(blob, at + 80))
                      for at in rows(blob, 48, 0x8080054E, 88)])
        for component in components:
            key = f'{component:08x}'
            if key in result['components']:
                continue
            data = tags.get(component, 0x80800861)
            if data is None:
                continue
            root, runtime = pointer(data, 24), pointer(data, 16)
            schema = u32(data, root - 4)
            value = dict(definition=f'{schema:08x}', root=root,
                         runtime_schema=f'{u32(data, runtime - 4):08x}', runtime_offset=runtime)
            for dynamic in (schema, u32(data, runtime - 4)):
                if dynamic in types or f'{dynamic:08x}' in result['dynamic_types']:
                    continue
                metadata = tags.get(dynamic, 0x80800000)
                if metadata is not None:
                    if struct.unpack_from('<Q', metadata)[0] != len(metadata):
                        raise ValueError('dynamic component metadata extent differs')
                    result['dynamic_types'][f'{dynamic:08x}'] = dict(
                        parent=f'{u32(metadata, 16):08x}', structure_size=u32(metadata, 20),
                        guid=f'{u32(metadata, 8):08x}',
                        scope='declared metadata identity/parent; additional fields and consumer semantics not inferred')
            if schema == 0x80800610:
                value.update(events(data, root))
            elif schema == 0x808008F6:
                value.update(expressions(data, root))
            result['components'][key] = value
    if tags.missing:
        raise ValueError(f'Vosik entity components missing: {sorted(tags.missing)}')
    for schema in sorted(schemas):
        descriptor, table, fields = native_fields_for_schema(image, schema, types)
        result['layouts'][f'{schema:08x}'] = dict(descriptor=descriptor, field_table=table, fields=fields, **types[schema])
    result['source_hashes'] = tags.sources
    result['image_sha256'] = hashlib.sha256(image).hexdigest()
    return result


def boss_shields(source, tags, image):
    from roi_raid_foundry_contract import damage_profiles

    digest = hashlib.sha256(image).hexdigest()
    if digest not in BUILD_56578_IMAGES:
        raise ValueError('unsupported native executable; expected supplied build56578')
    installed = {row['index']: row for row in source['controllers']
                 if row.get('key') == '9d51e118' and row['variant'] == 24}
    profiles = {
        51: ('ho_inner_shield', '817a46b8', 0x817A46FF, 7800.0, 1, 0, [4]),
        53: ('ho_outer_shield', '817a46ba', 0x817A48C4, 1280.0, 3, 1, [4]),
        54: ('ho_inner_shield_hardmode', '817a46bb', 0x817A470C, 19500.0, 1, 0, [4]),
        55: ('ho_invincibility', '817a49d5', 0x80AAA3A4, 9999.0, 1, 99, []),
        56: ('ho_heal_shield', '817a46bc', 0x817A470C, 19500.0, 1, 0, [4]),
    }
    exported = damage_profiles(tags, dict.fromkeys(profile[2] for profile in profiles.values()))
    holders = []
    for index, (name, entity, damage, maximum, kind, priority, accepted) in profiles.items():
        row = installed[index]
        if (row['name'], row['attached_entity'], row['map_bubble']) != (name, entity, 24):
            raise ValueError(f'Vosik holder {index} changed its installed source')
        blob = tags.get(int(entity, 16), 0x80800734)
        if [u32(blob, at) for at in rows(blob, 32, 0x80800715, 12)].count(damage) != 1:
            raise ValueError(f'Vosik holder {index} no longer contains its exact damage section')
        profile = exported['profiles'][f'{damage:08x}']
        sections = profile['sections']
        if profile['base_vitality'] != maximum or profile['shield_sections'] != [dict(priority=priority, section_index=0)] or (
                len(sections) != 1 or sections[0]['kind'] != kind or sections[0]['default_scale'] != 0):
            raise ValueError(f'Vosik holder {index} changed its physical shield profile')
        rules = sections[0]['rules']
        if len(rules) != bool(accepted) or (rules and (rules[0]['include_categories'], rules[0]['ignore_flags'],
                rules[0]['scale']) != (accepted, [0, 1, 1, 1], 1.0)):
            raise ValueError(f'Vosik holder {index} changed its selective damage rule')
        holders.append(dict(index=index, name=name, entity=entity, damage=f'{damage:08x}', profile=profile))
    return dict(version=1, build=56578, registry='9d51e118', map_bubble=24, image_sha256=digest,
                source_hashes=tags.sources, holders=holders,
                limit='Installed shield definitions and priorities. The explicit Normal lifetime and physical hit sequence still need current-client observation.')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--source', type=Path, required=True)
    parser.add_argument('--tags', type=Path, action='append', required=True)
    parser.add_argument('--native-image', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--boss-shields', action='store_true', help='export the exact installed Vosik shield holders')
    args = parser.parse_args()
    tags = Tags(args.tags[0])
    for directory in args.tags[1:]:
        for tag, entry in Tags(directory).paths.items():
            if tag in tags.paths:
                previous = tags.paths[tag]
                if previous[1] != entry[1] or previous[0].read_bytes() != entry[0].read_bytes():
                    raise ValueError('conflicting installed component revisions')
            else:
                tags.paths[tag] = entry
    source, image = read_json(args.source), args.native_image.read_bytes()
    if args.boss_shields:
        write_json(args.output, boss_shields(source, tags, image))
        return
    result = export(source, tags, image)
    write_json(args.output, result)
    print(f"{len(result['entities'])} entities, {len(result['components'])} component definitions; no synthetic mechanic inputs")


if __name__ == '__main__':
    main()
