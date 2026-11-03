"""Independently decode real InstanceTime producer output with native S01 layout."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tools', required=True, type=Path)
    parser.add_argument('--elf', required=True, type=Path)
    parser.add_argument('--input', type=Path, default=Path(__file__).with_name('producer034.json'))
    parser.add_argument('--output', type=Path, default=Path(__file__).with_name('native-decode034.json'))
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools.resolve()))
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    from verify_bubble_roundtrip import Bits
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    source = json.loads(args.input.read_text())
    output, held, bodies = [], [], []
    for row in source['rows']:
        payload = bytes.fromhex(row['payload_hex'])
        assert len(payload) == 17 + int.from_bytes(payload[13:17], 'big')
        assert int.from_bytes(payload[9:13], 'big') == 1
        body = payload[17:]
        reader = Bits(body)
        fields = native.read(reader, 0x80800B8F)
        padding = len(body) * 8 - reader.pos
        assert 0 <= padding <= 7 and reader.u(padding) == 0
        tail = next(value for value in fields if value['offset'] == '60')['value']
        current = next(value for value in tail if value['offset'] == '4c0')
        assert current['value'] == row['input_Unix'] == row['WorldServerTime']
        other = copy.deepcopy(fields)
        other_tail = next(value for value in other if value['offset'] == '60')['value']
        next(value for value in other_tail if value['offset'] == '4c0')['value'] = 0
        held.append(other)
        bodies.append(body)
        output.append(dict(leg=row['leg'],native_WorldServerTime=current['value'],
            input_nanoseconds=row['input_nanoseconds'],input_timezone_offset=row['input_timezone_offset_seconds'],
            schema='80800b8f',body_bytes=len(body),record_bits=reader.pos-padding,
            padding_zero_bits=padding,payload_sha256=hashlib.sha256(payload).hexdigest(),fields=fields))
    assert held[0] == held[1] == held[2] and bodies[0] == bodies[2]
    assert [row['native_WorldServerTime'] for row in output] == [1793114254,1793116054,1793114254]
    result = dict(status='pass',rows=output,all_other_native_fields_held=True,A1_A2_bodies_equal=True,
        negative_Unix_input_refused=source['negative_input_refused'],
        elf_sha256=hashlib.sha256(args.elf.read_bytes()).hexdigest(),
        input_sha256=hashlib.sha256(args.input.read_bytes()).hexdigest(),
        scope='Offline actual State/Marshal/writeMessages output; no new live native clock/phase/daylight observation.')
    assert result['elf_sha256'] == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    args.output.write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(status='pass',native_timestamps=[row['native_WorldServerTime'] for row in output],other_fields_held=True)))


if __name__ == '__main__':
    main()
