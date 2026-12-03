#!/usr/bin/env python3
"""Qualify build 56578 F1 consumed-quota feedback without changing the game."""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_strike_collectible_layout import native_type_index
from roi_strike_contract import write_json


METHODS = (
    (0x102890, 0x67774671), (0x1029F0, 0x3088896A),
    (0x102B30, 0x3088896A), (0x102B60, 0x3088896A),
    (0x103630, 0xE00D3057), (0x104990, 0x4D7DDECB),
    (0x104F00, 0x3088896A), (0x105230, 0x12D35EAD),
)


def binding_contract(image_path):
    image = Image(image_path)
    expected = {
        0x1D6F6F: ('mov', 'dword ptr [rsp], 0x400'),
        0x1D6F79: ('mov', 'ecx, 0x38'),
        0x1D7A4E: ('lea', 'r15, [rbx + r12 + 0x20]'),
        0x1D7A58: ('call', '0x1d1410'),
        0x1D7A9A: ('mov', 'eax, dword ptr [r12 + rbx + 0x20]'),
        0x1D7ABE: ('mov', 'rbx, qword ptr [r12 + rbx + 0x28]'),
        0x1D7AE6: ('mov', 'dword ptr [rbx + rsi + 0x20], r13d'),
        0x108CB5: ('and', 'eax, dword ptr [rdi + 0x20]'),
        0x108CBF: ('imul', 'eax, dword ptr [rcx + 0x90]'),
        0x108CC6: ('mov', 'rcx, qword ptr [rcx + 0x88]'),
        0x108CCD: ('mov', 'eax, dword ptr [rax + rcx + 0x20]'),
        0x71F60: ('mov', 'eax, dword ptr [rdi + 4]'),
        0x71FCC: ('cmp', 'ecx, dword ptr [rdi]'),
        0x71FCE: ('je', '0x71fd5'),
        0x13924F: ('mov', 'eax, dword ptr [rdi + rax + 0x3c]'),
        0x1390CA: ('and', 'eax, dword ptr [rdi + rcx + 0x40]'),
        0x1390EC: ('mov', 'eax, dword ptr [rcx + 0xa68]'),
        0x15196D: ('lea', 'rax, [rip + 0x25408ac]'),
        0x151974: ('imul', 'edi, dword ptr [rax + 0x10]'),
        0x32DDB0: ('mov', 'dword ptr [r13 + r12 + 0xc], ebx'),
    }
    functions, instructions = {}, {}
    for at in expected:
        function = image.function(at)
        functions[function['start']] = {key: value for key, value in function.items()
                                         if key != 'instructions'}
        instructions.update({int(row['rva'], 16): (row['operation'], row['operands'])
                             for row in function['instructions']})
    if any(instructions.get(at) != value for at, value in expected.items()):
        raise ValueError('native squad runtime/member binding consumer changed')
    return dict(
        version=1, build=56578, executable_sha256=image.sha256,
        address_space='Module RVAs; add the independently fingerprinted guest image base before reading.',
        ordinary_guest_image_base=0x400000,
        runtime_allocation=dict(manager_rva=0x25D9B50, array_offset=0x80, capacity=1024,
                                record_stride=56, runtime_reference_offset=0x20,
                                runtime_self_handle_offset=0x20),
        member_reference=dict(serial_offset=0, handle_offset=4, validation_rva=0x71F60,
                              physical_entity_handle_offset=0x3C,
                              template_component_handle_offset=0x40,
                              template_ordinal_offset=0xA68),
        physical_entity=dict(pool_rva=0x2692220, record_stride=0xF0,
                             self_handle_offset=0xC, position_offset=0xE0),
        functions=functions,
        instructions=[dict(rva=f'{at:08x}', operation=op, operands=operands)
                      for at, (op, operands) in sorted(expected.items())],
        limits=[
            'Default asset runtime headers do not prove a live allocation.',
            'Resolve the occupied allocation record runtime reference and verify its exact source header and binding.',
            'A physical entity handle indexes the object pool directly; it is not a component accessor handle.',
            'Member+0x40 is consumed as a component handle, not a weak-reference pair or source definition address.',
            'This exports static bindings only, and does not read or change process memory.',
        ])


def qualify_wire(rows):
    wire = {row['tag']: row for row in rows}
    sensed, authority = wire[0x80800357], wire[0x8080071E]
    consumed, values = wire[0x80804252], wire[0x808042DA]
    if (sensed['struct_size'], authority['struct_size']) != (160, 124):
        raise ValueError('native squad sensor/authority size changed')
    if [(row['index'], row['offset'], row['kind'], row['child_tag'])
            for row in sensed['fields'] if row['index'] == 10] != [(10, 28, 257, 0x80804252)]:
        raise ValueError('native squad consumed child changed')
    if [(row['offset'], row['kind'], row['child_tag']) for row in consumed['fields']] != [
            (0, 5, 0xFFFFFFFF), (4, 1, 0x808042DA)]:
        raise ValueError('native squad consumed count/vector layout changed')
    if (consumed['fields'][0]['raw_bits_or_count_offset'], values['array_capacity'],
            values['array_strides'][:2]) != (4, 8, [4, 4]):
        raise ValueError('native squad consumed count/element width changed')
    generation = authority['fields'][5]
    if (generation['offset'], generation['kind'], generation['raw_bits_or_count_offset']) != (68, 261, 31):
        raise ValueError('native squad authority generation changed')
    return [sensed, authority, consumed, values]


def export(image_path, wire_path):
    image = Image(image_path)
    runtime = native_type_index(image.blob)[0x808007BC]
    if (runtime['guid'], runtime['parent'], runtime['size']) != ('9cd9fcad', '80800404', 1120):
        raise ValueError('native squad runtime identity changed')
    if image.relative.get(0x192D9F0) != 0x2699760 or image.relative.get(0x191A2D8) != 0x2699760:
        raise ValueError('native squad registration/GOT changed')
    methods = []
    for ordinal, (target, identity) in enumerate(METHODS):
        at = 0x1916730 + ordinal * 24
        if image.relative.get(at) != target or struct.unpack('<I', image.read(at + 16, 4))[0] != identity:
            raise ValueError('native squad method table changed')
        methods.append(dict(ordinal=ordinal, entry=f'{at:08x}', target=f'{target:08x}',
                            identity=f'{identity:08x}'))
    expected = {
        0x3559CE: ('lea', 'rax, [rip + 0x15c4903]'),
        0x3559D5: ('mov', 'r15, qword ptr [rax]'),
        0x355BB7: ('mov', 'eax, dword ptr [r15]'),
        0x355BC0: ('lea', 'rax, [rip + 0x15c0b69]'),
        0x355BD8: ('mov', 'dword ptr [rip + 0x233e6ee], 8'),
        0x10526C: ('lea', 'r15, [rbx + 0x1ac]'),
        0x105240: ('call', '0x105330'),
        0x105245: ('mov', 'dword ptr [rbx + 0x1b8], eax'),
        0x1053A9: ('call', '0x138190'),
        0x13820A: ('cmp', 'eax, dword ptr [r10 + r8 + 0x14c]'),
        0x102D10: ('movsx', 'esi, word ptr [r15 + rcx*2 + 0x430]'),
        0x102D19: ('sub', 'esi, dword ptr [r15 + rcx*4 + 0x1cc]'),
        0x102D26: ('sub', 'esi, edi'),
        0x102D28: ('cmovs', 'esi, edx'),
        0x10308D: ('inc', 'dword ptr [r15 + rsi*4 + 0x1cc]'),
        0x104193: ('inc', 'dword ptr [rdi + rax*4 + 0x1cc]'),
        0x10413D: ('mov', 'ecx, dword ptr [r15 + rax*4 + 0x1cc]'),
        0x104161: ('mov', 'dword ptr [r15 + rax*4 + 0x1cc], ecx'),
        0x10542F: ('jne', '0x105420'),
        0x105434: ('call', '0x1390b0'),
        0x10543C: ('inc', 'dword ptr [r15 + rax*4 + 0x1cc]'),
        0x1390EC: ('mov', 'eax, dword ptr [rcx + 0xa68]'),
        0x17ABD3: ('cmp', 'eax, -1'),
        0x17ABD8: ('cmp', 'dword ptr [rcx + rdx + 0x50], -1'),
        0x17ABDD: ('jne', '0x17ac30'),
        0x17AC2B: ('call', '0x1053f0'),
        0x1380CD: ('test', 'byte ptr [rbx], 0x20'),
        0x138144: ('cmp', 'dword ptr [rbx + 0x28], -1'),
        0x13814D: ('call', '0x17abb0'),
        0x13815D: ('mov', 'word ptr [rbx], ax'),
        0x4276F6: ('call', '0x1380c0'),
        0x103BA5: ('mov', 'eax, dword ptr [r15 + 0x44]'),
        0x103BA9: ('cmp', 'eax, dword ptr [rbx + 0x1ac]'),
        0x103BAF: ('je', '0x103d5d'),
        0x103C8F: ('call', '0x1c39e0'),
        0x1C3A80: ('mov', 'dword ptr [r12 + 0x1c], r14d'),
        0x1C3A8A: ('add', 'r12, 0x20'),
        0x1C3A9C: ('xor', 'esi, esi'),
        0x1C3A9E: ('call', '0x12aa980'),
        0x17829A: ('mov', 'byte ptr [rax + 4], 1'),
        0x1782CE: ('mov', 'byte ptr [rcx + 4], 2'),
        0x103080: ('cmp', 'byte ptr [rbp + rcx*8 - 0xf70], 0'),
        0x103088: ('jne', '0x103095'),
    }
    functions = {}
    instructions = {}
    for at in expected:
        function = image.function(at)
        functions[function['start']] = {key: value for key, value in function.items()
                                         if key != 'instructions'}
        instructions.update({int(row['rva'], 16): (row['operation'], row['operands'])
                             for row in function['instructions']})
    if any(instructions.get(at) != value for at, value in expected.items()):
        raise ValueError('native squad getter/quota/lifecycle consumer changed')
    wire_blob = wire_path.read_bytes()
    schemas = qualify_wire(json.loads(wire_blob))
    return dict(
        version=1, build=56578, executable_sha256=image.sha256,
        wire_sha256=hashlib.sha256(wire_blob).hexdigest(), runtime=runtime,
        registration=dict(registry='0192d9f0', handle='02699760', got='0191a2d8',
                          methods='01916730', count=8), methods=methods, schemas=schemas,
        functions=functions,
        instructions=[dict(rva=f'{at:08x}', operation=op, operands=operands)
                      for at, (op, operands) in sorted(expected.items())],
        feedback=dict(root_offset=0x1AC, count_offset=0x1C8,
                      consumed_offset=0x1CC, template_count=8, stride=4),
        observed_logic=[
            'GetSense returns runtime+0x1ac; field10 is its count and per-template consumed vector.',
            'Demand is max(desired[i]-consumed[i]-current members with +0x50 == -1,0).',
            'The exact member removal callback resolves its template ordinal and increments consumed[i].',
            'Removal calls that callback only when member+0x28 is present and member+0x50 is -1.',
            'The removal entry is guarded by member flag0x20 and sets that flag after notification.',
            'Allocation result0 also consumes a template; created result2 stores the member reference.',
            'Generation changes reset the sensor and zero its consumed vector; identical generations do not.',
            'Field3 sums a per-member reference-selector equality predicate, not a health getter.',
        ],
        limits=[
            'This is a static consumer contract, not a native kill, corpse-retirement or encounter pass.',
            'A C12 kill alone does not prove this removal callback ran for an allocated source member.',
            'No quota, generation, source association, completion or gameplay state is modified.',
        ])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ('image', 'wire-descriptors', 'output'):
        parser.add_argument('--' + name, type=Path, required=True)
    parser.add_argument('--binding-output', type=Path)
    args = parser.parse_args()
    write_json(args.output, export(args.image, args.wire_descriptors))
    if args.binding_output is not None:
        write_json(args.binding_output, binding_contract(args.image))


if __name__ == '__main__':
    main()
