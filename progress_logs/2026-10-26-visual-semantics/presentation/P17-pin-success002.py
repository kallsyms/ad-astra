#!/usr/bin/env python3
"""Decode complete actual Entry.Team writes with the independent native schema."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys

sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/source/tools')
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

BASE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/entry-team001/runtime001/attempt002')
ELF = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
assert hashlib.sha256(ELF.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))


def decode(blob, length):
    bits = Bits(blob)
    flags = [bits.u(1), bits.u(1)]
    fields = native.read(bits, 0x808008D0)
    assert bits.pos == length, (bits.pos, length)
    return {'flags': flags, 'fields': fields}


def active(fields, offset):
    field, = [row for row in fields if row['offset'] == offset]
    assert field['present']
    return field['value']


def entries(decoded):
    wrapper = active(decoded['fields'], '4438')
    count = active(wrapper, '0')
    rows = active(wrapper, '4')
    assert len(rows) == count
    fields, array = native.layout(0x8080099A)
    team, = [field for field in fields if field.object_offset == 0xC]
    assert team.aux0 == 3 and team.bit_width == 6
    # Native schema logical offsets differ from the aligned authority layout.
    return [{'raw_key': active(row[0]['value'], '0'),
             'character': active(row[0]['value'], '4'),
             'Team': active(row[0]['value'], 'c') - team.aux0} for row in rows]


events = [json.loads(line) for line in (BASE / 'probe/host-batch.jsonl').read_text().splitlines()]
end = max(row['capture_finished_unix'] for row in events if row['kind'] == 'capture' and row['label'] == 'cleanup-playing')
lines = []
for line in (BASE / 'server/trace002/decrypted_bap.jsonl').read_bytes().splitlines(keepends=True):
    row = json.loads(line)
    if row.get('kind') == 'bap_frame' and row['frame_ts'] > end:
        break
    lines.append(line)
prefix = BASE / 'server/through-cleanup002.jsonl'
if prefix.exists():
    assert prefix.read_bytes() == b''.join(lines), 'Preserve the exact already bounded trace'
else:
    prefix.open('xb').write(b''.join(lines))
records = []
for connection, frame in frames(prefix):
    packet = bytes.fromhex(frame['payload_hex'])
    if connection != 1 or frame['id'] != 9 or len(packet) < 17 or int.from_bytes(packet[9:13], 'big') != 5:
        continue
    envelope = sensor_records(packet[17:], include_payload=True)
    for record in envelope['records']:
        if (record['key'], record['variant'], record['index']) == ('c2dacaf7', 15, 1):
            records.append({'connection': connection, 'frame': frame['frame_order'], 'context': frame['context'],
                            'time_unix': frame['frame_ts'], 'sequence': envelope['sequence'], 'epoch': envelope['epoch'],
                            'record': record, 'decoded': decode(bytes.fromhex(record['payload_hex']), record['bits'])})
receipts = [json.loads(line) for line in (BASE / 'probe/receipts.jsonl').read_text().splitlines()]
writes = [row for row in receipts if row['status'] == 'written']
assert len(writes) == 4
joined = []
for receipt, expected in zip(writes, (16, 17, 16, None)):
    result = receipt['result']
    actual, = [row for row in records if row['context'] == result['response_context_after'] and row['sequence'] == result['sensor_sequence_after']]
    assert actual['decoded'] == decode(bytes.fromhex(result['committed_record_hex']), result['committed_record_bits'])
    expected_entries = [] if expected is None else [{'raw_key': 0x1333F055, 'character': 0, 'Team': expected}]
    assert entries(actual['decoded']) == expected_entries
    joined.append({'case_id': receipt['case_id'], 'receipt': receipt, 'whole_wire_record': actual,
                   'independent_active_entries': expected_entries})
selected = []
for label in ('original-playing', 'pre-setup', 'A', 'B', 'A2', 'cleanup'):
    path = BASE / 'native' / (label + '-01.json')
    row = json.loads(path.read_text())
    selected.append({'label': label, 'path': str(path), 'sha256': hashlib.sha256(path.read_bytes()).hexdigest(),
                     **{key: row[key] for key in ('pid', 'process_start_ticks', 'entries', 'hud_bonus_rows',
                        'F15_native_hex', 'F15_dirty_flag', 'configuration', 'actual_local_metadata_Team')}})
assert all(row['actual_local_metadata_Team'] == 16 for row in selected)
assert selected[-1]['entries'] == [] and selected[-1]['hud_bonus_rows'] == []
comparisons = []
first = bytes.fromhex(selected[2]['F15_native_hex'])
for row in selected[3:5]:
    other = bytes.fromhex(row['F15_native_hex'])
    changed = [i for i, (left, right) in enumerate(zip(first, other)) if left != right]
    assert len(first) == len(other)
    assert set(changed) <= {8 + 0x4448, *range(8 + 0x4460, 8 + 0x4464)}
    comparisons.append({'label': row['label'], 'full_bytes': len(first), 'changed_offsets': changed})
captures = [row for row in events if row['kind'] == 'capture']
for row in captures:
    assert hashlib.sha256(Path(row['path']).read_bytes()).hexdigest() == row['sha256']
for label, before, after in [('A-friendly', writes[0], writes[1]), ('B-other', writes[1], writes[2]), ('A2-friendly', writes[2], writes[3])]:
    capture, = [row for row in captures if row['label'] == label]
    assert before['finished_unix_milli'] / 1000 <= capture['capture_started_unix']
    assert capture['capture_finished_unix'] <= after['started_unix_milli'] / 1000
containers = []
for name in ('d1-presentation-entry001-client', 'd1-presentation-entry002-server'):
    row = json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]
    assert not row['State']['Running'] and row['State']['Pid'] == 0
    containers.append({'name': name, 'id': row['Id'], 'status': row['State']['Status'], 'pid': row['State']['Pid']})
video = BASE / 'client/EntryTeam002-original.mp4'
media = {'path': str(video), 'bytes': video.stat().st_size, 'sha256': hashlib.sha256(video.read_bytes()).hexdigest(),
         'ffprobe': json.loads(subprocess.check_output([
             'docker', 'run', '--rm', '--network', 'none', '--cpus', '1', '--memory', '512m',
             '--mount', 'type=bind,source=' + str(BASE) + ',target=/input,readonly',
             '--entrypoint', 'ffprobe',
             'sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328',
             '-v', 'error', '-show_format', '-show_streams', '-of', 'json', '/input/client/' + video.name]))}
output = {'id': 'P17-Entry-Team-success-wire-native002', 'elf_sha256': hashlib.sha256(ELF.read_bytes()).hexdigest(),
          'full_writes': joined, 'all_full_F15_records': len(records), 'selected_native': selected,
          'full_native_comparisons': comparisons, 'selected_originals': captures,
          'prefix': str(prefix), 'prefix_sha256': hashlib.sha256(prefix.read_bytes()).hexdigest(),
          'video': media, 'closed_owned_runtime': containers,
          'cleanup': 'Original explicit empty active Entries and HUD model restored; ordinary clock retained; inactive tail bytes not rolled back',
          'limits': 'Private synthetic Restoration admission of Anomaly128/Salvage96; no earned bonus, completion, rewards or production PvP claim'}
(BASE / 'preflight/full-wire-native-proof002.json').open('x').write(json.dumps(output, indent=2) + '\n')
print(json.dumps({'writes': len(writes), 'full_F15_records': len(records), 'native_samples': len(selected),
                  'cleanup': output['cleanup'], 'video_sha256': media['sha256']}))
