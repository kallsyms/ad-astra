#!/usr/bin/env python3
"""Decode actual actor118 queued-writer output using pristine native descriptors."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys


def field(fields, offset):
    item, = [item for item in fields if item['offset'] == offset]
    if not item['present']:
        raise ValueError('required native field absent')
    return item['value']


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tools', type=Path, required=True)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--log', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits
    import states118

    elf_hash = hashlib.sha256(args.elf.read_bytes()).hexdigest()
    if elf_hash != 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8':
        raise ValueError('unqualified native ELF')
    events = [json.loads(line) for line in args.log.read_text().splitlines()]
    if any(event['Action'] == 'fail' for event in events):
        raise ValueError('Go checks failed')
    outputs = [event['Output'] for event in events if 'ACTOR118_WRITER ' in event.get('Output', '')]
    expected = ('actor', 'null', 'actor', 'actor')
    if len(outputs) != len(expected):
        raise ValueError('missing or duplicated actual writer output')
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    decoded = []
    for number, (text, wanted) in enumerate(zip(outputs, expected)):
        match = re.search(r'step=(\d+).*body_hex=([0-9a-f]+)', text)
        if not match or int(match[1]) != number:
            raise ValueError('writer ordering differs')
        stream = sensor_records(bytes.fromhex(match[2]), True)
        selected, = [row for row in stream['records']
                     if (row['key'], row['variant'], row['index']) == ('51d22aa9', 33, 61)]
        if any(row['variant'] != 15 for row in stream['records'] if row is not selected):
            raise ValueError('uncontrolled companion')
        bits = Bits(bytes.fromhex(selected['payload_hex']))
        if (bits.u(1), bits.u(1)) != (1, 1):
            raise ValueError('full reset/authority framing differs')
        full = native.read(bits, 0x80800750)
        if bits.pos != selected['bits'] or selected['bits'] != 96:
            raise ValueError('native reader did not consume exactly the original record')
        padding = len(bytes.fromhex(selected['payload_hex'])) * 8 - bits.pos
        if not 0 <= padding < 8 or (padding and bits.u(padding) != 0):
            raise ValueError('nonzero or excessive original byte padding')
        vector = field(full, '0')
        if field(vector, '0') != 1:
            raise ValueError('native counted vector differs')
        predicates = []
        for entry in field(vector, '10'):
            tagged = field(entry, '30')
            values = tagged['fields']
            operation = field(values, '0') - 1
            if tagged['handle'] != '8080091d' or operation != 0:
                raise ValueError('exact include0 Actor selector differs')
            reference = field(values, '4')
            predicates.append(dict(Unknown00=operation,
                                   Actor=dict(Registry=field(reference, '0'),
                                              Family=field(reference, '4') - 1,
                                              Index=field(reference, '6') - 32768)))
        actual = dict(Predicates=predicates)
        if actual != states118.state(wanted):
            raise ValueError('actual native authority differs from the intended sole-field transition')
        decoded.append(dict(step=number, expected_state=wanted, model=actual,
                            selected_record=selected, full_native_fields=full,
                            original_S05_body_hex=match[2]))
    assert decoded[0]['selected_record']['payload_hex'] == decoded[2]['selected_record']['payload_hex'] == decoded[3]['selected_record']['payload_hex']
    assert decoded[1]['selected_record']['payload_hex'] != decoded[0]['selected_record']['payload_hex']
    result = dict(status='offline actual whole-writer output; no live visual result',
                  elf_sha256=elf_hash, log_sha256=hashlib.sha256(args.log.read_bytes()).hexdigest(),
                  records=decoded)
    with args.output.open('x') as output:
        json.dump(result, output, indent=2)
        output.write('\n')
    print(json.dumps(dict(records=len(decoded), exact_native_models=True)))


if __name__ == '__main__':
    main()
