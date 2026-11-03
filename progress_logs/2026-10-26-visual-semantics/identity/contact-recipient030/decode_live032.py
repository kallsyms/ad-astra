"""Decode the five actual remote public pages from pristine native schemas."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('input', type=Path)
    parser.add_argument('native_samples', type=Path)
    parser.add_argument('elf', type=Path)
    parser.add_argument('tools', type=Path)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_bap7b_capture import parse_bap7b_payload
    from resolve_bap7b_descriptors import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    from verify_bubble_roundtrip import Bits

    image = ElfImageClient(args.elf, 0x10000)
    assert hashlib.sha256(image.data).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(image)
    schemas = {0x3E3ACE74: 0x808018B7, 0xE274E8AF: 0x80801810}
    for token, schema in schemas.items():
        assert image.schema_handle_for_token(token)[0] == schema
    count = 0

    def body(data, schema):
        nonlocal count
        bits = Bits(data)
        fields = native.read(bits, schema)
        consumed = bits.pos
        padding = len(data) * 8 - consumed
        assert 0 <= padding < 8 and bits.u(padding) == 0
        count += 1
        return dict(body_hex=data.hex(), fields=fields, native_bits=consumed,
                    zero_padding_bits=padding)

    def decode(wire):
        parent, = parse_bap7b_payload(wire, bytes.fromhex(wire['payload_hex']))
        assert parent.parent_type == 2 and parent.parent_key == 0x4000000007BAD13F
        assert parent.child_count == 3
        result = []
        for child in parent.children:
            row = body(child.payload, schemas[child.token])
            row.update(token=f'{child.token:08x}', key=f'{child.key:016x}')
            result.append(row)
        link, compact, join = result
        assert link['token'] == '3e3ace74'
        assert compact['token'] == join['token'] == 'e274e8af'
        assert compact['fields'][3]['present'] and not join['fields'][3]['present']
        return dict(frame=wire['frame_order'], context=wire['context'],
                    sequence=parent.sequence, flags=parent.flags, children=result)

    data = json.loads(args.input.read_text())
    baseline = decode(data['baseline_wire'])
    compact_baseline = baseline['children'][1]
    assert len(bytes.fromhex(compact_baseline['body_hex'])) == 39
    for capture in data['captures']:
        raw = bytes.fromhex(capture['result']['source_compact_body_hex'])
        assert body(raw, 0x80801810)['fields'] == compact_baseline['fields']
    decoded = []
    for record in data['records']:
        row = decode(record['wire'])
        field = record['request']['field']
        index = 0 if field == 'level' else 1
        expected = copy.deepcopy(compact_baseline['fields'])
        expected[3]['value'][index]['value'] = record['desired_value'] + 0x80000000
        assert row['children'][1]['fields'] == expected
        assert row['children'][0]['body_hex'] == baseline['children'][0]['body_hex']
        assert row['children'][2]['body_hex'] == baseline['children'][2]['body_hex']
        if record['request']['action'] == 'restore':
            assert row['children'][1]['body_hex'] == compact_baseline['body_hex']
        original = bytes.fromhex(compact_baseline['body_hex'])
        changed = bytes.fromhex(row['children'][1]['body_hex'])
        row.update(case_id=record['case_id'], field=field,
            action=record['request']['action'], value=record['desired_value'],
            changed_compact_bits=[bit for bit in range(len(original)*8)
                if (original[bit//8] ^ changed[bit//8]) & (1 << (7-bit%8))])
        decoded.append(row)
    assert len(decoded) == 4 and not data['window']['C0c_C0e']
    samples = json.loads(args.native_samples.read_text())
    original = bytes.fromhex(samples['runtime032-cold-native-A.json']['native']['row_hex'])
    native_summary = []
    expectations = [(2, 8), (17, 8), (2, 8), (2, 42), (2, 8)]
    for (name, sample), (level, light) in zip(samples.items(), expectations, strict=True):
        row = sample['native']
        assert sample['status'] == 'observed' and sample['guest_read_bytes'] == 9032
        assert (row['level_raw'], row['light_raw']) == (level, light)
        assert row['same_key_P0_absence']['target_absent']
        raw = bytes.fromhex(row['row_hex'])
        expected = bytearray(original)
        expected[12:16] = level.to_bytes(4, 'big', signed=True)
        expected[16:20] = light.to_bytes(4, 'big', signed=True)
        assert raw == expected
        native_summary.append(dict(name=name, level=level, light=light,
            same_key_P0_absent=True, sole_native_scalar_change=True))
    result = dict(native_program_sha256=hashlib.sha256(image.data).hexdigest(),
        complete_native_wire_records=count, baseline=baseline, publications=decoded,
        native_samples=native_summary, no_C0c_C0e_between_publications=True,
        sole_wire_leaf_and_native_scalar=True, link_and_Join_companions_held=True,
        exact_complete_body_restores=True,
        limits='Actual wire/native qualification; screenshot review remains separate. Full public identity fields stay private with this output.')
    with args.output.open('x') as output:
        output.write(json.dumps(result, indent=2)+'\n')
    print(json.dumps({key:result[key]for key in ['complete_native_wire_records',
        'sole_wire_leaf_and_native_scalar','link_and_Join_companions_held',
        'exact_complete_body_restores','no_C0c_C0e_between_publications']}))


if __name__ == '__main__':
    main()
