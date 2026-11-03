#!/usr/bin/env python3
"""Read the closed Council revision originals with native ELF descriptors."""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys


REPO = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(REPO / 'tools'))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def dynamic(value, handle):
    found = []
    if isinstance(value, dict):
        if value.get('handle') == handle:
            found.append(value)
        for child in value.values():
            found.extend(dynamic(child, handle))
    elif isinstance(value, list):
        for child in value:
            found.extend(dynamic(child, handle))
    return found


def channels(value):
    fields, = dynamic(value, '8080279a') or dynamic(value, '80802a74')
    raw = [field['value'] for field in fields['fields']]
    return [dict(revision=raw[i] - 0x80000000,
                 immediate_revision=raw[i + 1] - 0x80000000,
                 target=struct.unpack('>f', raw[i + 2].to_bytes(4, 'big'))[0])
            for i in (0, 3, 6)]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--s05', type=Path, required=True)
    parser.add_argument('--trace', type=Path, required=True)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert hashlib.sha256(args.elf.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    assert hashlib.sha256(args.trace.read_bytes()).hexdigest() == 'ff959d3c1576519b22918bff0a8a880dfbac4e72e321cfaa05f60752ae2b6495'
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    s05 = []
    for row in json.loads(args.s05.read_text()):
        record = row['record']
        bits = Bits(bytes.fromhex(record['payload_hex']))
        reset = bool(bits.u(1))
        auth = bool(bits.u(1))
        fields = reader.read(bits, 0x808007D9) if auth else None
        sense = bool(bits.u(1))
        assert not sense and bits.pos == record['bits']
        decoded = dict(frame=row['original_frame']['frame_order'], sequence=row['sensor_sequence'],
                       bits=record['bits'], reset=reset, authority_present=auth,
                       sensed_present=sense, consumed_bits=bits.pos, fields=fields)
        if auth:
            decoded['channels'] = channels(fields)
        s05.append(decoded)
    catalog = json.loads((REPO / 'v2/internal/bap/content/crotas-end_sensor_catalog.json').read_text())
    schemas = {}
    for scene in catalog['scenario']['scenes']:
        for sensor in scene['sensors']:
            if sensor['sense_schema']:
                value = int(sensor['sense_schema'], 16)
                assert schemas.setdefault(sensor['variant'], value) == value
    c06 = []
    for line in args.trace.read_text().splitlines():
        frame = json.loads(line)
        if frame.get('frame_order') not in (308, 664, 702):
            continue
        packet = bytes.fromhex(frame['payload_hex'])
        assert frame['id'] == 8 and int.from_bytes(packet[9:13], 'big') == 6 and packet[17:21] == bytes(4)
        bits = Bits(packet[21:])
        prefix = bits.u(10)
        entries = []
        while bits.u(1):
            key, family, index = f'{bits.u(32):08x}', bits.u(7) - 1, bits.u(16) - 32768
            assert bits.u(1)
            start = bits.pos
            fields = reader.read(bits, schemas[family])
            end = bits.pos
            sequence = bits.u(32)
            entry = dict(key=key, family=family, index=index, schema=f'{schemas[family]:08x}',
                         state_start_bit=start, state_end_bit=end, sequence=sequence, fields=fields)
            if (key, family, index) == ('f8b8a075', 4, 8):
                entry['channels'] = channels(fields)
            entries.append(entry)
        remaining = len(bits.data) * 8 - bits.pos
        assert remaining <= 7 and bits.u(remaining) == 0
        c06.append(dict(frame=frame['frame_order'], prefix=prefix, records=entries, all_bits_consumed=True))
    assert len(c06) == 3
    result = dict(native_elf_sha256=hashlib.sha256(args.elf.read_bytes()).hexdigest(),
                  trace_sha256=hashlib.sha256(args.trace.read_bytes()).hexdigest(),
                  s05=s05, c06=c06,
                  decoder_source_hashes={str(p.relative_to(REPO)): hashlib.sha256(p.read_bytes()).hexdigest()
                    for p in (REPO / 'tools/offline_schema_record.py', REPO / 'tools/resolve_bap7b_descriptors.py',
                              REPO / 'tools/decode_bap_schema_bits.py', Path(__file__))},
                  limit='Native descriptor decoding of original records; equal phases have no changed F4 C06 report. Physical/visual evidence is separate.')
    with args.output.open('x') as output:
        json.dump(result, output, indent=2)
        output.write('\n')
    print(json.dumps(dict(s05=[(row['frame'], row.get('channels')) for row in s05],
                          c06=[(row['frame'], [record['channels'] for record in row['records'] if 'channels' in record]) for row in c06])))


if __name__ == '__main__':
    main()
