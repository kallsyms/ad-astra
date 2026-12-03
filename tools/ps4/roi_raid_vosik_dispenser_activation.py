#!/usr/bin/env python3
"""Join the installed Vosik dispenser's device position to its native spawn action."""

import argparse
import hashlib
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_raid_foundry_contract import endpoint
from roi_raid_vosik_contract import events, expressions
from roi_strike_contract import pointer, read_json, rows, u32, write_json


DISPENSER = 0x817EB36B
DEVICE = 0x817EB3F9
EXPRESSION = 0x817EB3F7
EVENT = 0x817EB400


def export(args, overrides=None):
    image = Image(args.image)
    tags = merged_tags(args.tags)
    target_contract, spawn_contract = read_json(args.targets), read_json(args.dispenser)
    if any(contract['version'] != version or contract['executable_sha256'] != image.sha256
           for contract, version in ((target_contract, 2), (spawn_contract, 1))):
        raise ValueError('installed dispenser and device target contracts differ')
    if (spawn_contract['dispenser'], spawn_contract['event_component'],
            spawn_contract['spawned_entity']) != ('817eb36b', '817eb400', '817ebbfa'):
        raise ValueError('common charge creation source changed')

    def resource(tag, schema):
        blob = tags.get(tag, schema)
        if blob is None:
            raise ValueError(f'missing dispenser source {tag:08x}')
        return (overrides or {}).get(tag, blob)

    def component(tag, schema):
        blob = resource(tag, 0x80800861)
        root = pointer(blob, 24)
        if root is None or u32(blob, root - 4) != schema:
            raise ValueError(f'dispenser component schema changed for {tag:08x}')
        return blob, root

    entity = resource(DISPENSER, 0x80800734)
    components = [u32(entity, at) for at in rows(entity, 32, 0x80800715, 12)]
    if any(components.count(tag) != 1 for tag in (DEVICE, EXPRESSION, EVENT)):
        raise ValueError('dispenser has no unique device, expression or event')
    device, device_root = component(DEVICE, 0x808025E3)
    if u32(device, pointer(device, 16) - 4) != 0x808028EF:
        raise ValueError('dispenser device runtime class changed')
    if pointer(device, 2432) != device_root or (u32(device, 2440), u32(device, 2448)) != (0x80AB02DB, 0x6D408B83):
        raise ValueError('dispenser device position property changed')
    # The target interface is an entity export, separate from the concrete
    # device component's runtime class. Resolve its unique authored row.
    target_type = target_contract['target_component']
    if (target_type['schema'], target_type['guid']) != ('8080076b', '85c13fa6'):
        raise ValueError('dispenser target interface changed')
    hash_table, exports = pointer(entity, 0x60), pointer(entity, 0x70)
    capacity, count = struct.unpack_from('<Q', entity, 0x58)[0], struct.unpack_from('<Q', entity, 0x68)[0]
    if (capacity, count) != (256, 194) or struct.unpack_from('<QI', entity, hash_table) != (capacity, 0x80800361) or (
            struct.unpack_from('<QI', entity, exports) != (count, 0x80800370)):
        raise ValueError('dispenser interface table shape changed')
    entries = [packed for guid, packed in struct.iter_unpack('<II', entity[hash_table+16:hash_table+16+capacity*8])
               if guid == 0x85C13FA6]
    if entries != [0x0001007E]:
        raise ValueError('dispenser target interface lost its unique export')
    export_offset = exports + 16 + (entries[0] & 0x7FFF) * 40
    if (u32(entity, export_offset + 12), u32(entity, export_offset + 16),
            u32(entity, export_offset + 24), u32(entity, export_offset + 32)) != (
            0x808028EF, DEVICE, 2280, 0x80AB02D5):
        raise ValueError('dispenser lookup interface binds a different component')
    event_edges = []
    for at in rows(entity, 48, 0x8080054E, 88):
        input_edge = endpoint(entity, at)
        if input_edge['resource'] == '817eb400' and input_edge['view_offset'] == 21744:
            event_edges.append(dict(input=input_edge, output=endpoint(entity, at + 40),
                                    index=u32(entity, at + 80)))
    if len(event_edges) != 1 or (event_edges[0]['input']['schema'],
            event_edges[0]['output']['resource'], event_edges[0]['output']['schema'],
            event_edges[0]['index']) != ('80800927', '817eb3f7', '808005ab', 9):
        raise ValueError('dispenser lost its exact position expression edge')

    blob, root = component(EXPRESSION, 0x808008F6)
    use = expressions(blob, root)
    expected_name = dict(scope='811c9dc5', name_hash='6d408b83', channel=9)
    if (use['native_input_names'].count(expected_name) != 1 or
            use['channels'][9]['name_hash'] != expected_name['name_hash'] or
            use['channels'][9]['bytecode'] or use['channels'][9]['input_indices'] or
            expected_name in use['writable_names']):
        raise ValueError('dispenser position is no longer a plain native input')

    blob, root = component(EVENT, 0x80800610)
    graph = events(blob, root)
    triggers = graph['triggers']
    threshold = triggers[6]['offset']
    lower, upper, input_index = struct.unpack_from('<ffI', blob, threshold + 64)
    if ((triggers[6]['schema'], triggers[6]['dispatch_kind']) != ('80800757', 6) or
            (lower, upper, input_index) != (1, float.fromhex('0x1.fffffep+127'), 0) or
            graph['inputs'][0]['name_hash'] != expected_name['name_hash']):
        raise ValueError('dispenser full-position range or input changed')
    root_children = [(child['namespace'], child['index']) for child in triggers[0]['children']]
    if (0, 6) not in root_children:
        raise ValueError('dispenser full-position trigger is no longer rooted')
    edges = {6: [(0, 7), (0, 10)], 10: [(0, 11), (0, 14)],
             11: [(0, 12), (2, 12), (2, 13), (2, 14)], 12: [(1, 10), (0, 13)]}
    for index, expected in edges.items():
        actual = [(child['namespace'], child['index']) for child in triggers[index]['children']]
        if actual != expected:
            raise ValueError('dispenser spawn path changed')
    for index in (10, 11):
        if (triggers[index]['schema'], triggers[index]['dispatch_kind']) != ('808007b0', 0):
            raise ValueError('dispenser ordered dispatch changed')
    limits = {index: list(blob[triggers[index]['offset'] + 29:triggers[index]['offset'] + 32])
              for index in (10, 11)}
    wait, spawn = graph['sustained'][10], dict(graph['one_shots'][12])
    spawn.update(source_mode=blob[spawn['offset'] + 29],
                 alternate_placement_pointer=struct.unpack_from('<q', blob, spawn['offset'] + 48)[0])
    expected_spawn = spawn_contract['spawn_event']
    spawn_keys = ('offset', 'schema', 'dispatch_kind', 'unnamed_operand_20', 'source_mode',
                  'alternate_placement_pointer')
    if (limits != {10: [0, 0, 0], 11: [1, 0, 0]} or
            (wait['dispatch_kind'], wait['duration_seconds']) != (2, (3, 3)) or
            [index for index, row in enumerate(graph['one_shots']) if row['dispatch_kind'] == 10] != [12] or
            any(spawn[key] != expected_spawn[key] for key in spawn_keys)):
        raise ValueError('dispenser repetition, delay or native spawn changed')

    expected = {
        0x2F8DA1: ('test', 'dl, dl'),
        0x2F8DA5: ('mov', 'word ptr [r8 + 0x10], 0'),
        0x2F93A8: ('call', '0x2f9e90'),
        0x2F971C: ('mov', 'al, byte ptr [rbx + 0x1d]'),
        0x2F973F: ('test', 'dl, dl'),
        0x2F9743: ('inc', 'cl'),
        0x2F9745: ('mov', 'byte ptr [rdi + 0x10], cl'),
        0x2F974B: ('cmp', 'cl, al'),
        0x2F974D: ('jb', '0x2f9755'),
        0x2F974F: ('cmp', 'byte ptr [rbx + 0x1e], 0'),
        0x2F9753: ('je', '0x2f976d'),
        0x2F9768: ('jmp', '0x2f8cd0'),
        0x2FABE8: ('movsxd', 'rax, dword ptr [r15 + 0x48]'),
        0x2FAC54: ('vucomiss', 'xmm0, dword ptr [r15 + 0x40]'),
        0x2FAC5A: ('jae', '0x2fac6b'),
        0x2FAC71: ('vucomiss', 'xmm1, xmm0'),
        0x2FAC75: ('setae', 'al'),
        0x2FAC80: ('jne', '0x2faced'),
        0x2FAC88: ('mov', 'byte ptr [r14 + 0x14], 1'),
        0x2FACD8: ('mov', 'edx, 1'),
        0x2FACDD: ('call', '0x2f8cd0'),
        0x2FACF5: ('mov', 'byte ptr [r14 + 0x14], 0'),
        0x404204: ('jmp', '0x5d3eb0'),
        0x5D2E00: ('vmovss', 'xmm0, dword ptr [rdi + 0x2b8]'),
    }
    functions, actual = {}, {}
    for at in expected:
        function = image.function(at)
        functions[function['start']] = {k: v for k, v in function.items() if k != 'instructions'}
        actual.update({int(row['rva'], 16): (row['operation'], row['operands'])
                       for row in function['instructions']})
    if any(actual.get(at) != instruction for at, instruction in expected.items()):
        raise ValueError('dispenser native range or motion consumer changed')
    controllers = [row for row in target_contract['controllers'] if row['variant'] == 22
                   and 37 <= row['index'] <= 45 and row['key'] == '9d51e118']
    expected_names = [f'd_nest_grenade_{lane}[{location}]'
                      for lane in ('right', 'center', 'left') for location in range(3)]
    if ([row['index'] for row in controllers] != list(range(37, 46)) or
            [row['name'] for row in controllers] != expected_names or
            len({row['placement_identity'] for row in controllers}) != 9 or
            any(row['map_bubble'] != 24 or len(row['target_placements']) != 1 or
                row['target_placements'][0]['template'] != '817eb36b' for row in controllers)):
        raise ValueError('dispenser placement cohort changed')
    return dict(version=1, build=56578, executable_sha256=image.sha256,
                contracts={str(path.name): hashlib.sha256(path.read_bytes()).hexdigest()
                           for path in (args.targets, args.dispenser)},
                controllers=[dict(index=row['index'], name=row['name'], identity=row['placement_identity'])
                             for row in controllers], event_binding=event_edges[0],
                device_export=dict(interface='8080076b', guid='85c13fa6', offset=export_offset,
                                   component='817eb3f9', runtime='808028ef', adapter='80ab02d5'),
                native_input=expected_name, motion_channel=0, trigger=6, range=[lower, upper],
                inactive_target=0, active_target=1, triggers=[triggers[i] for i in (0, *edges)],
                repeat=limits[11][0], ordered_completion_limits=limits,
                wait=wait, spawn=spawn, functions=functions,
                instructions=[dict(rva=f'{at:08x}', operation=op, operands=value)
                              for at, (op, value) in sorted(expected.items())], sources=tags.sources)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for file in ('image', 'targets', 'dispenser', 'output'):
        parser.add_argument('--' + file, required=True, type=Path)
    parser.add_argument('--tags', required=True, action='append', type=Path)
    parser.add_argument('--validation', type=Path)
    args = parser.parse_args()
    result = export(args)
    write_json(args.output, result)
    if args.validation is not None:
        tags = merged_tags(args.tags)
        trigger = {row['index']: row for row in result['triggers']}
        tests = (
            ('interface-target', DISPENSER, result['device_export']['offset']+16, '<I', 0x817EB3F8),
            ('device-property', DEVICE, 2448, '<I', 0),
            ('active-threshold', EVENT, trigger[6]['offset']+64, '<f', 0.5),
            ('trigger-input', EVENT, trigger[6]['offset']+72, '<I', 1),
            ('ordered-repeat', EVENT, trigger[11]['offset']+29, '<B', 2),
            ('ordered-alternate-repeat', EVENT, trigger[11]['offset']+30, '<B', 1),
            ('outer-repeat', EVENT, trigger[10]['offset']+29, '<B', 2),
            ('spawn-entity', EVENT, result['spawn']['offset']+32, '<I', 0xFFFFFFFF),
        )
        rejected = []
        for name, tag, offset, layout, value in tests:
            changed = bytearray(tags.get(tag))
            struct.pack_into(layout, changed, offset, value)
            try:
                export(args, {tag: bytes(changed)})
            except ValueError as error:
                rejected.append(dict(control=name, source=f'{tag:08x}', offset=offset, result=str(error)))
            else:
                raise ValueError(f'dispenser source mutation survived: {name}')
        write_json(args.validation, dict(version=1, executable_sha256=result['executable_sha256'], controls=rejected))


if __name__ == '__main__':
    main()
