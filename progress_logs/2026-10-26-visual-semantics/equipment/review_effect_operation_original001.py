#!/usr/bin/env python3
"""Read-only independent review of the completed Operation originals."""
import copy
import hashlib
import json
from pathlib import Path
import sys

ROOT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/actors/trial-001')
BUNDLE = ROOT / 'bundles/effect-operation001-final001'
CASE = ROOT / 'probe/effect-operation001/case002'
ELF = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/source/tools')
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def field(rows, offset):
    row, = [value for value in rows if value['offset'] == offset]
    assert row['present']
    return row['value']


def clean_volume(value):
    value = copy.deepcopy(value)
    for side in ('before', 'after'):
        value[side].pop('membership', None)
    return value


assert sha(ELF) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
ledger_path = BUNDLE / 'artifact-hashes.json'
assert sha(ledger_path) == 'd4ab906a550ecf68125d4e0094c358f07e84e67e07bcb597832239e6751b9c7c'
ledger = json.loads(ledger_path.read_text())
ledger_rows = {row['path']: row for row in ledger['files']}
checked = []


def original(path):
    key = str(path.relative_to(ROOT))
    row = ledger_rows[key]
    assert path.stat().st_size == row['bytes'] and sha(path) == row['sha256'], key
    checked.append(key)
    return json.loads(path.read_text())


trace = ROOT / 'server/traces-effect-operation001/decrypted_bap.jsonl'
assert sha(trace) == 'b34ac26bdc22cd90289081a7d6070467f320fe6cb2bc9561666138a528017603'
reader = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
decoded, all_records = [], []
for line in trace.read_text().splitlines():
    frame = json.loads(line)
    if (frame.get('kind'), frame.get('direction'), frame.get('id')) != ('bap_frame', 'server_to_client', 9):
        continue
    packet = bytes.fromhex(frame['payload_hex'])
    if len(packet) < 17 or int.from_bytes(packet[9:13], 'big') != 5:
        continue
    stream = sensor_records(packet[17:], True)
    for record in stream['records']:
        all_records.append(dict(frame=frame['frame_order'], key=record['key'], family=record['variant'], index=record['index']))
        if (record['key'], record['variant'], record['index']) != ('f72adf7f', 33, 94):
            continue
        raw = bytes.fromhex(record['payload_hex'])
        bits = Bits(raw)
        reset, present = bits.u(1), bits.u(1)
        fields = reader.read(bits, 0x80800750) if present else None
        # F33 has no sensed schema, so no sensed-presence bit is serialized.
        assert bits.pos == record['bits']
        assert all(not ((raw[i//8] >> (7-i%8)) & 1) for i in range(bits.pos, len(raw)*8))
        row = dict(frame=frame['frame_order'], time=frame['frame_ts'], sequence=stream['sequence'], epoch=stream['epoch'],
                   reset=reset, present=present, authority=fields, record=record)
        if present:
            outer = field(fields, '0')
            count = field(outer, '0')
            predicates = [field(value, '30') for value in field(outer, '10')]
            assert count == len(predicates) and count in (2, 3)
            assert predicates[0] == dict(selector_present=True, handle='808008f2', fields=[dict(offset='0', present=True, value=1)])
            assert predicates[1]['handle'] == '8080046e' and predicates[1]['selector_present']
            prefix = predicates[1]['fields']
            assert field(prefix, '0') == 2 and field(prefix, '1') == 0
            reference = field(prefix, '4')
            assert [field(reference, '0'), field(reference, '4')-1, field(reference, '6')-32768] == [0x446cbbee, 58, 7]
            operation = identifier = None
            if count == 3:
                assert predicates[2]['selector_present'] and predicates[2]['handle'] == '80800623'
                operation = field(predicates[2]['fields'], '0')-1
                identifier = field(predicates[2]['fields'], '4')
                assert operation in (0, 1) and identifier == 0xe40065e2
            row.update(count=count, operation=operation, identifier=identifier)
        decoded.append(row)
by_frame = {row['frame']:row for row in decoded}
legs = [(2512,'setup-fixed-Include-e400',0), (2582,'A-Include-control',0),
        (2602,'B-Exclude',1), (2619,'C-Include-restored',0), (2636,'cleanup-authored-original',None)]
identity = None
joins = []
for frame, label, operation in legs:
    receipt = original(CASE / (label+'-receipt.json'))
    result = receipt['result']
    current = {name:result[name] for name in ('session_id','catalog','activity','generation','occurrence','epoch','current','character_key')}
    if identity is None:
        identity = current
    assert current == identity and current['session_id'] == 'activity-ceeae34a-506c-4034-b070-68234fb1dd83'
    assert current['catalog'] == 'crotas-end' and current['current']['Index'] == 0 and current['character_key'] == '200000000ef35ec8'
    row = by_frame[frame]
    assert receipt['status'] == 'written' and receipt['binary_sha256'] == '70ca6be4da32cfc49c4ad2b8943eb752009d677d76a6cdb80335c83d9864ee4c'
    assert row['reset'] == row['present'] == 1 and row['operation'] == operation
    assert row['record']['payload_hex'] == result['retained_record_hex'] and row['record']['bits'] == result['retained_record_bits'] == (199 if operation is not None else 132)
    assert row['sequence'] == result['sensor_sequence_after'] and abs(row['time']*1000-receipt['finished_unix_milli']) < 1000
    joins.append(dict(frame=frame,label=label,bits=row['record']['bits'],operation=operation,identifier=row['identifier'],sequence=row['sequence']))
a,b,c = [by_frame[frame] for frame in (2582,2602,2619)]
assert a['authority'] == c['authority'] and a['record']['payload_hex'] == c['record']['payload_hex'] == by_frame[2512]['record']['payload_hex']
normalized = copy.deepcopy(b['authority'])
field(field(field(normalized,'0'),'10')[2],'30')['fields'][0]['value'] = 1
assert normalized == a['authority']
rawa, rawb = [bytes.fromhex(row['record']['payload_hex']) for row in (a,b)]
diff = [i for i in range(199) if ((rawa[i//8]^rawb[i//8]) >> (7-i%8)) & 1]
assert diff == [165,166]
prior = [row for row in decoded if row['frame'] < 2512 and row['present']]
assert prior and all(row['count'] == 2 for row in prior)
assert prior[-1]['record']['payload_hex'] == by_frame[2636]['record']['payload_hex']
assert not [row for row in all_records if 2512 <= row['frame'] <= 2636 and row['family'] in (12,24)]
assert [row['frame'] for row in decoded if 2512 <= row['frame'] <= 2636] == [2512,2582,2602,2619,2636]
summary = json.loads((BUNDLE/'native-summary.json').read_text())
baseline = original(CASE/'measured-baseline.json')
assert baseline['guardian'] == 1157333327 and (baseline['pid'],baseline['start_ticks']) == (138,477296868)
base_marker, = [r for r in baseline['eligible']['selected'] if r['identifier']==0xe40065e2 and r['source_handle']==0x8108e0f8]
static_marker_keys = ('object_handle','export','source_handle','source_offset','identifier','adjustment','code','toc')
base_marker_signature = {k:base_marker[k] for k in static_marker_keys}
base_pose = baseline['after']['player']
post_pose_count = 0
for row in summary['rows']:
    value = original(ROOT / row['path'])
    assert value['qualified'] and value['ready']
    assert (value['pid'],value['start_ticks'],value['guardian'],value['character'],value['current']) == (138,477296868,1157333327,'200000000ef35ec8',0)
    eligible = value['eligible']
    assert eligible['qualified'] and eligible['ready'] and eligible['native_exhausted'] and eligible['zero_absent']
    assert 0xe40065e2 in eligible['identifiers'] and 0 not in eligible['identifiers']
    assert eligible['context_before'] == eligible['context_after']
    context = eligible['context_after']
    assert context['process'] == [138,477296868] and context['guardian']==1157333327 and context['current']==0
    assert context == baseline['eligible']['context_after']
    marker, = [r for r in eligible['selected'] if r['identifier']==0xe40065e2 and r['source_handle']==0x8108e0f8]
    assert {k:marker[k] for k in static_marker_keys} == base_marker_signature
    assert marker['definition']['sha256'] == base_marker['definition']['sha256']
    assert {k:eligible['query'][k] for k in ('handle','guid')} == {k:baseline['eligible']['query'][k] for k in ('handle','guid')}
    assert value['effect_registration'] == baseline['effect_registration']
    for side in ('before','after'):
        observed = value[side]
        base = baseline['after']
        assert observed['guardian']==1157333327 and observed['current']==0
        for key in ('entries','candidates','player_authority','callbacks'):
            assert observed[key] == base[key], key
        assert observed['holder']['reference'] == [0xf72adf7f,33,94]
        assert observed['holder']['cache_words'] == base['holder']['cache_words']
        assert not observed['holder']['pending']
        assert observed['volume']['membership_stable']
        for before_after in ('before','after'):
            assert observed['volume'][before_after]['membership']['qualified'] and observed['volume'][before_after]['membership']['member']
        current_filter = observed['filter']
        assert not current_filter['pending']
        prefix = current_filter['predicates']
        assert prefix['count'] == (2 if value['original'] else 3)
        if not value['original']:
            assert prefix['identifier']==0xe40065e2 and prefix['third_operation']==value['expected_operation']
        held_cache = list(current_filter['cache_words'])
        base_cache = list(base['filter']['cache_words'])
        held_cache[0] = base_cache[0] = 2
        held_cache[28:40] = base_cache[28:40] = [0]*12
        assert held_cache == base_cache
        if value['time'] >= baseline['time']:
            for key in ('address','position','angles','quaternion'):
                assert observed['player'][key] == base_pose[key]
            if not value['original']:
                raw = list(current_filter['cache_words']); fixed = list(base['filter']['cache_words'])
                raw[32] &= 0x00ffffff; fixed[32] &= 0x00ffffff
                assert raw == fixed
            post_pose_count += 1
assert len(summary['rows']) == 40 and post_pose_count == 50
case1 = original(ROOT/'probe/effect-operation001/case001/setup-not-ready.json')
assert case1['status'] == 'setup_not_ready' and case1['runtime_preserved']
assert 'no field request' in case1['error']
assert case1['session'] != identity['session_id']
assert not list((ROOT/'probe/effect-operation001/case001').glob('*receipt*.json'))
closure = original(ROOT/'probe/effect-operation001/stopped-gpu-handback.json')
assert closure['status']=='stopped_restored' and closure['source380c_unchanged'] and closure['private_request_disabled'] and closure['GPU_released']
assert closure['containers']==['exited 0','exited 0'] and not closure['live_host_rpcs3']
print(json.dumps(dict(status='original-evidence-checks-pass', trace_sha256=sha(trace), target_records=len(decoded),
                     joins=joins, sole_measured_bits=diff, fixed_identifier='e40065e2', prefix_held=True,
                     exact_C_A_and_original_cleanup=True, measured_F12_F24_republications=0,
                     native_sets=40, post_baseline_pose_brackets=post_pose_count,
                     fresh_case002_owner=1157333327, process=[138,477296868],
                     complete_e400_present_zero_absent=True, independent_sources_held=True,
                     case001_zero_publication_setup_only=True, closure_stopped_restored=True,
                     used_original_files=len(set(checked)), independent_decoder_sha256=sha(Path(__file__)),
                     limits='Source/native/wire/closure review only; root owns original image inspection and acceptance. No shared enum, other predicate, Identifier, count, immunity/damage or multiplayer promotion.'),indent=2))
