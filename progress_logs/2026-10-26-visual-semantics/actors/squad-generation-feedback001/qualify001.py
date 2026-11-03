"""Independently decode retained F1 generation acknowledgements; no live access."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def pin(path):
    data = path.read_bytes()
    return dict(path=str(path), bytes=len(data), sha256=hashlib.sha256(data).hexdigest())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=Path, required=True)
    parser.add_argument('--tools', type=Path, required=True)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--catalog', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    assert pin(args.elf)['sha256'] == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    manifest = json.loads((args.root / 'manifest.json').read_text())
    trace = args.root / 'trace-snapshot.jsonl'
    assert pin(trace)['sha256'] == manifest['source_trace_sha256']
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    fields, _ = native.layout(0x80800357)
    assert fields[0].object_offset == 0 and fields[0].has_presence
    assert fields[0].type_id == 5 and fields[0].bit_width == 31 and fields[0].aux0 == 0
    catalog = json.loads(args.catalog.read_text())
    schemas = {}
    for scene in catalog['scenario']['scenes']:
        for entry in scene['sensors']:
            if entry['sense_schema']:
                value = int(entry['sense_schema'], 16)
                assert schemas.setdefault(entry['variant'], value) == value
    wanted = {2975: None, 3147: 1, 3617: 1, 3788: 2, 4446: 3}
    reports = []
    authority = None
    current_generation = None
    for line in trace.open():
        frame = json.loads(line)
        if frame.get('kind') != 'bap_frame' or frame.get('conn_index') != 3:
            continue
        packet = bytes.fromhex(frame.get('payload_hex', ''))
        if frame.get('direction') == 'server_to_client' and frame.get('id') == 9 and packet[9:13] == bytes.fromhex('00000005'):
            assert len(packet) == 17 + int.from_bytes(packet[13:17], 'big')
            state = sensor_records(packet[17:], include_payload=True)
            for record in state['records']:
                if (record['key'], record['variant'], record['index']) != ('4c63792c', 1, 24):
                    continue
                bits = Bits(bytes.fromhex(record['payload_hex']))
                reset, present = bool(bits.u(1)), bool(bits.u(1))
                value = native.read(bits, 0x8080071e) if present else []
                sensed = bool(bits.u(1))
                if sensed:
                    bits.u(1)
                    bits.u(1)
                    if bits.u(1):
                        native.read(bits, 0x80800357)
                    bits.u(32)
                assert bits.pos == record['bits']
                generations = [field for field in value if field['offset'] == '44' and field['present']]
                if reset:
                    current_generation = None
                if generations:
                    assert len(generations) == 1
                    current_generation = generations[0]['value']
                    authority = dict(frame=frame['frame_order'], unix=frame['frame_ts'], epoch=state['epoch'], sensor_sequence=state['sequence'], generation=current_generation, record=record, complete_packet_sha256=hashlib.sha256(packet).hexdigest())
        if frame.get('frame_order') not in wanted or frame.get('direction') != 'client_to_server' or frame.get('id') != 8:
            continue
        assert packet[9:13] == bytes.fromhex('00000006')
        assert len(packet) == 21 + int.from_bytes(packet[13:17], 'big') and packet[17:21] == bytes(4)
        body = packet[21:]
        bits = Bits(body)
        prefix = bits.u(10)
        records = []
        while bits.u(1):
            key, family, index = f'{bits.u(32):08x}', bits.u(7) - 1, bits.u(16) - 32768
            present = bool(bits.u(1))
            values = native.read(bits, schemas[family]) if present else None
            sequence = bits.u(32)
            records.append(dict(key=key, family=family, index=index, state_present=present, fields=values, sequence=sequence))
        consumed = bits.pos
        padding = len(body) * 8 - consumed
        assert 0 <= padding <= 7 and bits.u(padding) == 0
        matches = [record for record in records if (record['key'], record['family'], record['index']) == ('4c63792c', 1, 24)]
        assert len(matches) == 1 and matches[0]['state_present']
        generation = matches[0]['fields'][0]
        expected = wanted[frame['frame_order']]
        assert generation['offset'] == '0'
        assert generation['present'] == (expected is not None)
        if expected is not None:
            assert generation['value'] == expected == current_generation
            assert authority['frame'] < frame['frame_order'] and authority['unix'] < frame['frame_ts']
        reports.append(dict(frame=frame['frame_order'], unix=frame['frame_ts'], prefix=prefix, body_hex=body.hex(), complete_packet_sha256=hashlib.sha256(packet).hexdigest(), complete_bits=consumed, zero_padding_bits=padding, companion_records=len(records)-1, target=matches[0], matched_preceding_generation_authority=authority if expected is not None else None))
    assert len(reports) == len(wanted)
    result = dict(status='qualified_retained_generation_feedback', source=pin(trace), native_schema=pin(args.elf), catalog=pin(args.catalog), decoder=pin(Path(__file__)), recipient=dict(Current=152, key='4c63792c', family=1, index=24, connection=3), reports=reports, no_live_access=True)
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(status=result['status'], reports=len(reports), output=pin(args.output))))


if __name__ == '__main__':
    main()
