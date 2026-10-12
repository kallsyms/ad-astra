#!/usr/bin/env python3
"""Export structural 1.24 selected-character schema metadata, never player values."""
import argparse
import json
from pathlib import Path
from decode_bap_schema_bits import ElfImageClient, read_fields, schema_root_layout, array_wrapper_for_schema


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--elf', type=Path, required=True)
    p.add_argument('--roots', type=Path, default=Path(__file__).with_name('selected_schema_roots.json'),
                   help='Maintained schema root manifest; all nested descriptors are included')
    p.add_argument('--root', type=lambda x: int(x, 0), action='append', help='Additional schema root to export')
    p.add_argument('--output', type=Path, default=Path('internal/bapwire/schema.json'))
    args = p.parse_args()
    client = ElfImageClient(args.elf, 0x10000)
    roots = json.loads(args.roots.read_text())
    if not isinstance(roots, list) or not roots or len(roots) != len(set(roots)):
        raise ValueError('schema root manifest must be a nonempty list of distinct handles')
    schemas, todo = {}, [int(handle, 16) for handle in roots] + (args.root or [])
    while todo:
        handle = todo.pop()
        if str(handle) in schemas:
            continue
        _, root = client.schema_root_for_handle(handle)
        fields = read_fields(client, root)
        array = array_wrapper_for_schema(client, root, schema_root_layout(client, root), fields)
        data = {'fields': []}
        if array:
            data['capacity'] = array.capacity
        for f in fields:
            width = 1 if f.type_id == 2 else (f.aux1 or 32) if f.type_id == 11 else f.bit_width
            if f.type_id == 35 and f.bit_width == 0:
                width = 64
            if f.type_id not in (1, 34, 41) and not 0 < width <= 64:
                raise ValueError(f'unsupported schema scalar: {f}')
            entry = {'presence': f.has_presence}
            if f.type_id in (34, 41):
                entry['dynamic'] = True
            elif f.type_id == 1:
                entry['nested'] = f.nested_handle
                todo.append(f.nested_handle)
            else:
                entry['width'] = width
            if f.aux0 == 0x01000000:
                entry['counted'] = True
            data['fields'].append(entry)
        schemas[str(handle)] = data
    args.output.write_text(json.dumps(schemas, sort_keys=True, separators=(',', ':')) + '\n')


if __name__ == '__main__':
    main()
