"""Minimize retained private019 traces using existing native schema readers.

Run offline with the exact ELF and repo tools. Never retain account envelopes.
"""
import hashlib
import json
from pathlib import Path
import sys

from analyze_collection_trial import incident
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


evidence, trace_name, elf = map(Path, sys.argv[1:])
trace = evidence / trace_name
reader = NativeSchemaReader(ElfImageClient(elf, 0x10000))
records, incidents = [], []
for line in trace.open():
    row = json.loads(line)
    if row.get('kind') != 'bap_frame' or row['id'] not in (8, 9):
        continue
    packet = bytes.fromhex(row['payload_hex'])
    if len(packet) < 17:
        continue
    kind = int.from_bytes(packet[9:13], 'big')
    common = {key: row[key] for key in ('frame_order', 'frame_ts', 'conn_index')}
    common['packet_sha256'] = hashlib.sha256(packet).hexdigest()
    if row['direction'] == 'server_to_client' and row['id'] == 9 and kind == 5:
        stream = sensor_records(packet[17:], True)
        for original in stream['records']:
            if (original['key'], original['variant'], original['index']) != ('4786c0e0', 16, 3):
                continue
            bits = Bits(bytes.fromhex(original['payload_hex']))
            reset, present = bool(bits.u(1)), bool(bits.u(1))
            assert present
            fields = reader.read(bits, 0x808008a3)
            # F16 is authority-only; there is no generic sensed trailer.
            assert bits.pos == original['bits']
            records.append(dict(common, epoch=stream['epoch'], sequence=stream['sequence'],
                                original_selected_record=original, reset=reset,
                                authority_schema='808008a3', authority_raw_native_fields=fields,
                                consumed_bits=bits.pos))
    elif row['direction'] == 'client_to_server' and row['id'] == 8 and kind == 0x12:
        assert packet[17:21] == bytes(4)
        decoded = incident(packet[21:])
        if 1662 in decoded['events'] or decoded['events'] == [469, 2952, 174]:
            incidents.append(dict(common, schema_hex=packet[21:].hex(),
                                  schema_sha256=hashlib.sha256(packet[21:]).hexdigest(),
                                  incident=decoded))
result = dict(scope='Selected F16 originals and actual death/respawn C12 schema only; private account envelopes excluded.',
              full_private_trace_sha256=hashlib.sha256(trace.read_bytes()).hexdigest(),
              elf_sha256=hashlib.sha256(elf.read_bytes()).hexdigest(), records=records,
              incidents=incidents)
output = evidence / 'selected-wire019.json'
assert not output.exists()
output.write_text(json.dumps(result, indent=2) + '\n')
print(json.dumps(dict(output=str(output), f16=len(records), selected_c12=len(incidents))))
