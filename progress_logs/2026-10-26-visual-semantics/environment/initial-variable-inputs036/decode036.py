"""Check actual initial-variable/role outputs against native and retained S01s."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import struct
import sys


def field(rows, offset):
    matches = [value for value in rows if value['offset'] == offset]
    assert len(matches) == 1
    return matches[0]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tools', required=True, type=Path)
    parser.add_argument('--elf', required=True, type=Path)
    parser.add_argument('--input', type=Path, default=Path(__file__).with_name('producer036.json'))
    parser.add_argument('--fixture', type=Path, default=Path(__file__).with_name('fixture036.json'))
    parser.add_argument('--output', type=Path, default=Path(__file__).with_name('native-decode036.json'))
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools.resolve()))
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    from verify_bubble_roundtrip import Bits
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    fixture = json.loads(args.fixture.read_text())

    def decode(body):
        reader = Bits(body)
        fields = native.read(reader, 0x80800B8F)
        bits = reader.pos
        padding = len(body) * 8 - bits
        assert 0 <= padding <= 7 and reader.u(padding) == 0
        return fields, bits, padding

    records, auxiliary = [], []
    for row in json.loads(args.input.read_text())['rows']:
        payload = bytes.fromhex(row['payload_hex'])
        assert int.from_bytes(payload[9:13], 'big') == 1
        assert len(payload) == 17 + int.from_bytes(payload[13:17], 'big')
        body = payload[17:]
        fields, bits, padding = decode(body)
        tail = field(fields, '60')['value']
        variables = field(tail, '4')['value']
        count = field(variables, '0')['value']
        entries = field(variables, '4')['value']
        assert count == len(entries) == row['variable_count']
        if row['primary']:
            assert count == 7
            entry = field(entries[-1], '18')['value']
            assert field(entry, '0')['value'] == 0x1F8692DE
            value = field(entry, '4')['value']
            assert value['selector_present'] and value['handle'] == '8080000f'
            raw = field(value['fields'], '0')['value']
            assert struct.unpack('>f', raw.to_bytes(4, 'big'))[0] == row['seconds_input']
            expected_name = 'expected_A_time_zeroed_hex' if row['seconds_input'] == 3 else 'expected_B_time_zeroed_hex'
            expected, _, _ = decode(bytes.fromhex(fixture[expected_name]))
            normalized = copy.deepcopy(fields)
            field(field(normalized, '60')['value'], '4c0')['value'] = 0
            assert normalized == expected
        else:
            assert count == 0
            assert field(fields, '54')['value'] == 1  # biased semantic insertion0
            assert field(fields, '58')['value'] == 0
            auxiliary.append(body)
        records.append(dict(primary=row['primary'],role_input=row['role_input'],seconds_input=row['seconds_input'],
            schema='80800b8f',bits=bits,zero_padding_bits=padding,variable_count=count,
            exact_retained_primary_native_fields_match_after_time_zero=bool(row['primary']),
            payload_sha256=hashlib.sha256(payload).hexdigest(),fields=fields))
    assert len(records) == 4 and len(auxiliary) == 2 and auxiliary[0] == auxiliary[1]
    result = dict(status='pass',records=records,auxiliary_bodies_equal_for_both_definition_inputs=True,
        input_sha256=hashlib.sha256(args.input.read_bytes()).hexdigest(),
        fixture_sha256=hashlib.sha256(args.fixture.read_bytes()).hexdigest(),
        elf_sha256=hashlib.sha256(args.elf.read_bytes()).hexdigest(),
        limits=['Offline actual State/serializer/writer and native descriptor outputs; no new live variable-map/default/UI result.',
                'Auxiliary omission is observed in this produced payload only, not an inferred effective-map clear or default5 recovery.'])
    assert result['elf_sha256'] == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    args.output.write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(status='pass',records=4,primary_counts=[7,7],auxiliary_counts=[0,0],primary_matches_retained=True)))


if __name__ == '__main__':
    main()
