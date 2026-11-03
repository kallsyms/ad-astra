#!/usr/bin/env python3
"""Preserve/decode an original trace prefix for the fixed owned clan links."""
from pathlib import Path
import argparse
import hashlib
import json
import sys

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--trace', required=True, type=Path)
parser.add_argument('--tools', required=True, type=Path)
parser.add_argument('--elf', required=True, type=Path)
parser.add_argument('--output', required=True, type=Path)
args = parser.parse_args()
sys.path.insert(0, str(args.tools))
from analyze_bap7b_capture import parse_bap7b_payload
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

assert hashlib.sha256(args.elf.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
data = args.trace.read_bytes()
data = data[:data.rfind(b'\n')+1]
prefix = args.output.with_suffix('.trace-prefix.jsonl')
with prefix.open('xb') as stream:
    stream.write(data)
reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
records, requests = [], []
for line in data.splitlines():
    frame = json.loads(line)
    if frame.get('kind') != 'bap_frame':
        continue
    payload = bytes.fromhex(frame.get('payload_hex', ''))
    context = {key: frame.get(key) for key in ('frame_order', 'frame_ts', 'conn_index', 'context')}
    if frame.get('direction') == 'client_to_server' and frame.get('id') == 10 and payload[:2] in (b'\x01\xf8', b'\x01\xf9'):
        requests.append(dict(**context, payload_hex=payload.hex()))
    if frame.get('direction') != 'server_to_client':
        continue
    resource = payload if frame.get('id') == 123 else None
    if frame.get('id') == 11 and payload.startswith(bytes.fromhex('00c800ce')):
        bits = Bits(payload)
        bits.u(32)
        if bits.u(5) == 3:
            resource = bytes(bits.u(8) for _ in range(bits.u(16)))
    if resource is None:
        continue
    for parent in parse_bap7b_payload(frame, resource):
        for child in parent.children:
            schema = {(0, 0x1D7BB8F6): 0x80801921, (2, 0x3E3ACE74): 0x808018B7}.get((parent.parent_type, child.token))
            if schema is None or child.key != 0x4000000007bad13f:
                continue
            row = dict(**context, parent=parent.parent_type, parent_key=f'{parent.parent_key:016x}', sequence=parent.sequence, flags=parent.flags,
                       token=f'{child.token:08x}', child_key=f'{child.key:016x}', schema=f'{schema:08x}',
                       body_hex=child.payload.hex(), body_sha256=hashlib.sha256(child.payload).hexdigest(), bytes=len(child.payload))
            if child.payload:
                bits = Bits(child.payload)
                fields = reader.read(bits, schema)
                row.update(native_fields=fields, consumed_bits=bits.pos)
                padding = len(child.payload)*8-bits.pos
                row.update(padding_bits=padding, padding_value=bits.u(padding))
                assert 0 <= padding <= 7 and row['padding_value'] == 0
                for field, name in zip(fields[2:], ['ClanName', 'ClanTag']):
                    units = [entry[0]['value'] ^ 0x8000 for entry in field['value']] if field['present'] else None
                    row[name] = dict(present=field['present'], units=units, text=''.join(chr(v) for v in units).rstrip('\0') if units is not None else None)
            else:
                row['invalidation'] = True
            records.append(row)
result = dict(trace=str(args.trace), prefix=str(prefix), prefix_bytes=len(data), prefix_sha256=hashlib.sha256(data).hexdigest(),
              requests=requests, records=records, limit='Original outbound prefix/native decoding only; no cache application or visible association inferred.')
with args.output.open('x') as output:
    json.dump(result, output, indent=2)
    output.write('\n')
print(json.dumps(dict(records=len(records), latest=[{k:r.get(k) for k in ['frame_order','parent','ClanName','ClanTag']} for r in records[-2:]])))
