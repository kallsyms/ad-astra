#!/usr/bin/env python3
"""Independently decode the five actual writer F33 bodies with pristine ELF."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import sys


def field(fields, offset):
    row, = [item for item in fields if item['offset'] == offset]
    assert row['present']
    return row['value']


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ('root', 'tools', 'elf'):
        parser.add_argument('--' + name, required=True, type=Path)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    sha = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
    assert sha(args.elf) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    log = args.root / 'focused-tests003.log'
    text = log.read_text()
    assert '\nPASS\n' in text and '--- FAIL:' not in text
    rows = [json.loads(line.split('EFFECT_IDENTIFIER_ACTUAL_JSON ', 1)[1])
            for line in text.splitlines() if 'EFFECT_IDENTIFIER_ACTUAL_JSON ' in line]
    assert len(rows) == 5
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    decoded, payloads, normalized = [], [], []
    for index, row in enumerate(rows):
        stream = sensor_records(bytes.fromhex(row['body_hex']), True)
        target, = stream['records']
        assert (target['key'], target['variant'], target['index']) == ('f72adf7f', 33, 94)
        raw = bytes.fromhex(target['payload_hex'])
        expected_bits = 132 if index == 4 else 199
        assert target['bits'] == expected_bits
        bits = Bits(raw)
        assert (bits.u(1), bits.u(1)) == (1, 1)
        authority = reader.read(bits, 0x80800750)
        # F33 has no sensed schema and therefore NO sensed-presence flag.
        assert bits.pos == expected_bits
        assert not any(raw[i // 8] & (1 << (7 - i % 8))
                       for i in range(expected_bits, len(raw) * 8))
        body = field(authority, '0')
        count, values = field(body, '0'), field(body, '10')
        assert count == len(values) == (2 if index == 4 else 3)
        predicates = [field(value, '30') for value in values]
        assert all(p['selector_present'] for p in predicates)
        assert [p['handle'] for p in predicates[:2]] == ['808008f2', '8080046e']
        assert field(predicates[0]['fields'], '0') == 1  # Include0, bias1.
        second = predicates[1]['fields']
        assert field(second, '0') == 2 and field(second, '1') == 0
        reference = field(second, '4')
        assert (field(reference, '0'), field(reference, '4') - 1,
                field(reference, '6') - 32768) == (0x446CBBEE, 58, 7)
        selected = None
        if count == 3:
            third = predicates[2]
            assert third['handle'] == '80800623'
            assert field(third['fields'], '0') == 2  # Held Exclude1, bias1.
            selected = field(third['fields'], '4')
            assert selected == (0xE40065E2 if index == 2 else 0)
            held = copy.deepcopy(authority)
            third_fields = field(field(held, '0'), '10')[2][0]['value']['fields']
            leaf, = [item for item in third_fields if item['offset'] == '4']
            leaf['value'] = 0
            normalized.append(held)
        assert row['result']['retained_record_hex'] == target['payload_hex']
        assert row['result']['retained_record_reset'] is True
        assert all(key in row['result'] for key in ('session_id', 'catalog', 'activity', 'generation',
                                                   'occurrence', 'epoch', 'current', 'character_key'))
        decoded.append(dict(case_id=row['case_id'], stream=stream, authority=authority,
                            count=count, identifier=selected, reset=True,
                            sensed_schema=None, sensed_presence_bit=False, consumed_bits=bits.pos))
        payloads.append(raw)
    assert all(value == normalized[0] for value in normalized)
    assert payloads[0] == payloads[1] == payloads[3]
    # Exact original two-predicate vector already independently qualified in
    # volume-inside-native-writer001.json/root218, separate from third0 control.
    assert payloads[4].hex() == 'cb010011e4e020011ba22365df73b80070'
    changed = [bit for bit in range(199)
               if (payloads[1][bit // 8] ^ payloads[2][bit // 8]) & (1 << (7 - bit % 8))]
    assert changed and all(167 <= bit < 199 for bit in changed)
    result = dict(status='passed', records=decoded, changed_bits=changed,
                  authority_schema='80800750', sensed_schema=None, sensed_presence_bit=False,
                  measured_bits=199, original_bits=132, reset=True,
                  fixed_setup_control_distinct_from_original=True, full_authored_restore=True,
                  extra_controller_records=0, extra_F33_records=0,
                  log_sha256=sha(log), pristine_elf_sha256=sha(args.elf),
                  decoder_sha256=sha(Path(__file__)),
                  preparation_limit='An initial F24-template exploratory decode read one padding bit as a sensed flag. F33 has no sensed schema/bit; corrected complete lengths are199/132. No publisher or codec change.',
                  scope='Only the third Identifier changes in measured records. Appending fixed Exclude/third0 is disclosed setup; final record restores originaltwo predicates. Offline readiness only.')
    for name, data in [('native-actual-writer001.json', result),
                       ('actual-api-json001.json', dict(rows=rows))]:
        with (args.root / name).open('x') as output:
            json.dump(data, output, indent=2)
            output.write('\n')
    print(json.dumps(dict(records=5, measured_bits=199, original_bits=132,
                          changed_bits=changed, restored=True)))


if __name__ == '__main__':
    main()
