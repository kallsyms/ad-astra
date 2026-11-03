#!/usr/bin/env python3
"""Read the closed source025 trace; preserve actual records and writer joins."""
from pathlib import Path
import hashlib
import json
import sys

TOOLS = Path('/tmp/d1-visual-semantics-20261026/presentation-mask-source/tools')
sys.path.insert(0, str(TOOLS))
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

ROOT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/closed-source-025')
ELF = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
OUTPUT = ROOT / 'actual-wire-001.json'
assert not OUTPUT.exists()
reader = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
receipts = {}
for phase in ('B-null', 'A-restore'):
    case = 'P09-SOURCE-025-' + phase
    receipt = json.loads((ROOT / 'probe' / (case + '-result.json')).read_text())
    row = receipt['actual_generated_row']
    assert receipt['actual_whole_write_committed']
    body = bytes.fromhex(row['body_hex'])
    assert hashlib.sha256(body).hexdigest() == row['body_sha256']
    receipts[row['body_sha256']] = (case, receipt)


def flatten(fields, prefix=''):
    result = {}
    for field in fields:
        path = prefix + '/' + field['offset']
        value = field['value']
        if isinstance(value, list):
            if value and isinstance(value[0], list):
                for index, entry in enumerate(value):
                    result.update(flatten(entry, path + '/' + str(index)))
            else:
                result.update(flatten(value, path))
        else:
            result[path] = dict(present=field['present'], value=value)
    return result


records = []
joined = []
for connection, frame in frames(ROOT / 'decrypted_bap.jsonl'):
    packet = bytes.fromhex(frame.get('payload_hex', ''))
    if frame['direction'] != 'server_to_client' or frame['id'] != 9 or len(packet) < 17:
        continue
    if int.from_bytes(packet[9:13], 'big') != 5:
        continue
    body = packet[17:]
    body_sha = hashlib.sha256(body).hexdigest()
    parsed = sensor_records(body, include_payload=True)
    for record in parsed['records']:
        if (record['key'], record['variant'], record['index']) != ('25211add', 32, 0):
            continue
        raw = bytes.fromhex(record['payload_hex'])
        bits = Bits(raw)
        reset, authority_present = bits.u(1), bits.u(1)
        if not authority_present:
            continue
        fields = reader.read(bits, 0x80802a1b)
        assert bits.pos == record['bits'], (bits.pos, record['bits'])
        flat = flatten(fields)
        mask = flat['/2c0']
        source = dict(Registry=flat['/38/0']['value'], Family=flat['/38/4']['value']-1, Index=flat['/38/6']['value']-32768)
        entry = dict(connection=connection, frame=frame['frame_order'], time=frame['frame_ts'],
                     epoch=parsed['epoch'], sequence=parsed['sequence'],
                     packet_sha256=hashlib.sha256(packet).hexdigest(), body_sha256=body_sha,
                     record=record, schema='80802a1b', schema_start_bit=2,
                     schema_end_bit=bits.pos, reset=reset, authority=authority_present,
                     mask=(mask['value'] ^ 0x80000000) if mask['present'] else None, progress_source=source,
                     decoded_fields=fields, flat=flat)
        records.append(entry)
        if body_sha in receipts:
            case, receipt = receipts[body_sha]
            assert body.hex() == receipt['actual_generated_row']['body_hex']
            entry['case_id'] = case
            entry['writer_completed_unix_milli'] = receipt['time_unix_milli']
            entry['guard_deadline_unix_milli'] = receipt['intent']['deadline']
            entry['normal_generated_to_after_delta'] = {
                key: [receipt['intent']['normal_generated'][key], receipt['intent']['after'][key]]
                for key in receipt['intent']['normal_generated']
                if receipt['intent']['normal_generated'][key] != receipt['intent']['after'][key]
            }
            joined.append(entry)

assert [row['case_id'] for row in joined] == [
    'P09-SOURCE-025-B-null', 'P09-SOURCE-025-A-restore']
assert [row['mask'] for row in joined] == [1, 1]
assert [row['progress_source'] for row in joined] == [dict(Registry=0x811c9dc5,Family=-1,Index=-1),dict(Registry=0x25211add,Family=4,Index=41)]
for index, entry in enumerate(joined):
    if index:
        previous = joined[index - 1]['flat']
        entry['native_delta_from_previous_publication'] = {
            path: [previous.get(path), entry['flat'].get(path)]
            for path in sorted(previous.keys() | entry['flat'].keys())
            if previous.get(path) != entry['flat'].get(path)
        }

for entry in joined:
    previous = max((row for row in records if row['connection'] == entry['connection'] and row['frame'] < entry['frame']), key=lambda row: row['frame'])
    entry['prior_native_frame'] = previous['frame']
    entry['native_delta_from_prior_record'] = {
        path: [previous['flat'].get(path), entry['flat'].get(path)]
        for path in sorted(previous['flat'].keys() | entry['flat'].keys())
        if previous['flat'].get(path) != entry['flat'].get(path)
    }

trace = ROOT / 'decrypted_bap.jsonl'
result = dict(trace=str(trace), trace_bytes=trace.stat().st_size,
              trace_sha256=hashlib.sha256(trace.read_bytes()).hexdigest(),
              native_elf_sha256=hashlib.sha256(ELF.read_bytes()).hexdigest(),
              hash_convention='packet/body SHA hashes ordinary bytes; record.payload_hex is left-aligned; record.sha256 hashes right-aligned integer bytes',
              all_matching_records=records, exact_writer_joins=joined)
with OUTPUT.open('x') as stream:
    json.dump(result, stream, indent=2)
    stream.write('\n')
print(json.dumps(dict(path=str(OUTPUT), sha256=hashlib.sha256(OUTPUT.read_bytes()).hexdigest(),
                      records=len(records), joins=[dict(case_id=x['case_id'], connection=x['connection'], frame=x['frame'], mask=x['mask'],
                                                      delta=x.get('native_delta_from_previous_publication')) for x in joined])))
