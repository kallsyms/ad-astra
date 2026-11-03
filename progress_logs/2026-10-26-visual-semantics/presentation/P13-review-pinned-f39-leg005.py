#!/usr/bin/env python3
"""Decode a pinned closed F39 leg with pristine native schemas."""
import argparse
import hashlib
import json
from pathlib import Path

from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits


def digest(data):
    return hashlib.sha256(data).hexdigest()


def padding(bits):
    remaining = len(bits.data) * 8 - bits.pos
    assert 0 <= remaining < 8
    assert not remaining or bits.u(remaining) == 0


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--trace', type=Path, required=True)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--expected-trace-sha256', required=True)
    args = parser.parse_args()
    assert not args.output.exists(), 'preserve previous evidence'
    assert digest(args.elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    assert digest(args.trace.read_bytes()) == args.expected_trace_sha256
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    catalog_path = Path('v2/internal/bap/content/tower_sensor_catalog.json')
    catalog = json.loads(catalog_path.read_text())
    schemas = {}
    for scene in catalog['scenario']['scenes']:
        for definition in scene['sensors']:
            if definition.get('sense_schema'):
                family = definition['variant']
                schema = int(definition['sense_schema'], 16)
                assert family not in schemas or schemas[family] == schema
                schemas[family] = schema
    assert schemas[39] == 0x80802b18
    joins, authority, batches, reports, membership = [], [], [], [], []
    for connection, frame in frames(args.trace):
        packet = bytes.fromhex(frame['payload_hex'])
        if len(packet) < 17:
            continue
        kind = int.from_bytes(packet[9:13], 'big')
        whole = dict(connection=connection, frame=frame['frame_order'],
                     time_unix=frame['frame_ts'], payload_hex=packet.hex(),
                     payload_sha256=digest(packet))
        if frame['id'] == 8 and kind == 3:
            bits = Bits(packet[21:])
            values = reader.read(bits, 0x80800e98)
            consumed = bits.pos
            padding(bits)
            fields = values[2]['value']
            hardware = bytes(row[0]['value'] for row in fields[0]['value'])
            assert fields[3]['value'] == 0x2000000021f35ec8
            joins.append(dict(whole, character_key_hex=f"{fields[3]['value']:016x}",
                              hardware_sha256=digest(hardware), native_bits=consumed))
        if connection != 1:
            continue
        if frame['id'] == 9 and kind == 0x0b:
            bits = Bits(packet[17:])
            assert bits.u(1)
            reader.read(bits, 0x808009ed)
            consumed = bits.pos
            padding(bits)
            membership.append(dict(whole, native_bits=consumed))
        if frame['id'] == 9 and kind == 5:
            for record in sensor_records(packet[17:], True)['records']:
                if (record['key'], record['variant'], record['index']) != ('40aebf90', 39, 3):
                    continue
                bits = Bits(bytes.fromhex(record['payload_hex']))
                reset, present = bits.u(1), bits.u(1)
                values = reader.read(bits, 0x80802aef) if present else None
                sensed = None
                if bits.u(1):
                    flags = [bits.u(1), bits.u(1), bits.u(1)]
                    assert flags == [0, 1, 1]
                    sensed = dict(flags=flags, fields=reader.read(bits, 0x80802b18), sequence=bits.u(32))
                assert bits.pos == record['bits']
                authority.append(dict(whole, record=record, reset=reset, authority_present=present,
                                      native_fields=values, sensed=sensed, consumed_bits=bits.pos))
        if frame['id'] != 8 or kind != 6:
            continue
        assert len(packet) - 21 == int.from_bytes(packet[13:17], 'big')
        bits = Bits(packet[21:])
        prefix, records = bits.u(10), []
        while bits.u(1):
            key, family, index = f'{bits.u(32):08x}', bits.u(7) - 1, bits.u(16) - 32768
            assert bits.u(1)
            values = reader.read(bits, schemas[family])
            records.append(dict(key=key, family=family, index=index, fields=values, sequence=bits.u(32)))
        padding(bits)
        batches.append(dict(connection=connection, frame=frame['frame_order'], time_unix=frame['frame_ts'],
                            whole_payload_sha256=digest(packet), all_bits_consumed=True,
                            record_keys=[[r['key'], r['family'], r['index']] for r in records]))
        if any(record['family'] == 39 for record in records):
            reports.append(dict(whole, prefix=prefix, records=records, all_bits_consumed=True))
    assert len(joins) == 1 and joins[0]['connection'] == 1 and authority
    result = dict(trace_sha256=digest(args.trace.read_bytes()), joins=joins, membership=membership,
                  authority=authority, all_C06_batches=batches, F39_reports=reports,
                  catalog_sha256=digest(catalog_path.read_bytes()),
                  limit='Whole actual wire packets and pristine-schema decoding only; no visible prompt or acknowledgment meaning inferred.')
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=digest(args.output.read_bytes()),
                          joins=len(joins), F39_authority=len(authority), C06_batches=len(batches), F39_reports=len(reports))))


if __name__ == '__main__':
    main()
