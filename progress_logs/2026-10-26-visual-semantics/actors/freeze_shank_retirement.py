#!/usr/bin/env python3
"""Seal a stopped, ordinary-damage lifecycle observation without inferred death."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys

ROOT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001')
SOURCE = Path('/tmp/d1-visual-semantics-20261026/source')
sys.path.insert(0, str(SOURCE / 'tools'))
from analyze_story_sensors import frames, sensor_records
from analyze_collection_trial import incident
from audit_combat_checkpoint import combat_report
from diff_bap_capture import load_frames
from offline_actor_record import decode_actor_record
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def save(path, value):
    with path.open('x') as stream:
        json.dump(value, stream, indent=2)
        stream.write('\n')


out = ROOT / 'bundles/b8-shank-retirement002'
probe = ROOT / 'probe/b8-shank-retirement002'
source = ROOT / 'server/traces-build8-retirement002/decrypted_bap.jsonl'
trace = out / 'trace-snapshot.jsonl'
shutil.copyfile(source, trace)
assert digest(source) == digest(trace) and trace.read_bytes().endswith(b'\n')
closed = json.loads((probe / 'closure.json').read_text())
assert digest(source) == closed['trace_sha256']
context = json.loads((probe / 'context.json').read_text())
decoded = json.loads((out / 'decoded-c06.json').read_text())
selected = [row for row in decoded['changes'] if row['record']['sensor']['index'] == 28]
grouped = {}
for row in selected:
    grouped.setdefault(row['line'], []).append(row)
original_c06 = [dict(line=line, original_frame=json.loads(text), decoded_records=grouped[line])
                for line, text in enumerate(trace.read_text().splitlines(), 1) if line in grouped]
save(out / 'original-c06.json', original_c06)
s05, c12 = [], []
for connection, frame in frames(trace):
    if connection != 1 or len(frame['payload_hex']) < 42:
        continue
    packet = bytes.fromhex(frame['payload_hex'])
    kind = int.from_bytes(packet[9:13], 'big')
    if frame['id'] == 8 and frame['direction'] == 'client_to_server' and kind == 0x12:
        c12.append(dict(connection=connection, original_frame=frame, incident=incident(packet[21:])))
    if frame['id'] == 9 and frame['direction'] == 'server_to_client' and kind == 5:
        stream = sensor_records(packet[17:], True)
        for record in stream['records']:
            if record['key'] == '4c63792c' and record['variant'] in (1, 2):
                item = dict(connection=connection, original_frame=frame, epoch=stream['epoch'],
                            sensor_sequence=stream['sequence'], record=record,
                            selected_response_body_hex=packet[17:].hex())
                if record['variant'] == 2:
                    item['decoded'] = decode_actor_record(record)
                s05.append(item)
save(out / 'original-s05.json', s05)
save(out / 'original-c12.json', c12)
elf = Path('/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf')
assert digest(elf) == '81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c'
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
combat = []
for frame in load_frames(trace):
    if frame.conn_index == 1 and frame.id == 8 and int.from_bytes(frame.payload[9:13], 'big') == 0x12:
        event = incident(frame.payload[21:])
        if 606 in event['events']:
            combat.append(combat_report(native, frame, event))
save(out / 'native-combat-candidates.json', dict(elf_sha256=digest(elf), reports=combat,
    limit='Exact descriptor consumption is compatibility evidence; event/actor identity needs the independent source/controller join. C12 carries no full allocation generation.'))
catalog = json.loads((SOURCE / 'v2/internal/bap/content/devils-lair_sensor_catalog.json').read_text())
schemas = {}
for scene in catalog['scenario']['scenes']:
    for sensor in scene['sensors']:
        if sensor['sense_schema']:
            value = int(sensor['sense_schema'], 16)
            assert schemas.setdefault(sensor['variant'], value) == value
native_c06 = []
for row in original_c06:
    frame = row['original_frame']; packet = bytes.fromhex(frame['payload_hex'])
    assert frame['id'] == 8 and int.from_bytes(packet[9:13], 'big') == 6 and packet[17:21] == bytes(4)
    bits = Bits(packet[21:]); prefix = bits.u(10); records = []
    while bits.u(1):
        key, family, index = f'{bits.u(32):08x}', bits.u(7)-1, bits.u(16)-32768
        assert bits.u(1)
        start = bits.pos; fields = native.read(bits, schemas[family]); end = bits.pos
        records.append(dict(key=key, family=family, index=index, schema=f'{schemas[family]:08x}',
                            start_bit=start, end_bit=end, fields=fields, sequence=bits.u(32)))
    tail = len(bits.data)*8-bits.pos
    assert tail <= 7 and bits.u(tail) == 0
    native_c06.append(dict(frame=frame['frame_order'], prefix=prefix, records=records, all_bits_consumed=True))
save(out / 'native-c06.json', dict(elf_sha256=digest(elf), schema_f2='808005d9', frames=native_c06))
receipts = [json.loads(line) for line in (ROOT / 'probe/receipts.jsonl').read_text().splitlines()]
save(out / 'source-fixture-receipts.json', [row for row in receipts if row.get('case_id', '').startswith('RET2-')])
save(out / 'manifest.json', dict(case_id='actors::runtime.f2.retired_lifecycle_observation',
    canonical_case='actors::dynamic.actor.retired', status='observation_pending_root_review',
    native_field=10, native_controller_offset='0x14c', native_bound_handle_offset='0x174',
    source_trace=str(source), trace_sha256=digest(trace), trace_bytes=trace.stat().st_size,
    session=context['session'], admission=context['admission'], pid=context['pid'],
    guardian=context['guardian'], original_binding=context['binding'],
    control='Source28 enabled in a disclosed eight-controller disabled fixture; held generation1. Valid starter rifle and ordinary controller attacks, with guarded camera aim only. No vitality/sensor/counter writes, no Restart/new life.',
    actual_input='Initial 1.5 s request fired three rounds (25 to22); one same-life continuation requested4 s and fired three more (22 to19), then the existing helper stopped/cleared on target lifecycle change.',
    observation='Lone Shank receives ordinary hits and collapses; the subsequent controller is explicitly unbound with retired1. Full original video, exact bound identity before damage, C12 and sparse C06 are retained separately.',
    limit='Observational lifecycle association in one fixed Shank. Does not establish retired as a death-only flag, universal corpse/removal timing, isolated death causality, respawn/revive, shield or a replacement incarnation. Broad render artifacts and incoming player damage are visible and excluded.',
    original_c06_frames=len(original_c06), original_s05_records=len(s05), original_c12_frames=len(c12),
    patch_manifest='progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json'))
paths = [x for x in out.iterdir() if x.is_file()]
paths += [x for x in probe.rglob('*') if x.is_file()]
for name in ('retirement002-aim-alive', 'retirement002-ordinary-burst', 'retirement002-continuation'):
    paths += [x for x in (ROOT / 'aim' / name).rglob('*') if x.is_file()]
paths += [ROOT / 'tools' / name for name in ('run_shank_retirement_retry.py', 'run_retirement_retry_entry.py',
          'fixed_actor_snapshot.py', 'read_shank_generations.py', 'shank-controller-source-roster.json')]
ledger = [dict(path=str(path.relative_to(ROOT)), bytes=path.stat().st_size, sha256=digest(path)) for path in sorted(set(paths))]
save(out / 'artifact-hashes.json', ledger)
print(json.dumps(dict(bundle=str(out), artifacts=len(ledger), manifest_sha256=digest(out/'manifest.json'),
                      ledger_sha256=digest(out/'artifact-hashes.json'), c06=len(original_c06), c12=len(c12), combat=combat),indent=2))
