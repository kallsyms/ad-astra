#!/usr/bin/env python3
"""Join exact live Count writes to packets and decode every authority field."""
import argparse
import base64
import copy
import hashlib
import json
from pathlib import Path
import sys

sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/source/tools')
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--root', type=Path, required=True)
args = parser.parse_args()
root = args.root
output = root / 'wire-native-proof007.json'
assert not output.exists()
context = json.loads((root / 'context.json').read_text())
elf = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
assert hashlib.sha256(elf.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
reader = NativeSchemaReader(ElfImageClient(elf, 0x10000))
receipts = [json.loads(line) for line in (root / 'receipts.jsonl').read_text().splitlines()]
written = [row for row in receipts if row['status'] == 'written']
expected = [(label, phase, count) for label, count in [('A', 1), ('B', 3), ('A2', 1), ('cleanup', 0)]
            for phase in (1, 3)]
assert len(written) == len(expected) == 8
by_body = {}
proof = []
siblings = None
original = None
for receipt, (label, phase, count) in zip(written, expected):
    result = receipt['result']
    assert receipt['case_id'] == 'fresh6-' + label + ('-arm' if phase == 1 else '-settle')
    assert result['session_id'] == context['session_id']
    assert result['parameters'] == context['parameters']
    assert len(result['rows']) == 1
    body = base64.b64decode(result['rows'][0]['Body'], validate=True)
    digest = hashlib.sha256(body).hexdigest()
    assert digest not in by_body
    parsed = sensor_records(body, include_payload=True)
    assert len(parsed['records']) == 1
    record = parsed['records'][0]
    assert (record['key'], record['variant'], record['index']) == ('25211add', 32, 0)
    bits = Bits(bytes.fromhex(record['payload_hex']))
    assert bits.u(1) == 0 and bits.u(1) == 1
    fields = reader.read(bits, 0x80802a1b)
    assert bits.pos == record['bits']
    values = {field['offset']: field for field in fields}
    assert values['0']['present'] and values['0']['value'] == phase + 1
    assert values['2c4']['present'] and values['2c4']['value'] == 0x80000000 + count
    current_siblings = [field for field in fields if field['offset'] not in ('0', '2c4')]
    if siblings is None:
        siblings = copy.deepcopy(current_siblings)
        original = result['original']
    assert current_siblings == siblings
    assert result['original'] == original
    prepared = copy.deepcopy(original)
    prepared['Phase'], prepared['Unknown2C4'] = phase, count
    assert result['prepared'] == prepared
    row = dict(case_id=receipt['case_id'], phase=phase, count=count,
               started_unix_milli=receipt['started_unix_milli'],
               finished_unix_milli=receipt['finished_unix_milli'],
               body_sha256=digest, body_hex=body.hex(), envelope=parsed,
               fields=fields, joined_packets=[])
    by_body[digest] = row
    proof.append(row)
assert written[-1]['result']['prepared'] == original

for connection, frame in frames(root / 'prefix.jsonl'):
    packet = bytes.fromhex(frame.get('payload_hex', ''))
    if (frame['direction'] != 'server_to_client' or frame['id'] != 9 or len(packet) < 17
            or int.from_bytes(packet[9:13], 'big') != 5):
        continue
    body = packet[17:]
    row = by_body.get(hashlib.sha256(body).hexdigest())
    if row is None:
        continue
    assert connection == context['connection']
    assert body.hex() == row['body_hex']
    row['joined_packets'].append(dict(connection=connection, frame=frame['frame_order'],
                                      time=frame['frame_ts'],
                                      packet_sha256=hashlib.sha256(packet).hexdigest()))
assert all(len(row['joined_packets']) == 1 for row in proof)

native = []
events = [json.loads(line) for line in (root / 'client/count-batch001.jsonl').read_text().splitlines()]
accepted = [Path(row['path']).name for row in events if row['kind'] == 'native']
for name in accepted:
    path = root / 'client' / name
    sample = json.loads(path.read_text())
    field = sample['native_f32']
    for name in ('resource_raw_before_hex', 'resource_raw_after_hex'):
        raw = bytes.fromhex(sample[name])
        assert len(raw) == 1124
        assert int.from_bytes(raw[0:4], 'big') == 0x80d5e2b8
        assert raw[0x110] == field['phase']
        assert raw[0x13c] == field['show_timer']
        assert int.from_bytes(raw[0x3d0:0x3d4], 'big') == int(field['group_mask_hex'], 16)
        assert int.from_bytes(raw[0x3d4:0x3d8], 'big') == field['objective_count_raw']
    native.append(dict(path=path.name, sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                       lifetime=sample['lifetime'], entry=sample['entry'],
                       phase=field['phase'], count=field['objective_count_signed']))
assert len(native) == 17
assert len({json.dumps(row['lifetime'], sort_keys=True) for row in native}) == 1
assert len({json.dumps(row['entry'], sort_keys=True) for row in native}) == 1
result = dict(id='P09-count-wire-native-proof007', status='PASS technical joins; visible review remains',
              writes=proof, native=native, authority_siblings_held=True,
              exact_original_cleanup=True, native_atomic=False,
              trace_sha256=hashlib.sha256((root / 'prefix.jsonl').read_bytes()).hexdigest(),
              receipt_sha256=hashlib.sha256((root / 'receipts.jsonl').read_bytes()).hexdigest(),
              limits='Full native resource includes normal runtime words. Wire sibling equality applies to authority records; visual timing is screenshot/recording precision.')
with output.open('x') as stream:
    json.dump(result, stream, indent=2)
print(json.dumps(dict(path=str(output), writes=len(proof), native=len(native),
                      phases=[row['phase'] for row in proof], counts=[row['count'] for row in proof])))
