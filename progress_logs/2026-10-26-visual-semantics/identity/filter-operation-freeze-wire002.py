#!/usr/bin/env python3
"""Join closed F33 trial receipts to original native-decoded S05 publications."""
import copy
import hashlib
import json
from pathlib import Path
import sys

ROOT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/identity/trial-001/cases/filter-operation-002')
OUT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/identity/filter-operation-analysis002')
sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/source/tools')
from analyze_story_sensors import frames, sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def load(path):
    return json.loads(path.read_text())


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def field(fields, offset):
    value, = [row for row in fields if row['offset'] == offset]
    assert value['present']
    return value['value']


def save(name, value):
    with (OUT / name).open('x') as stream:
        json.dump(value, stream, indent=2); stream.write('\n')


OUT.mkdir(exist_ok=False)
for row in load(ROOT / 'manifest.json')['files']:
    assert sha(ROOT / row['file']) == row['sha256'], row['file']
closure = load(ROOT / 'closure-receipt002.json')
assert set(closure['container_states'].values()) == {'exited'}
assert sha(ROOT / 'original-trace.jsonl') == closure['trace_sha256']
elf = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
assert sha(elf) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
labels = ['setup-player-include', 'A-include', 'B-remove', 'A2-include', 'cleanup-authored-original']
receipts = [load(ROOT / 'case001' / (label + '-receipt.json')) for label in labels]
assert all(row['status'] == 'written' for row in receipts)
all_publications = []
for connection, frame in frames(ROOT / 'original-trace.jsonl'):
    packet = bytes.fromhex(frame['payload_hex'])
    if (frame['direction'] != 'server_to_client' or frame['id'] != 9
            or len(packet) < 17 or int.from_bytes(packet[9:13], 'big') != 5):
        continue
    stream = sensor_records(packet[17:], True)
    target = [r for r in stream['records'] if (r['key'], r['variant'], r['index']) == ('4c63792c', 33, 67)]
    if not target:
        continue
    record, = target
    all_publications.append(dict(connection=connection, original_frame=frame, stream=stream, target=record))
save('all-original-F33-publications.json', all_publications)
joins = []
for label, receipt in zip(labels, receipts):
    result = receipt['result']
    publication, = [row for row in all_publications
                   if row['stream']['sequence'] == result['sensor_sequence_after'] and row['stream']['epoch'] == result['epoch']]
    record = publication['target']
    assert record['bits'] == result['retained_record_bits'] and record['payload_hex'] == result['retained_record_hex']
    assert all(row['variant'] in (15, 33) for row in publication['stream']['records'])
    bits = Bits(bytes.fromhex(record['payload_hex']))
    assert (bits.u(1), bits.u(1)) == (1, 1)
    fields = native.read(bits, 0x80800750)
    assert bits.pos == record['bits']
    vector = field(fields, '0')
    entries = [field(entry, '30') for entry in field(vector, '10')]
    assert field(vector, '0') == len(entries) in (1, 2)
    assert entries[0]['handle'] == '80800952'
    assert field(entries[0]['fields'], '0') == 1 and field(entries[0]['fields'], '4') == 0x1C450A3D
    operation = None
    if len(entries) == 2:
        assert entries[1]['handle'] == '808008f2'
        operation = field(entries[1]['fields'], '0') - 1
    joins.append(dict(label=label, request_sha256=receipt['request_sha256'],
                      request=receipt['request'], receipt_sha256=sha(ROOT / 'case001' / (label + '-receipt.json')),
                      server_started=receipt['started_unix_milli'], server_finished=receipt['finished_unix_milli'],
                      publication=publication, native_fields=fields, operation=operation))
assert [r['operation'] for r in joins] == [0, 0, 1, 0, None]
a, b, restored = [bytes.fromhex(joins[i]['publication']['target']['payload_hex']) for i in (1, 2, 3)]
changed = [bit for bit in range(108) if ((a[bit // 8] ^ b[bit // 8]) >> (7 - bit % 8)) & 1]
assert changed == [106, 107] and a == restored
originals = [row for row in all_publications if row['target']['payload_hex'] == joins[-1]['publication']['target']['payload_hex']]
assert len(originals) >= 2
baseline = load(ROOT / 'case001/capture-original-receipt.json')['result']['baseline']
assert receipts[-1]['result']['committed'] == baseline['filter']
assert all(receipt['result']['before'][key] == baseline[key] for receipt in receipts for key in ('retained', 'effective', 'console'))
expected = copy.deepcopy(receipts[1]['result']['committed']); expected['Predicates'][1]['Operation'] = 1
assert expected == receipts[2]['result']['committed']
assert receipts[1]['result']['committed'] == receipts[3]['result']['committed']
save('original-wire-native-joins.json', dict(ELF_sha256=sha(elf), joins=joins,
     measured_changed_bits=changed, exact_scaffold_restore=True, authored_original_restore_matches_initial=True,
     initial_original_frames=[r['original_frame']['frame_order'] for r in originals],
     native_schema_path='80800750 /0 nested808042e0 /10 entries, entry /30 tagged808043f9 ->Player808008f2 /0 encoded bias+1; firstHash80800952 /0=1,/4=1c450a3d',
     full_player_console_unchanged=True))
held = None
phases, caches = [], {}
for label in ['Q-original', 'S-setup-include', 'A-include', 'B-remove', 'A2-include', 'Z-authored-original']:
    for boundary in ['before', 'after']:
        directory = ROOT / 'case001' / label
        c, p, f = [load(directory / (boundary + '-' + name + '.json')) for name in ('console', 'player', 'filter')]
        assert all(v['qualified'] for v in (c, p, f))
        current = dict(console=c['controller'], component=c['component_handle'], reference=c['native_filter'],
                       player=p['native'], candidates=f['native']['player'], selectors=f['native']['selectors'],
                       pose={key:p['player'][key] for key in ('position', 'angles', 'quaternion')})
        if held is None: held = current
        assert held == current
        assert all(v['player'][key] == held['pose'][key] and v['player_after'][key] == held['pose'][key]
                   for v in (c, p) for key in held['pose'])
        if boundary == 'before': caches[label] = f['native']['filter']['cache_words']
    phases.append(dict(label=label, image='case001/' + label + '/original.png', image_sha256=sha(directory / 'original.png'),
                       count=f['native']['filter']['count'], operation=f['native']['filter']['operation']))
cache_changed = [i for i, (x, y) in enumerate(zip(caches['A-include'], caches['B-remove'])) if x != y]
assert cache_changed == [20] and caches['A-include'] == caches['A2-include']
save('native-bracket-summary.json', dict(observations=36, phases=phases, held=held,
     measured_cache_word_indices=cache_changed, cache_word20_A=caches['A-include'][20], cache_word20_B=caches['B-remove'][20],
     exact_scaffold_cache_restore=True, full_original_cache_restore=caches['Q-original'] == caches['Z-authored-original'],
     visual_scope='Original PNGs require independent review. B right-side rendering rectangle is unrelated observer limitation; prompt region is separate.'))
rows=[dict(file=str(p.relative_to(OUT)),bytes=p.stat().st_size,sha256=sha(p)) for p in sorted(OUT.iterdir()) if p.is_file()]
save('manifest.json',dict(frozen_case=str(ROOT),case_manifest_sha256=sha(ROOT/'manifest.json'),artifacts=rows))
print(json.dumps(dict(frames=[r['publication']['original_frame']['frame_order'] for r in joins],
    connections=[r['publication']['connection'] for r in joins],operations=[r['operation'] for r in joins],
    changed_bits=changed,cache_changed_word=cache_changed,manifest_sha256=sha(OUT/'manifest.json'))))
