#!/usr/bin/env python3
"""Export selected56578 creation-level/quality primary-stat computations.

The installed curve consumer is independent of the public drop-recipe bounds.
This does not implement infusion transactions or active talent stat arithmetic.
"""

import argparse
import gzip
import hashlib
import json
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_strike_contract import Tags, pointer, rows, u32
from roi_strike_collectible_layout import native_fields_for_schema, native_type_index


def export(tags, image, item_source):
    types = native_type_index(image.blob)
    _, _, fields = native_fields_for_schema(image.blob, 0x8080173D, types)
    if [(row['offset'], row['kind']) for row in fields] != [(8, 3), (24, 3), (40, 3)]:
        raise ValueError('native computed-stat curve layout changed')
    root = tags.get(0x80A58001, 0x80801750)
    if u32(root, 0x448) != 0x80A5E244:
        raise ValueError('installed primary-stat global reference changed')
    definitions = tags.get(0x80A5E244, 0x808017EC)
    entries = list(rows(definitions, 8, 0x80801870, 16))
    if len(entries) != 36:
        raise ValueError('native stat definition count changed')
    curves = {}
    for index, public_hash in ((1, 3897883278), (11, 368428387)):
        entry = entries[index]
        if (u32(definitions, entry), u32(definitions, entry + 4)) != (public_hash, 2):
            raise ValueError('native primary-stat identity or kind changed')
        target = pointer(definitions, entry + 8)
        if target is None or u32(definitions, target - 4) != 0x8080173D:
            raise ValueError('primary stat has no installed computation')
        level = [list(struct.unpack_from('<ii', definitions, at))
                 for at in rows(definitions, target, 0x808046EA, 8)]
        quality = [list(struct.unpack_from('<if', definitions, at))
                   for at in rows(definitions, target + 16, 0x80804731, 8)]
        if level != [[0, 3], [1, 5], [20, 100], [40, 200], [45, 250], [50, 300], [60, 400], [70, 500], [80, 600]] or quality != [[-100, -10.0], [250, 25.0]]:
            raise ValueError('qualified primary-stat curves changed')
        if struct.unpack_from('<Qq', definitions, target + 32) != (0, 0):
            raise ValueError('primary stat gained a weighted category expression')
        curves[str(index)] = dict(public_hash=public_hash, offset=target, level=level, quality=quality)

    items = []
    for source in item_source['items']:
        tag = int(source['native_definition_tag'], 16)
        blob = tags.get(tag, 0x80801806)
        if hashlib.sha256(blob).hexdigest() != source['native_definition_sha256'] or u32(blob, 0x78) != source['public_hash']:
            raise ValueError('independent native item identity changed')
        collection = pointer(blob, 0x50)
        if collection is None or u32(blob, collection - 4) != 0x8080178B:
            raise ValueError('selected item lacks its native stat collection')
        index = 11 if source['primary_stat_hash'] == 368428387 else 1
        if source['primary_stat_hash'] != curves[str(index)]['public_hash']:
            raise ValueError('selected item primary stat is unqualified')
        matched = [at for at in rows(blob, collection, 0x8080190C, 8) if blob[at] == index]
        if len(matched) != 1 or u32(blob, matched[0]) != index or struct.unpack_from('<i', blob, matched[0] + 4)[0] != 0:
            raise ValueError('selected primary stat is not the qualified zero-base computation')
        items.append(dict(public_hash=source['public_hash'], native_index=source['native_index'],
                          definition_tag=source['native_definition_tag'], stat_index=index,
                          collection_offset=collection, raw_pair_offset=matched[0], raw_base=0))

    expected = {
        0x25F13D: ('mov', 'eax, dword ptr [rax + 0x448]'),
        0x25B70F: ('shl', 'rdx, 4'),
        0x26F87A: ('cmp', 'byte ptr [rcx + r14*8 + 0x10], dl'),
        0x26F881: ('mov', 'r9d, dword ptr [rcx + r14*8 + 0x14]'),
        0x26F89F: ('call', '0x281a20'),
        0x281A7F: ('call', 'qword ptr [rcx + 0x4c8]'),
        0x281A9D: ('lea', 'rdi, [rbx + r12 + 0x10]'),
        0x281AA5: ('movsx', 'ecx, word ptr [r13 + 0x20]'),
        0x281AB0: ('call', '0x1017530'),
        0x281ABC: ('mov', 'eax, dword ptr [r13 + rax*4 + 0x18]'),
        0x281AC5: ('vaddss', 'xmm0, xmm0, xmm1'),
        0x281ACF: ('call', '0x1017640'),
        0x281A48: ('vcvttss2si', 'r12d, xmm0'),
        0x101760F: ('call', '0x915e0'),
        0x101771F: ('call', '0x915e0'),
    }
    functions, actual = {}, {}
    for at in expected:
        function = image.function(at)
        functions[function['start']] = function
        actual.update({int(row['rva'], 16): (row['operation'], row['operands'])
                       for row in function['instructions']})
    if any(actual.get(at) != value for at, value in expected.items()):
        raise ValueError('native creation/quality or interpolation consumer changed')
    if struct.unpack('<f', image.read(0x26F897 + 8 + 0x13B1DB5, 4))[0] != 1.0:
        raise ValueError('ordinary primary-stat scale is no longer one')
    runtime = dict(build=56578, curves=curves, items=items,
                   limits=dict(item_level=50, quality_min=0, quality_max=100,
                               selector=0, quality_delta=0, scale=1, primary_maximum=400))
    proof = dict(version=1, executable_sha256=image.sha256, source_hashes=tags.sources,
                 independent_item_source_sha256=hashlib.sha256(json.dumps(item_source, sort_keys=True).encode()).hexdigest(),
                 runtime=runtime, functions=functions,
                 computation='raw zero base: quality curve(owned quality + qualityDelta), add selected creation level, level curve, scale, truncate toward zero',
                 scope='The individually joined native definitions and base50/quality0..100, selector0, zero talent qualityDelta, unit scale only. Drop-recipe maxima are not infusion ceilings.',
                 limits='No active talent quality adjustment, infusion cost/action, reward roll or arbitrary native item is implemented. Stored Power alone is never a computation witness.')
    return proof, runtime


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tags', required=True, type=Path)
    parser.add_argument('--image', required=True, type=Path)
    parser.add_argument('--item-source', required=True, type=Path, action='append')
    parser.add_argument('--output', required=True, type=Path)
    parser.add_argument('--runtime-output', required=True, type=Path)
    args = parser.parse_args()
    item_sources = [json.loads(path.read_text()) for path in args.item_source]
    item_source = item_sources[0]
    if len(item_sources) > 1:
        items = [item for source in item_sources for item in source['items']]
        if len({item['public_hash'] for item in items}) != len(items):
            raise ValueError('duplicate independently joined native item')
        item_source = dict(items=items)
    proof, runtime = export(Tags(args.tags), Image(args.image), item_source)
    args.output.write_bytes(gzip.compress(json.dumps(proof, separators=(',', ':')).encode(), mtime=0))
    args.runtime_output.write_text(json.dumps(runtime, indent=2) + '\n')
    print(f'qualified {len(runtime["items"])} native primary-stat definitions')


if __name__ == '__main__':
    main()
