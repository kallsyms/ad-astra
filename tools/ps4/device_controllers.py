#!/usr/bin/env python3
"""Qualify native F22 channel feedback without assigning endpoint semantics."""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_strike_collectible_layout import native_fields_for_schema, native_type_index
from roi_strike_contract import Tags, placement, pointer, read_json, rows, u32, write_json


def device_placements(source, tags, world_roots):
    result = {}

    def add(tag, blob, at, origin):
        if at < 0 or at + 144 > len(blob):
            raise ValueError('device placement exceeds its source table')
        key = tag, at
        value = dict(origin=origin, tag=f'{tag:08x}',
                     identity=f'{struct.unpack_from("<Q", blob, at + 128)[0]:016x}',
                     **placement(blob, at))
        if key in result and result[key] != value:
            raise ValueError('conflicting device placement sources')
        result[key] = value

    for controller in source['controllers']:
        if controller.get('variant') != 4:
            continue
        tag = int(controller['config_tag'], 16)
        blob = tags.get(tag, 0x80800861)
        if blob is None:
            raise ValueError(f'missing placed object component {tag:08x}')
        for value in controller.get('placements', []):
            add(tag, blob, value['offset'], 'scenario-object')
    visited = set()
    for tag in world_roots:
        root = tags.get(tag)
        if root is None:
            raise ValueError(f'missing world map root {tag:08x}')
        for at in rows(root, 8, 0x80800767, 4):
            container = tags.get(u32(root, at), 0x80800343)
            if container is None:
                raise ValueError('world map container is absent')
            for entry in rows(container, 24, 0x80804109, 4):
                table_tag = u32(container, entry)
                if table_tag in visited:
                    continue
                visited.add(table_tag)
                path = tags.paths.get(table_tag)
                if path is None:
                    raise ValueError(f'missing world placement dependency {table_tag:08x}')
                if path[1] != 0x808009A2:
                    continue
                table = tags.get(table_tag, 0x808009A2)
                for offset in rows(table, 8, 0x80800406, 144):
                    add(table_tag, table, offset, 'world-map')
    return list(result.values())


def export(source, directory, image_path, wire_path, world_roots=(), require_targets=False):
    image = Image(image_path)
    index = native_type_index(image.blob)
    definition = index[0x8080297B]
    runtime = index[0x80803087]
    if (definition['guid'], definition['parent'], definition['size']) != ('5054acf5', '80800f2f', 112) or (
            runtime['guid'], runtime['parent'], runtime['size']) != ('4269ead1', '80800f51', 560):
        raise ValueError('native device definition/runtime identity changed')
    fields = native_fields_for_schema(image.blob, 0x8080297B, index)[2]
    if fields[-1] != dict(index=8, offset=96, kind=1, extra=[]):
        raise ValueError('native device name is not the qualified final string')
    if image.relative.get(0x19D1FC0) != 0x28F5A00 or image.relative.get(0x19B2AB8) != 0x28F5A00:
        raise ValueError('native device class registration/GOT changed')
    expected = {
        0xBF81CE: ('lea', 'rdx, [rip + 0xdba8e3]'),
        0xBF81D5: ('mov', 'rdx, qword ptr [rdx]'),
        0xBF83B8: ('mov', 'edx, dword ptr [rdx]'),
        0xBF83C0: ('lea', 'rdx, [rip + 0xdaae39]'),
        0xBF83D8: ('mov', 'dword ptr [rip + 0x1ce7516], 4'),
        0x403E56: ('lea', 'rdi, [r15 + 0x228]'),
        0x403EB1: ('call', '0x5d2e00'),
        0x403EB6: ('vmovss', 'dword ptr [r15 + 0x210], xmm0'),
        0x403EBF: ('mov', 'eax, dword ptr [rbx + 0x740]'),
        0x403ECF: ('call', '0x5d3d70'),
        0x403EDD: ('mov', 'eax, dword ptr [rbx + 0x730]'),
        0x403EED: ('call', '0x5d3d80'),
        0x403EFB: ('mov', 'eax, dword ptr [rbx + 0x738]'),
        0x40417E: ('movsx', 'edx, word ptr [r14 + 0x204]'),
        0x40418A: ('cmp', 'edx, dword ptr [rbx + 0x730]'),
        0x4041A6: ('call', '0x5d3d90'),
        0x4041AB: ('movsx', 'edx, word ptr [r14 + 0x20c]'),
        0x4041B7: ('cmp', 'edx, dword ptr [rbx + 0x738]'),
        0x4041D3: ('call', '0x5d3e20'),
        0x4041D8: ('movsx', 'edx, word ptr [r14 + 0x1fc]'),
        0x4041E4: ('cmp', 'edx, dword ptr [rbx + 0x740]'),
        0x404204: ('jmp', '0x5d3eb0'),
        0x5D2E00: ('vmovss', 'xmm0, dword ptr [rdi + 0x2b8]'),
        0x5D3D70: ('vmovss', 'xmm0, dword ptr [rdi + 0x98]'),
        0x5D3D80: ('vmovss', 'xmm0, dword ptr [rdi + 0x530]'),
        0x1202AC: ('lea', 'rsi, [r8 + rsi + 0x68]'),
        0x1202B4: ('call', '0x322850'),
        0x1202BC: ('call', '0x322890'),
        0x322862: ('mov', 'rax, qword ptr [rsi]'),
        0x32286F: ('mov', 'qword ptr [rdi], rcx'),
        0x322910: ('mov', 'rdx, qword ptr [rsi + rdx + 0xa0]'),
        0x322918: ('cmp', 'rdx, qword ptr [r14]'),
        0x32DDA1: ('mov', 'rax, qword ptr [r15 + 0x80]'),
        0x32DDA8: ('mov', 'qword ptr [r13 + r12 + 0xa0], rax'),
        0x403FC4: ('lea', 'rax, [rip + 0x15168a5]'),
        0x403FDB: ('call', '0x337fe0'),
        0x4040B8: ('mov', 'qword ptr [r14 + 0x228], rax'),
    }
    functions, instructions = {}, {}
    for at in expected:
        function = image.function(at)
        functions[function['start']] = {key: value for key, value in function.items() if key != 'instructions'}
        instructions.update({int(row['rva'], 16): (row['operation'], row['operands']) for row in function['instructions']})
    if any(instructions.get(at) != value for at, value in expected.items()):
        raise ValueError('native device class/getter/channel consumer changed')
    registration = image.function(0xBF81CE)['instructions']
    for row in registration:
        if 0xBF81D5 < int(row['rva'], 16) < 0xBF83B8 and row['operands'].split(',', 1)[0] in ('rdx', 'edx', 'dx', 'dl', 'dh'):
            raise ValueError('device class register was overwritten before method registration')
    methods = []
    for number, target in enumerate((0x403D70, 0x403DF0, 0x403F90, 0x4040F0)):
        at = 0x19A3200 + number * 24
        if image.relative.get(at) != target:
            raise ValueError('native device method table changed')
        methods.append(dict(index=number, rva=f'{target:08x}', identity=f'{struct.unpack("<I", image.read(at + 16, 4))[0]:08x}'))
    wire_blob = wire_path.read_bytes()
    wire = {row['tag']: row for row in json.loads(wire_blob)}
    authority, sensed = wire[0x80803217], wire[0x80803167]
    if authority['struct_size'] != 24 or sensed['struct_size'] != 24 or len(authority['fields']) != 9 or len(sensed['fields']) != 6:
        raise ValueError('native three-channel authority/feedback layout changed')
    for channel in range(3):
        request = authority['fields'][channel * 3:channel * 3 + 3]
        report = sensed['fields'][channel * 2:channel * 2 + 2]
        if [(row['kind'], row['raw_parameter0']) for row in request] != [(11, 0), (4, 32768), (2, 0)] or (
                [(row['kind'], row['raw_parameter0']) for row in report] != [(267, 0), (261, 0x80000000)]):
            raise ValueError('native device channel wire kinds/bias changed')
        if (request[0]['raw_parameter2'], request[1]['raw_bits_or_count_offset'],
                report[0]['raw_parameter2'], report[1]['raw_bits_or_count_offset']) != (32, 16, 32, 32) or (
                [row['offset'] for row in request] != [channel * 8, channel * 8 + 4, channel * 8 + 6] or
                [row['offset'] for row in report] != [channel * 8, channel * 8 + 4]):
            raise ValueError('native device channel wire widths/offsets changed')
    directories = [directory] if isinstance(directory, Path) else list(directory)
    tags, controllers = Tags(directories[0]), []
    for extra in directories[1:]:
        for tag, value in Tags(extra).paths.items():
            if tag in tags.paths and tags.paths[tag][0].read_bytes() != value[0].read_bytes():
                raise ValueError(f'conflicting device source revisions for {tag:08x}')
            tags.paths[tag] = value
    placements = device_placements(source, tags, world_roots)
    for controller in source['controllers']:
        if controller.get('variant') != 22 or controller.get('component_class') != '80803087':
            continue
        tag = int(controller['config_tag'], 16)
        blob = tags.get(tag, 0x80800861)
        if blob is None:
            raise ValueError(f'missing device component {tag:08x}')
        root, instance = pointer(blob, 24), pointer(blob, 16)
        if struct.unpack_from('<I', blob, root - 4)[0] != 0x8080297B or struct.unpack_from('<I', blob, instance - 4)[0] != 0x80803087:
            raise ValueError('placed device has a different definition/runtime class')
        at = pointer(blob, root + 96)
        end = blob.find(b'\0', at, min(at + 512, len(blob)))
        if end < 0:
            raise ValueError('device name has no bounded terminator')
        name = blob[at:end].decode('utf-8')
        if name != controller['name']:
            raise ValueError('scoped native device name differs from its controller')
        identity = f'{struct.unpack_from("<Q", blob, root + 104)[0]:016x}'
        matches = [value for value in placements if value['identity'] == identity]
        if len(matches) > 1:
            raise ValueError('device target identity has ambiguous source placements')
        if require_targets and not matches:
            raise ValueError(f'device {name} has no matching authored target placement')
        controllers.append(dict(controller, definition_offset=root, runtime_offset=instance,
                                device_name=name, device_name_offset=at,
                                placement_identity=identity, target_placements=matches))
    if not controllers:
        raise ValueError('source has no qualified native device controllers')
    component = index[0x8080076B]
    if (component['guid'], image.relative.get(0x191A870), image.relative.get(0x192C970)) != (
            '85c13fa6', 0x269E040, 0x269E040):
        raise ValueError('native device target component identity changed')
    return dict(version=2, build=56578, controllers=controllers, definition=definition, runtime=runtime,
                target_component=component, world_roots=[f'{tag:08x}' for tag in world_roots],
                require_targets=require_targets,
                source_hashes=tags.sources, executable_sha256=image.sha256,
                wire_sha256=hashlib.sha256(wire_blob).hexdigest(), schemas=[authority, sensed],
                functions=functions, methods=methods,
                instructions=[dict(rva=f'{at:08x}', operation=op, operands=value) for at, (op, value) in sorted(expected.items())],
                channels=[dict(channel=c, runtime_authority=0x1F8 + c * 8, runtime_feedback=0x210 + c * 8,
                               device_value=value, device_applied_revision=revision)
                          for c, value, revision in [(0, 0x2B8, 0x740), (1, 0x98, 0x730), (2, 0x530, 0x738)]],
                scope='Source names, exact placement identities and native per-channel value/applied-revision feedback. No endpoint polarity, grenade pickup/impact or door closure is inferred.')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ('source', 'image', 'wire-descriptors', 'output'):
        parser.add_argument('--' + name, type=Path, required=True)
    parser.add_argument('--tags', type=Path, action='append', required=True)
    parser.add_argument('--world-root', type=lambda text: int(text, 16), action='append', default=[])
    parser.add_argument('--require-targets', action='store_true')
    args = parser.parse_args()
    write_json(args.output, export(read_json(args.source), args.tags, args.image,
                                  args.wire_descriptors, args.world_root, args.require_targets))


if __name__ == '__main__':
    main()
