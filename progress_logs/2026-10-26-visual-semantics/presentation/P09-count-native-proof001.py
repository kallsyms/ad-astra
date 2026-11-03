#!/usr/bin/env python3
"""Decode actual Count writer bodies/envelopes with the pristine native schema."""
import base64
import copy
import hashlib
import json
from pathlib import Path
import re
import sys

ROOT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/P09-count-preparation001')
sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/source/tools')
from analyze_story_sensors import sensor_records
from verify_bubble_roundtrip import Bits
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader

log = ROOT / 'focused004.jsonl'
events = [json.loads(line) for line in log.read_text().splitlines()]
assert events[-1]['Action'] == 'pass'
# Go test -json may split one long t.Log line across multiple Output events.
# Reassemble exact returned bytes, never reconstruct the result DTO.
output = ''.join(row.get('Output', '') for row in events)
wire, envelopes = {}, {}
for line in output.splitlines():
    match = re.search(r'COUNT_WIRE leg=(paired-[0-7]) body_hex=([0-9a-f]+) record_bits=(\d+) record_hex=([0-9a-f]+)', line)
    if match:
        leg, body, bits, payload = match.groups()
        assert leg not in wire
        wire[leg] = (bytes.fromhex(body), int(bits), bytes.fromhex(payload))
    marker = 'COUNT_ENVELOPE '
    if marker in line:
        raw = line.split(marker, 1)[1]
        row = json.loads(raw)
        assert row['status'] == 'completed' and row['case_id'] not in envelopes
        envelopes[row['case_id']] = (raw, row)
assert len(wire) == len(envelopes) == 8
elf = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
assert hashlib.sha256(elf.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
proof = []
held = None
original = None
for index, (phase, count) in enumerate([(1,1),(3,1),(1,3),(3,3),(1,1),(3,1),(1,0),(3,0)]):
    leg = f'paired-{index}'
    body, expected_bits, expected_payload = wire[leg]
    raw, envelope = envelopes[leg]
    result = envelope['result']
    rows = result['rows']
    assert len(rows) == 1
    # Consume exact json.Marshal([]byte) base64 shape from the actual Go map.
    encoded = rows[0]['Body']
    assert isinstance(encoded, str) and len(encoded) < 16384
    assert base64.b64decode(encoded, validate=True) == body
    records = sensor_records(body, include_payload=True)['records']
    assert len(records) == 1
    record = records[0]
    assert (record['key'], record['variant'], record['index']) == ('25211add',32,0)
    payload = bytes.fromhex(record['payload_hex'])
    assert record['bits'] == expected_bits and payload == expected_payload
    bits = Bits(payload)
    assert bits.u(1) == 0 and bits.u(1) == 1
    fields = native.read(bits, 0x80802a1b)
    assert bits.pos == record['bits']
    values = {field['offset']:field for field in fields}
    assert values['0']['present'] and values['0']['value'] == phase+1
    assert values['2c4']['present'] and values['2c4']['value'] == 0x80000000+count
    siblings = [field for field in fields if field['offset'] not in ('0','2c4')]
    if held is None: held = copy.deepcopy(siblings)
    assert siblings == held, (leg,'native sibling changed')
    prepared = result['prepared']
    assert prepared['Phase'] == phase and prepared['Unknown2C4'] == count
    if original is None: original = result['original']
    assert result['original'] == original
    expected = copy.deepcopy(original)
    expected['Phase'], expected['Unknown2C4'] = phase, count
    assert prepared == expected
    if index == 7: assert prepared == original
    proof.append(dict(leg=leg,phase=phase,count=count,record_bits=record['bits'],
      body_sha256=hashlib.sha256(body).hexdigest(),payload_sha256=hashlib.sha256(payload).hexdigest(),
      fields=fields))
(ROOT/'actual-envelopes004.jsonl').write_text(''.join(envelopes[f'paired-{i}'][0]+'\n' for i in range(8)))
result = dict(id='P09-count-native-proof001',status='PASS',source_log=str(log),
 source_log_sha256=hashlib.sha256(log.read_bytes()).hexdigest(), records=proof,
 native_siblings_held=True,whole_original_cleanup=True,
 note='Offline actual typed writer/native schema and returned Go envelopes only; no live UI/latch/name acceptance.')
(ROOT/'native-proof004.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(dict(status='PASS',records=len(proof),bits=[r['record_bits'] for r in proof],
 envelopes_sha256=hashlib.sha256((ROOT/'actual-envelopes004.jsonl').read_bytes()).hexdigest(),
 proof_sha256=hashlib.sha256((ROOT/'native-proof004.json').read_bytes()).hexdigest())))
