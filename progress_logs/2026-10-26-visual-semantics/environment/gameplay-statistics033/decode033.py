"""Check the two actual initial F15 layouts against native ELF descriptors."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import sys


def keyed(fields):
    return {value['offset']: value for value in fields}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tools', required=True, type=Path)
    parser.add_argument('--elf', required=True, type=Path)
    parser.add_argument('--input', type=Path, default=Path(__file__).with_name('constructor-statistics033.json'))
    parser.add_argument('--output', type=Path, default=Path(__file__).with_name('native-decode033.json'))
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools.resolve()))
    from analyze_story_sensors import sensor_records
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    from verify_bubble_roundtrip import Bits
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    output, normalized = [], []
    for case in json.loads(args.input.read_text())['cases']:
        assert len(case['actual_F15_records']) == 1
        row = case['actual_F15_records'][0]
        payload = bytes.fromhex(row['payload_hex'])
        assert len(payload) == 17 + int.from_bytes(payload[13:17], 'big')
        assert int.from_bytes(payload[9:13], 'big') == 5
        stream = sensor_records(payload[17:], include_payload=True)
        assert len(stream['records']) == 1 and stream['records'][0]['variant'] == 15
        record = stream['records'][0]
        assert record['bits'] == row['record_bits'] and record['payload_hex'] == row['record_hex']
        data = bytes.fromhex(record['payload_hex'])
        reader = Bits(data)
        assert reader.u(1) == 1 and reader.u(1) == 1
        fields = native.read(reader, 0x808008D0)
        assert reader.pos == record['bits']
        padding = len(data) * 8 - reader.pos
        assert 0 <= padding <= 7 and reader.u(padding) == 0
        roots = keyed(fields)
        players = keyed(roots['0']['value'])
        assert players['0']['value'] == 1
        player = keyed(keyed(players['10']['value'][0])['420']['value'])
        assert player['0']['value'] == 901
        statistics = keyed(player['c']['value'])
        totals = keyed(roots['43d4']['value'])
        expected = (23, 20) if case['has_gameplay_statistics'] else (0, 0)
        assert player['c']['present'] and roots['43d4']['present']
        assert (statistics['0']['value'], totals['0']['value']) == expected
        for vector in (statistics, totals):
            assert len(vector['4']['value']) == vector['0']['value']
            assert all(item[0]['present'] and item[0]['value'] == 0 for item in vector['4']['value'])
        held = copy.deepcopy(fields)
        held_root = keyed(held)
        held_players = keyed(held_root['0']['value'])
        held_player = keyed(keyed(held_players['10']['value'][0])['420']['value'])
        held_player['c']['value'] = []
        held_root['43d4']['value'] = []
        normalized.append(held)
        output.append(dict(has_gameplay_statistics=case['has_gameplay_statistics'],
            schema='808008d0', bits=record['bits'], padding_zero_bits=padding,
            payload_sha256=hashlib.sha256(payload).hexdigest(),
            player_statistic_count=expected[0],total_statistic_count=expected[1],
            both_vectors_present=True, all_supplied_values_present_float_zero=True,fields=fields))
    assert normalized[0] == normalized[1]
    result = dict(status='pass', cases=output, exact_other_native_fields_held=True,
        elf_sha256=hashlib.sha256(args.elf.read_bytes()).hexdigest(),
        input_sha256=hashlib.sha256(args.input.read_bytes()).hexdigest(),
        limit='Offline actual constructor/writeMessages output and native descriptor decode, not a live guest or new empty-vector visual result.')
    assert result['elf_sha256'] == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    args.output.write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(status='pass',vector_shapes=[(0,0),(23,20)],other_native_fields_held=True)))


if __name__ == '__main__':
    main()
