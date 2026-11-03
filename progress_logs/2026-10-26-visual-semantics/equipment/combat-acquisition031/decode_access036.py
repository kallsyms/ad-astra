#!/usr/bin/env python3
"""Fully consume the typed, single-history-slot Patrol access preparation."""
import hashlib
import importlib.util
import json
from pathlib import Path


BASE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location(
    'native_codec031_access', BASE.parent / 'character-level024/decode_native002.py')
codec = importlib.util.module_from_spec(spec)
spec.loader.exec_module(codec)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def main():
    source = BASE / 'access033.json'
    data = json.loads(source.read_text())
    elf = codec.REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = codec.NativeSchemaReader(codec.ElfImageClient(elf, 0x10000))
    phases = {}
    for phase in ('before', 'after'):
        records = {}
        for parent in codec.parse_bap7b_payload(
                {'id': 123}, bytes.fromhex(data[phase + '_wire_hex'])):
            for child in parent.children:
                key = (parent.parent_type, parent.parent_key, child.token, child.key)
                assert key not in records and child.payload
                schema = {0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732}.get(child.token)
                if schema is None:
                    schema = native.client.schema_handle_for_token(child.token)[0]
                bits = codec.Reader(child.payload)
                tree = native.read(bits, schema)
                consumed, padding = bits.nbit, bits.remaining()
                assert 0 <= padding < 8 and bits.u(padding) == 0
                records[key] = (child.payload, tree, {
                    'parent_type': parent.parent_type,
                    'parent_key': f'{parent.parent_key:016x}',
                    'token': f'{child.token:08x}', 'key': f'{child.key:016x}',
                    'schema': f'{schema:08x}', 'bytes': len(child.payload),
                    'sha256': sha(child.payload), 'consumed_bits': consumed,
                    'zero_padding_bits': padding,
                })
        phases[phase] = records
    before, after = phases['before'], phases['after']
    assert before.keys() == after.keys() and len(before) == 45
    changed = [key for key in before if before[key][0] != after[key][0]]
    assert len(changed) == 1 and changed[0][2] == 0xeb4b8439
    key = changed[0]
    left, right = before[key], after[key]
    assert len(left[0]) == len(right[0])
    assert [i for i, (a, b) in enumerate(zip(left[1], right[1])) if a != b] == [11]
    history_before = [entry[0]['value'] for entry in left[1][11]['value']]
    history_after = [entry[0]['value'] for entry in right[1][11]['value']]
    changes = [{'source_slot': i, 'before': a, 'after': b}
               for i, (a, b) in enumerate(zip(history_before, history_after)) if a != b]
    assert len(history_before) == len(history_after) == 2048
    assert changes == [{'source_slot': 43, 'before': 1, 'after': 3}]
    scalars = [entry[0]['value'] - 0x80000000 for entry in left[1][12]['value']]
    assert len(scalars) == 1024 and scalars[84] == 0
    bit_changes = [i * 8 + bit for i, (a, b) in enumerate(zip(left[0], right[0]))
                   for bit in range(8) if (a ^ b) & (1 << (7 - bit))]
    assert len(bit_changes) == 1
    result = {
        'id': 'combat031-patrol-access036',
        'producer': {'path': str(source), 'sha256': sha(source.read_bytes())},
        'phases': {name: [record[2] for record in rows.values()]
                   for name, rows in phases.items()},
        'complete_native_bodies': 90, 'held_companion_bodies_per_phase': 44,
        'selected_schema_path': '80801714.root11',
        'history_changes': changes, 'selected_body_changed_bits_msb0': bit_changes,
        'all1024_scalars_held': True, 'source84': 0,
        'limits': ['Offline typed access fixture, not an earned completion or native observation.',
                   'No account wire body is emitted by this character-resource builder.',
                   'Actual named Patrol availability, admission and first qualifying Hive kill remain required.'],
    }
    output = BASE / 'access-native-proof036.json'
    assert not output.exists()
    output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'path': str(output), 'sha256': sha(output.read_bytes()),
                      'complete_bodies': 90, 'history_changes': changes}))


if __name__ == '__main__':
    main()
