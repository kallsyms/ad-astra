"""Minimize exact Boolean stage/index originals and death/respawn C12 schemas."""
import hashlib
import json
from pathlib import Path
import sys

from analyze_collection_trial import incident
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

base, elf = map(Path, sys.argv[1:])
trace = base / 'server/traces/decrypted_bap.jsonl'
reader = NativeSchemaReader(ElfImageClient(elf, 0x10000))


def decoded(payload):
    bits = Bits(bytes.fromhex(payload))
    reset, present = bool(bits.u(1)), bool(bits.u(1))
    fields = reader.read(bits, 0x808008A3) if present else None
    return reset, present, fields, bits.pos


records, incidents = [], []
for line in trace.open():
    row = json.loads(line)
    if row.get('kind') != 'bap_frame' or row['id'] not in (8, 9):
        continue
    packet = bytes.fromhex(row['payload_hex'])
    if len(packet) < 17:
        continue
    kind = int.from_bytes(packet[9:13], 'big')
    common = {k: row[k] for k in ('frame_order', 'frame_ts', 'conn_index')}
    common['packet_sha256'] = hashlib.sha256(packet).hexdigest()
    if row['direction'] == 'server_to_client' and row['id'] == 9 and kind == 5:
        stream = sensor_records(packet[17:], True)
        for record in stream['records']:
            if (record['key'], record['variant'], record['index']) != ('24c67333', 16, 3):
                continue
            reset, present, fields, count = decoded(record['payload_hex'])
            assert count == record['bits']
            records.append(dict(common, epoch=stream['epoch'], sequence=stream['sequence'],
                original_selected_record=record, reset=reset, present=present,
                authority_raw_native_fields=fields, consumed_bits=count))
    elif row['direction'] == 'client_to_server' and row['id'] == 8 and kind == 0x12:
        assert packet[17:21] == bytes(4)
        value = incident(packet[21:])
        if 1662 in value['events'] or value['events'] == [469, 2952, 174]:
            incidents.append(dict(common, schema_hex=packet[21:].hex(), incident=value))
joins = []
for name in ('parameters', 'publish'):
    receipt = json.loads((base / 'probe/requests' / (name + '.receipt.json')).read_text())
    expected = decoded(receipt['result']['committed_record_hex'])
    matches = [r for r in records if r['present'] and r['authority_raw_native_fields'] == expected[2]
               and r['sequence'] == receipt['result']['sensor_sequence_after']]
    assert len(matches) == 1
    actual = matches[0]
    before = [r for r in records if r['present'] and r['frame_order'] < actual['frame_order']][-1]
    difference = [[a, b] for a, b in zip(before['authority_raw_native_fields'], actual['authority_raw_native_fields']) if a != b]
    assert len(difference) == 1 and difference[0][0]['offset'] == ('10' if name == 'parameters' else '4')
    joins.append(dict(action=name, frame_order=actual['frame_order'], frame_ts=actual['frame_ts'],
        sequence=actual['sequence'], write_started_ms=receipt['started_unix_milli'],
        write_finished_ms=receipt['finished_unix_milli'], authority_difference=difference,
        actual_reset=actual['reset'], receipt_reencode_reset=expected[0], authority_equal=True))
output = base / 'safe027'
output.mkdir(exist_ok=True)
(output / 'selected-wire027.json').write_text(json.dumps(dict(scope='Selected common F16 originals and relevant C12 schema only; account packet envelopes excluded.',
    private_trace_sha256=hashlib.sha256(trace.read_bytes()).hexdigest(),
    decoder_elf_sha256=hashlib.sha256(elf.read_bytes()).hexdigest(), records=records,
    incidents=incidents, whole_write_joins=joins), indent=2) + '\n')
print(json.dumps(dict(output=str(output / 'selected-wire027.json'), joins=joins, selected_incident_count=len(incidents))))
