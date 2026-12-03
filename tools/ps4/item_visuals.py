#!/usr/bin/env python3
"""Qualify selected native equipment patterns and arrangements by public identity.

Inputs are extracted installed item definitions, their native index, the public
item catalog and executable type metadata. Only exact independent joins enter
the output; matching an inventory ordinal alone does not qualify a visual.
"""

import argparse
import gzip
import hashlib
import json
from pathlib import Path
import sqlite3
import struct

from activity_index import array
from item_index import read_index
from roi_strike_collectible_layout import native_fields_for_schema, native_type_index


CLASS_HASHES = {-1: 0, 0: 3655393761, 1: 671679327, 2: 2271682572}
BUILD_56578_IMAGES = {
    '8f0009a268f5ebd13ae38bac0dd752a95df737574af720e01ac97570d535b660',
    '672f03411c0503dfbcda804cbb9fb27cdd9a8d73a8bcb71bf0c4f688073b0833',
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def qualify(data, public, native_index):
    if struct.unpack_from('<Q', data)[0] != len(data):
        raise ValueError('native item extent differs')
    if struct.unpack_from('<I', data, 0x78)[0] != public['itemHash']:
        raise ValueError('native item public identity differs')
    displacement = struct.unpack_from('<q', data, 0x60)[0]
    equipping = 0x60 + displacement
    if not displacement or equipping < 0 or equipping + 104 > len(data):
        raise ValueError('native equipping block missing or outside item')
    if struct.unpack_from('<I', data, equipping - 4)[0] != 0x80801020:
        raise ValueError('native equipping class differs')
    pattern, reserved = struct.unpack_from('<hH', data, equipping + 0x60)
    arrangements = []
    arrangement_rows = () if struct.unpack_from('<Qq', data, equipping) == (0, 0) else array(data, equipping, 0x8080101A, 4)
    for at in arrangement_rows:
        class_type, padding, index = struct.unpack_from('<bBh', data, at)
        if class_type not in CLASS_HASHES or padding or index < -1:
            raise ValueError('unsupported native arrangement row')
        arrangements.append(dict(classHash=CLASS_HASHES[class_type], gearArtArrangementIndex=index))
    visual = public['visualDefinition']
    if reserved or pattern < -1 or pattern != visual['weaponSandboxPatternIndex']:
        raise ValueError('native weapon pattern differs from independent public definition')
    if arrangements != visual['arrangements']:
        raise ValueError('native arrangements differ from independent public definition')
    return dict(public_hash=public['itemHash'], native_index=native_index,
                name=public['itemName'], pattern=pattern, arrangements=arrangements,
                equipping_offset=equipping, pattern_offset=equipping + 0x60,
                definition_sha256=sha(data))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--index', required=True, type=Path)
    parser.add_argument('--tags', required=True, type=Path)
    public_input = parser.add_mutually_exclusive_group(required=True)
    public_input.add_argument('--public-catalog', type=Path)
    public_input.add_argument('--world', type=Path, help='unpacked independent public world SQLite')
    parser.add_argument('--image', required=True, type=Path)
    parser.add_argument('--wire-descriptors', required=True, type=Path)
    parser.add_argument('--item-hash', type=int, action='append', required=True)
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    index_data = args.index.read_bytes()
    if args.public_catalog:
        public_data = args.public_catalog.read_bytes()
        catalog = {row['itemHash']: row for row in json.loads(gzip.decompress(public_data))['items']}
        public_provenance = dict(kind='server_public_catalog', sha256=sha(public_data))
    else:
        with args.world.open('rb') as stream:
            digest = hashlib.file_digest(stream, 'sha256').hexdigest()
        catalog = {}
        with sqlite3.connect(args.world.resolve().as_uri() + '?mode=ro', uri=True) as database:
            for (encoded,) in database.execute('SELECT json FROM DestinyInventoryItemDefinition'):
                row = json.loads(encoded)
                row['visualDefinition'] = row.get('equippingBlock', {})
                catalog[row['itemHash']] = row
        public_provenance = dict(kind='public_world_sqlite', sha256=digest)
    native = {h: (i, tag) for i, h, tag in read_index(index_data)}
    image = args.image.read_bytes()
    if sha(image) not in BUILD_56578_IMAGES:
        raise ValueError('unsupported executable; expected supplied build56578 or its normalized section header')
    types = native_type_index(image)
    item_descriptor, _, item_fields = native_fields_for_schema(image, 0x80801806, types)
    equip_descriptor, _, equip_fields = native_fields_for_schema(image, 0x80801020, types)
    if item_fields[11]['offset'] != 0x60 or item_fields[11]['kind'] != 3 or types[0x80801020]['size'] != 104:
        raise ValueError('native item/equipping type layout differs')
    wire_data = args.wire_descriptors.read_bytes()
    wire = {row['tag']: row for row in json.loads(wire_data)}
    equipment = wire[0x8080183C]
    fields = equipment['fields']
    if len(fields) != 7 or any(
            not fields[n]['present'] or fields[n]['kind'] != kind or
            fields[n]['raw_bits_or_count_offset'] != width or fields[n]['raw_parameter0'] != bias
            for n, kind, width, bias in [(0, 262, 64, 0), (1, 260, 16, 32768),
                                        (2, 260, 16, 32768), (3, 260, 16, 32768)]):
        raise ValueError('native equipment wire layout differs')
    rows = []
    for public_hash in sorted(set(args.item_hash)):
        ordinal, tag = native[public_hash]
        paths = list(args.tags.glob(f'{tag:08x}_ref-80801806_*.bin'))
        if len(paths) != 1:
            raise ValueError(f'missing or ambiguous native item {tag:08x}')
        row = qualify(paths[0].read_bytes(), catalog[public_hash], ordinal)
        row['definition_tag'] = f'{tag:08x}'
        rows.append(row)
    result = dict(version=1, build=56578,
                  scope='individually qualified installed equipment; no other item, talent, dye or stat index reuse',
                  inputs=dict(image_sha256=sha(image), item_index_sha256=sha(index_data),
                              public_source=public_provenance, wire_descriptors_sha256=sha(wire_data)),
                  source_layout=dict(item_descriptor=item_descriptor, equipping_descriptor=equip_descriptor,
                                     equipping_fields=equip_fields, equipment_wire=equipment), items=rows)
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(f'qualified {len(rows)} installed equipment definitions')


if __name__ == '__main__':
    main()
