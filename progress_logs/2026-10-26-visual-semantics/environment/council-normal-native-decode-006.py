#!/usr/bin/env python3
"""Decode Council006 original F4 records using pristine native descriptors."""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys


def selected_dynamic(value):
    found = []
    if isinstance(value, dict):
        if value.get('handle') == '8080279a':
            found.append(value)
        for child in value.values():
            found.extend(selected_dynamic(child))
    elif isinstance(value, list):
        for child in value:
            found.extend(selected_dynamic(child))
    return found


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=Path, required=True)
    parser.add_argument('--tools', type=Path, required=True)
    parser.add_argument('--elf', type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    elf_hash = hashlib.sha256(args.elf.read_bytes()).hexdigest()
    assert elf_hash == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    trace = args.root / 'server/traces-run-001/decrypted_bap.jsonl'
    result = []
    for line in trace.read_text().splitlines():
        frame = json.loads(line)
        if (frame.get('kind') != 'bap_frame' or frame['id'] != 9
                or frame['direction'] != 'server_to_client'):
            continue
        payload = bytes.fromhex(frame['payload_hex'])
        assert len(payload) == 17 + int.from_bytes(payload[13:17], 'big')
        if int.from_bytes(payload[9:13], 'big') != 5:
            continue
        stream = sensor_records(payload[17:], include_payload=True)
        for record in stream['records']:
            if (record['key'], record['variant'], record['index']) != ('f8b8a075', 4, 8):
                continue
            bits = Bits(bytes.fromhex(record['payload_hex']))
            reset, auth = bool(bits.u(1)), bool(bits.u(1))
            fields = reader.read(bits, 0x808007d9) if auth else None
            sense = bool(bits.u(1))
            assert not sense and bits.pos == record['bits']
            row = dict(frame=frame['frame_order'], connection=frame['conn_index'],
                       context=frame['context'], time_unix=frame['frame_ts'],
                       sensor_sequence=stream['sequence'], epoch=stream['epoch'],
                       record=record, reset=reset, authority_present=auth,
                       sensed_present=sense, consumed_bits=bits.pos, fields=fields)
            if auth:
                dynamic, = selected_dynamic(fields)
                raw = [field['value'] for field in dynamic['fields']]
                assert len(raw) == 9
                row['channels'] = [dict(revision=raw[i] - 0x80000000,
                    immediate_revision=raw[i + 1] - 0x80000000,
                    target=struct.unpack('>f', raw[i + 2].to_bytes(4, 'big'))[0])
                    for i in (0, 3, 6)]
            result.append(row)
    full = [row for row in result if row['authority_present']]
    assert [row['channels'][2] for row in full] == [
        dict(revision=1, immediate_revision=0, target=1),
        dict(revision=2, immediate_revision=0, target=0),
        dict(revision=3, immediate_revision=0, target=1)]
    assert all(row['channels'][:2] == full[0]['channels'][:2] for row in full)
    doc = dict(native_elf_sha256=elf_hash, trace_path=str(trace),
        trace_sha256=hashlib.sha256(trace.read_bytes()).hexdigest(),
        original_s05_records=result, full_authority_records=len(full),
        all_native_record_bits_consumed=True, held_channels_0_1=True,
        ImmediateRevision_held=0, source_hashes={str(path):hashlib.sha256(path.read_bytes()).hexdigest()
            for path in [Path(__file__), *[args.tools / name for name in (
                'analyze_story_sensors.py', 'offline_schema_record.py',
                'resolve_bap7b_descriptors.py', 'decode_bap_schema_bits.py', 'verify_bubble_roundtrip.py')]]},
        limit='Normal Target/Revision controls only; no Immediate treatment. Pristine native wire decode is separate from physical-current and displayed-pane timing.')
    with (args.root / 'native/original-wire-decode.json').open('x') as output:
        json.dump(doc, output, indent=2)
        output.write('\n')
    print(json.dumps([dict(frame=row['frame'],time=row['time_unix'],channels=row.get('channels')) for row in result],indent=2))


if __name__ == '__main__':
    main()
