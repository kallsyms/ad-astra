#!/usr/bin/env python3
"""Export structural 1.24 selected-character schema metadata, never player values."""
import argparse
import json
from pathlib import Path
from decode_bap_schema_bits import ElfImageClient, read_fields, schema_root_layout, array_wrapper_for_schema


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--elf', type=Path, required=True)
    p.add_argument('--root', type=lambda x: int(x, 0), action='append', help='Additional schema root to export')
    p.add_argument('--output', type=Path, default=Path('internal/bapwire/schema.json'))
    args = p.parse_args()
    client = ElfImageClient(args.elf, 0x10000)
    schemas, todo = {}, [0x80801714, 0x808018c7, 0x808017fd,
                        0x80800357, 0x808005d9, 0x80800830, 0x80802c30,
                        0x80801732, 0x8080228d, 0x808005c3, 0x808009ed, 0x80800b8f,
                        0x80800c56, 0x8080071e, 0x80800556, 0x808008d0, 0x80800540,
                        0x8080048a, 0x80803167, 0x80802b18] + (args.root or [])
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
