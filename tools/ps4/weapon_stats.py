#!/usr/bin/env python3
"""Qualify selected native weapon vectors, their stat order and actual consumer.

Raw package stat inputs are not public display bars or magazine counts. Attack
is computed separately from a qualified owned creation state before publication.
"""

import argparse
import gzip
import hashlib
import json
from pathlib import Path
import struct

from item_index import read_index
from orbis_ownership_contract import Image
from roi_strike_contract import pointer, rows


def sha(blob):
    return hashlib.sha256(blob).hexdigest()


def stat_order(blob, native):
    endian, size, stride, start = ('<', 8, 16, 0x30) if native else ('>', 4, 12, 0x20)
    if struct.unpack_from(endian + ('Q' if native else 'I'), blob)[0] != len(blob):
        raise ValueError('stat registry extent differs')
    count = struct.unpack_from(endian + ('Q' if native else 'I'), blob, size)[0]
    marker = start - (8 if native else 12)
    if count != 36 or struct.unpack_from(endian + 'I', blob, marker)[0] != 0x80801870:
        raise ValueError('stat registry array differs')
    result = []
    for index in range(count):
        at = start + index * stride
        public = struct.unpack_from(endian + 'I', blob, at)[0]
        kind = blob[at + 4]
        if kind > 2 or blob[at + 5:at + 8] != bytes(3):
            raise ValueError('stat aggregation metadata differs')
        result.append(dict(index=index, public_hash=public, aggregation=kind))
    if len({row['public_hash'] for row in result}) != count:
        raise ValueError('duplicate public stat identity')
    return result


def item_stats(blob, public):
    if struct.unpack_from('<Q', blob)[0] != len(blob) or struct.unpack_from('<I', blob, 0x78)[0] != public:
        raise ValueError('native item identity/extent differs')
    at = pointer(blob, 0x50)
    if at is None or struct.unpack_from('<I', blob, at - 4)[0] != 0x8080178B:
        raise ValueError('native item has no qualified stat collection')
    result = []
    for field in rows(blob, at, 0x8080190C, 8):
        index, value = struct.unpack_from('<b3xi', blob, field)
        if not 0 <= index < 36 or blob[field + 1:field + 4] != bytes(3) or value < 0:
            raise ValueError('native raw weapon stat is invalid')
        result.append(dict(index=index, value=value))
    if len(result) > 16 or len({row['index'] for row in result}) != len(result):
        raise ValueError('native weapon vector exceeds wire capacity or duplicates a stat')
    return at, sorted(result, key=lambda row: row['index'])


def export(args):
    index_blob = args.index.read_bytes()
    indices = {public: (index, tag) for index, public, tag in read_index(index_blob)}
    native_blob, legacy_blob = args.stat_order.read_bytes(), args.legacy_stat_order.read_bytes()
    native_order, legacy_order = stat_order(native_blob, True), stat_order(legacy_blob, False)
    if native_order != legacy_order or native_order[11]['public_hash'] != 368428387:
        raise ValueError('native stat identities/order differ from the independent legacy source')
    legacy_weapon_blob = args.legacy_weapons.read_bytes()
    legacy_weapons = json.loads(gzip.decompress(legacy_weapon_blob))['weapons']
    legacy_by_kind = {row['rawKind']: row for row in legacy_weapons}
    root_path = next(args.tags.glob('80a58001_ref-80801750_*.bin'))
    config_path = next(args.tags.glob('80a5ffb4_ref-80801950_*.bin'))
    root_blob, config_blob = root_path.read_bytes(), config_path.read_bytes()
    if struct.unpack_from('<I', root_blob, 0x448)[0] != 0x80A5E244 or struct.unpack_from('<I', root_blob, 0xA8)[0] != 0x80A5FFB4:
        raise ValueError('native client root stat registry/config references differ')
    if config_blob[0x154] != 11:
        raise ValueError('native weapon materializer selects a different stat')
    image = Image(args.image)
    wire_blob = args.wire_descriptors.read_bytes()
    wire = {row['tag']: row for row in json.loads(wire_blob)}
    build = wire[0x80801855]
    if len(build['fields']) != 16:
        raise ValueError('native visible build field count differs')
    for number, offset in [(13, 2184), (14, 2312), (15, 2440)]:
        field = build['fields'][number]
        if (field['offset'], field['kind'], field['child_tag']) != (offset, 257, 0x80804703):
            raise ValueError('native equipped weapon field differs')
    vector, entry = wire[0x80804703], wire[0x808017E3]
    if vector['array_capacity'] != 16 or vector['array_strides'][:2] != [8, 8] or entry['struct_size'] != 8:
        raise ValueError('native equipped weapon vector shape differs')
    for field, kind, width, bias in [(0, 259, 8, 128), (1, 261, 32, 0x80000000)]:
        row = entry['fields'][field]
        if (row['kind'], row['raw_bits_or_count_offset'], row['raw_parameter0']) != (kind, width, bias):
            raise ValueError('native weapon stat wire bias differs')
    expected = {
        0x25D19A: ('mov', 'eax, dword ptr [rax + 0xa8]'),
        0x25D1E6: ('lea', 'rax, [rdx + 8]'),
        0x25F13D: ('mov', 'eax, dword ptr [rax + 0x448]'),
        0x25B6EB: ('call', 'qword ptr [rax + 0x240]'),
        0x25B70F: ('shl', 'rdx, 4'),
        0x28A310: ('movsx', 'rcx, byte ptr [rbx + rax*8]'),
        0x28A31B: ('mov', 'edx, dword ptr [rbx + rax*8 + 4]'),
        0x28A31F: ('mov', 'dword ptr [r14 + rcx*4], edx'),
        0x28A326: ('cmp', 'eax, 0x10'),
        0x282229: ('call', 'qword ptr [rcx + 0x4c8]'),
        0x28224F: ('call', '0x1017750'),
        0x910DA7: ('call', '0x28a2f0'),
        0x910DF4: ('movzx', 'esi, byte ptr [rax + 0x14c]'),
        0x910DFF: ('mov', 'edi, dword ptr [rbp + rax*4 - 0x130]'),
        0x910E06: ('call', '0x282210'),
        0x910E12: ('vmovss', 'dword ptr [r15 + 0x318], xmm0'),
        0x9124D4: ('lea', 'rax, [r14 + rbx + 0xc58]'),
        0x9124EB: ('lea', 'r8, [r14 + rbx + 0x14e0]'),
        0x91252C: ('lea', 'r8, [r14 + rbx + 0x1560]'),
        0x91256D: ('lea', 'r8, [r14 + rbx + 0x15e0]'),
    }
    functions, instructions = {}, {}
    for at in expected:
        function = image.function(at)
        functions[function['start']] = {key: value for key, value in function.items() if key != 'instructions'}
        instructions.update({int(row['rva'], 16): (row['operation'], row['operands']) for row in function['instructions']})
    if any(instructions.get(at) != value for at, value in expected.items()):
        raise ValueError('native weapon vector materialization/Attack consumer differs')
    items = []
    for public, kind in args.item:
        index, tag = indices[public]
        paths = list(args.tags.glob(f'{tag:08x}_ref-80801806_*.bin'))
        if len(paths) != 1:
            raise ValueError(f'missing unique native item {tag:08x}')
        blob = paths[0].read_bytes()
        collection, stats = item_stats(blob, public)
        legacy = legacy_by_kind[kind]
        if stats != legacy['stats']:
            raise ValueError('native raw pairs differ from the coherent retained legacy weapon fixture')
        items.append(dict(public_hash=public, native_index=index, canonical_kind=kind,
                          definition_tag=f'{tag:08x}', definition_sha256=sha(blob),
                          stat_collection_offset=collection, stats=stats,
                          independent_legacy_definition_sha256=legacy['sha256']))
    return dict(version=1, build=56578, attack_index=11, light_index=0, stat_count=36,
                wire_capacity=16, items=items, stat_order=native_order,
                inputs=dict(native_index_sha256=sha(index_blob), native_stat_order_sha256=sha(native_blob),
                            client_root_sha256=sha(root_blob), weapon_config_sha256=sha(config_blob),
                            legacy_stat_order_sha256=sha(legacy_blob), legacy_weapon_fixture_sha256=sha(legacy_weapon_blob),
                            wire_sha256=sha(wire_blob), executable_sha256=image.sha256),
                native_consumer=dict(attack_selector=dict(tag='80a5ffb4', offset=0x154, value=11),
                                     functions=functions, instructions=[dict(rva=f'{at:08x}', operation=op, operands=arg)
                                                                       for at, (op, arg) in sorted(expected.items())]),
                scope='Source raw base vectors for individually joined equipped weapons. Attack must be separately computed from qualified owned creation state; no display-bar inversion or unqualified gear talent bonus.')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ['tags', 'index', 'stat-order', 'legacy-stat-order', 'legacy-weapons', 'image', 'wire-descriptors', 'output']:
        parser.add_argument('--' + name, type=Path, required=True)
    parser.add_argument('--item', nargs=2, type=lambda value: int(value, 0), action='append', required=True,
                        metavar=('PUBLIC_HASH', 'CANONICAL_KIND'))
    args = parser.parse_args()
    result = export(args)
    args.output.write_text(json.dumps(result, indent=2) + '\n')


if __name__ == '__main__':
    main()
