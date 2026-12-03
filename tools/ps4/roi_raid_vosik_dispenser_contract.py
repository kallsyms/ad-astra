#!/usr/bin/env python3
"""Export Vosik's device-instance to spawned carry source chain.

This does not manufacture a pickup, held owner, batch, lane or impact report.
"""

import argparse
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_raid_vosik_contract import events
from roi_strike_collectible_layout import native_fields_for_schema, native_type_index
from roi_strike_contract import pointer, read_json, rows, u32, write_json


def export(directories, image_path, device_contract):
    image = Image(image_path)
    types = native_type_index(image.blob)
    tags = merged_tags(directories)
    if device_contract.get('version') != 2 or device_contract.get('executable_sha256') != image.sha256:
        raise ValueError('dispenser requires the qualified native device-target contract')

    def resource(tag, schema):
        blob = tags.get(tag, schema)
        if blob is None:
            raise ValueError(f'missing dispenser dependency {tag:08x}')
        return blob

    def entity(tag):
        blob = resource(tag, 0x80800734)
        return [u32(blob, at) for at in rows(blob, 32, 0x80800715, 12)]

    def component(tag, schema):
        blob = resource(tag, 0x80800861)
        root, instance = pointer(blob, 24), pointer(blob, 16)
        if root is None or instance is None or u32(blob, root - 4) != schema:
            raise ValueError('dispenser component definition changed')
        return blob, root, instance

    controllers = [row for row in device_contract['controllers']
                   if row['key'] == '9d51e118' and row['variant'] == 22 and 37 <= row['index'] <= 45]
    if len(controllers) != 9 or {row['index'] for row in controllers} != set(range(37, 46)):
        raise ValueError('source does not contain all nine dispenser controllers')
    for controller in controllers:
        blob, root, _ = component(int(controller['config_tag'], 16), 0x8080297B)
        if (u32(blob, root + 64), u32(blob, root + 68), struct.unpack_from('<i', blob, root + 72)[0]) != (
                0x9D51E118, controller['index'] << 16 | 22, 24):
            raise ValueError('dispenser source registry/slot/map changed')
        identity = f'{struct.unpack_from("<Q", blob, root + 104)[0]:016x}'
        targets = controller['target_placements']
        if len(targets) != 1 or targets[0]['template'] != '817eb36b' or controller['placement_identity'] != identity:
            raise ValueError('dispenser controller target changed')
        target = targets[0]
        table = resource(int(target['tag'], 16), 0x808009A2)
        if (u32(table, target['offset']), struct.unpack_from('<Q', table, target['offset'] + 128)[0]) != (
                0x817EB36B, int(identity, 16)):
            raise ValueError('dispenser target differs from its authored placement')

    if 0x817EB400 not in entity(0x817EB36B):
        raise ValueError('dispenser lost its source event component')
    blob, root, _ = component(0x817EB400, 0x80800610)
    source_events = events(blob, root)
    spawn = source_events['one_shots'][12]
    if (spawn['schema'], spawn['dispatch_kind'], spawn['unnamed_operand_20']) != (
            '808003bb', 10, '817ebbfa'):
        raise ValueError('dispenser source spawn event changed')
    if blob[spawn['offset'] + 29] != 2 or struct.unpack_from('<q', blob, spawn['offset'] + 48)[0] != 0:
        raise ValueError('dispenser no longer selects its qualified entity-creation branch')
    spawn = dict(spawn, source_mode=2, alternate_placement_pointer=0)
    charge_components = entity(0x817EBBFA)
    if not {0x817EC384, 0x817EC385, 0x817EC387}.issubset(charge_components):
        raise ValueError('spawned charge lost its carry/effect/contact components')
    carry, carry_root, _ = component(0x817EC384, 0x80802580)
    carried, released = u32(carry, carry_root + 0x490), u32(carry, carry_root + 0x4B0)
    if (carried, released) != (0x817EC390, 0xFFFFFFFF):
        raise ValueError('charge carry/release child changed')
    component(0x817EC385, 0x80802089)
    component(0x817EC387, 0x80800610)
    effects = []
    for tag in entity(carried):
        blob = resource(tag, 0x80800861)
        root = pointer(blob, 24)
        if u32(blob, root - 4) != 0x80802698:
            continue
        if (u32(blob, root + 0x220), u32(blob, root + 0x280)) != (0x8080255D, 0x80AACE4B):
            raise ValueError('carried effect identifier interface changed')
        effects.append(dict(component=f'{tag:08x}', identifier=f'{u32(blob, root + 0x28C):08x}'))
    if {row['identifier'] for row in effects} != {'4d0ea064', '244e6500'}:
        raise ValueError('source carried effect identifiers changed')

    expected = {
        0x2FC101: ('lea', 'rax, [rip + 0x1d78]'),
        0x2FC118: ('mov', 'edi, 0xa'),
        0x2FC11D: ('call', '0x2fb9c0'),
        0x2FDF34: ('mov', 'esi, dword ptr [rbx + 0x20]'),
        0x2FDF7B: ('call', '0x308ca0'),
        0x2FE09A: ('movsx', 'eax, byte ptr [r15 + 0x1d]'),
        0x2FE0A2: ('cmp', 'ecx, 2'),
        0x2FE0A5: ('jae', '0x2fe35d'),
        0x2FE272: ('test', 'rax, rax'),
        0x2FE278: ('je', '0x2fe283'),
        0x2FE283: ('call', '0x32dbf0'),
        0x2FEBDF: ('call', '0x32dbf0'),
    }
    functions, instructions = {}, {}
    for address in expected:
        function = image.function(address)
        functions[function['start']] = {key: value for key, value in function.items() if key != 'instructions'}
        instructions.update({int(row['rva'], 16): (row['operation'], row['operands'])
                             for row in function['instructions']})
    if any(instructions.get(address) != value for address, value in expected.items()):
        raise ValueError('native kind10 entity-creation consumer changed')
    layouts = {}
    for schema in (0x808003BB, 0x80802580, 0x80802089, 0x80802698):
        descriptor, table, fields = native_fields_for_schema(image.blob, schema, types)
        layouts[f'{schema:08x}'] = dict(type=types[schema], descriptor=descriptor,
                                       field_table=table, fields=fields)
    return dict(version=1, build=56578, executable_sha256=image.sha256,
                controllers=controllers, dispenser='817eb36b', event_component='817eb400',
                spawn_event=spawn, spawned_entity='817ebbfa',
                charge_components=[f'{tag:08x}' for tag in charge_components],
                carry_component='817ec384', carry_effect='817ec385', contact_component='817ec387',
                carried_child=f'{carried:08x}', released_child=f'{released:08x}', carried_effects=effects,
                layouts=layouts, sources=tags.sources, functions=functions,
                instructions=[dict(rva=f'{address:08x}', operation=op, operands=value)
                              for address, (op, value) in sorted(expected.items())],
                limits=['Source/native spawn chain only; no actual native drop or held owner has been observed.',
                        'Effect identifiers alone do not identify a particular source lane, batch or impact.',
                        'The authored device endpoint and event timing remain unqualified.'])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tags', type=Path, action='append', required=True)
    parser.add_argument('--image', type=Path, required=True)
    parser.add_argument('--device-contract', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    write_json(args.output, export(args.tags, args.image, read_json(args.device_contract)))


if __name__ == '__main__':
    main()
