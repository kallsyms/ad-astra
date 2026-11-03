"""Finite original Source042 S05/C12/native/image join; no emulator access."""
import argparse
import hashlib
import json
import math
from pathlib import Path
import struct
import sys


def sha(path):
    state = hashlib.sha256()
    with path.open('rb') as stream:
        for chunk in iter(lambda: stream.read(1 << 20), b''):
            state.update(chunk)
    return state.hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', required=True, type=Path)
    parser.add_argument('--tools', required=True, type=Path)
    parser.add_argument('--elf', required=True, type=Path)
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import frames, sensor_records
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    from verify_bubble_roundtrip import Bits
    assert sha(args.elf) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    root = args.root
    block = root/'evidence/retry043'
    trace = root/'evidence/server/traces-run-001/decrypted_bap.jsonl'
    binding = json.loads((root/'evidence/setup/primary042.json').read_text())
    receipts = {action: json.loads((block/(action+'-receipt.json')).read_text())
                for action in ('inspect', 'filter', 'setup', 'control', 'release')}
    for action, receipt in receipts.items():
        assert receipt['status'] == ('observed' if action == 'inspect' else 'written')
        assert receipt['case_id'] == 'ENV-CINEMATIC-SOURCE042-'+action
        assert receipt['source_digest'] == '91e614a3a473d7d2946016115316d32fefdd0e93ce4cc1e7bfd0d6c72775b117'
        assert receipt['binary_sha256'] == 'a075b086937b4bfd33ba34fc5bc96b3ce2e7ea26518de893a7aa0a18484cff63'
        request = json.loads((block/'requests'/(action+'.json')).read_text())
        assert request['expected_session_id'] == binding['session_id']
        assert hashlib.sha256((json.dumps(request, sort_keys=True)+'\n').encode()).hexdigest() == receipt['request_sha256']
    assert receipts['inspect']['result']['baseline'] == dict(Movie=None, Filter=None)
    streams, movies, filters, incidents = [], [], [], []
    for connection, row in frames(trace):
        if connection != binding['connection']:
            continue
        packet = bytes.fromhex(row['payload_hex'])
        if row.get('id') == 9 and len(packet) >= 17 and int.from_bytes(packet[9:13], 'big') == 5:
            assert len(packet) == 17+int.from_bytes(packet[13:17], 'big')
            stream = sensor_records(packet[17:], include_payload=True)
            streams.append(dict(frame=row['frame_order'], time=row['frame_ts'], sequence=stream['sequence'], epoch=stream['epoch'],
                keys=[dict(key=r['key'], family=r['variant'], index=r['index'], bits=r['bits']) for r in stream['records']]))
            for record in stream['records']:
                key = (record['key'], record['variant'], record['index'])
                if key not in (('368a1501', 6, 52), ('368a1501', 33, 80)):
                    continue
                data = bytes.fromhex(record['payload_hex'])
                b = Bits(data)
                reset, present = b.u(1), b.u(1)
                schema = 0x8080254D if key[1] == 6 else 0x80800750
                fields = native.read(b, schema) if present else None
                assert b.pos == record['bits']
                padding = len(data)*8-b.pos
                assert 0 <= padding <= 7 and b.u(padding) == 0
                value = dict(frame=row['frame_order'], time=row['frame_ts'], sequence=stream['sequence'], epoch=stream['epoch'],
                    bits=record['bits'], reset=reset, present=present, zero_padding_bits=padding,
                    payload_hex=record['payload_hex'], native_fields=fields)
                if key[1] == 33:
                    if present:
                        assert record['bits'] == 6 and record['payload_hex'] == 'c0'
                    filters.append(value)
                    continue
                if present:
                    b = Bits(data)
                    b.u(2)
                    value.update(activation=b.u(32)^0x80000000, phase=b.u(32), flag0=b.u(1), flag1=b.u(1))
                    value['Source'] = [b.u(32), b.u(7)-1, b.u(16)^0x8000]
                    value['Team'] = b.u(6)-3
                    value['participants'] = [b.u(64) for _ in range(b.u(5))]
                    value['secondary'] = [b.u(64) for _ in range(b.u(3))]
                    value['tail'] = b.u(32)
                    assert b.pos == record['bits']
                movies.append(value)
        if row.get('id') != 8 or len(packet) < 21 or int.from_bytes(packet[9:13], 'big') != 0x12:
            continue
        assert len(packet) == 21+int.from_bytes(packet[13:17], 'big')
        b = Bits(packet[21:])
        events = [b.u(12) for _ in range(b.u(5))]
        arguments = [b.u(32) for _ in range(b.u(5))] if b.u(1) else []
        payload = bytes(b.u(8) for _ in range(b.u(9)))
        padding = len(b.data)*8-b.pos
        assert 0 <= padding <= 7 and b.u(padding) == 0
        if events not in ([2120], [1393], [734]):
            continue
        assert not arguments
        b = Bits(payload)
        serial, kind, subject = b.u(32), b.u(3)-1, b.u(64)
        character, team = b.u(64), b.u(6)-3
        b.u(64); b.u(64)
        flags = [b.u(1), b.u(3)-1, b.u(2)-1]
        sensor = [b.u(32), b.u(7)-1, b.u(16)^0x8000]
        b.u(32)
        scalar = struct.unpack('>f', b.u(32).to_bytes(4, 'big'))[0]
        assert b.pos == 422 and math.isfinite(scalar)
        padding = len(payload)*8-b.pos
        assert 0 <= padding <= 7 and b.u(padding) == 0
        incidents.append(dict(frame=row['frame_order'], time=row['frame_ts'], event=events[0], serial=serial,
            subject_kind=kind, subject=subject, character=character, Team=team, Sensor=sensor,
            payload_bits=422, zero_padding_bits=padding, flags=flags))
    selected = {}
    for action in ('filter', 'setup', 'control', 'release'):
        sequence = receipts[action]['result']['sensor_sequence_after']
        rows = [r for r in (filters if action == 'filter' else movies) if r['sequence'] == sequence]
        assert len(rows) == 1, (action, sequence, len(rows))
        selected[action] = rows[0]
        complete_stream = [s for s in streams if s['sequence'] == sequence]
        assert len(complete_stream) == 1
        keys = complete_stream[0]['keys']
        assert len(keys) == 2 and any(k['key'] == '4786c0e0' and k['family'] == 15 and k['bits'] == 41 for k in keys)
    A, C, B = [selected[k] for k in ('setup', 'control', 'release')]
    assert [r['phase'] for r in (A, C, B)] == [2, 3, 2]
    assert A['Source'] == C['Source'] == [0x368A1501, 33, 80] and B['Source'] == [0x811C9DC5, -1, 65535]
    assert A['activation'] == C['activation'] and B['activation'] > A['activation']
    assert all(r['flag0'] == 1 and r['flag1'] == 0 and r['Team'] == -1 and
        r['participants'] == [0x2000000011F35EC8] and not r['secondary'] and not r['tail'] for r in (A, C, B))
    observed = [x for x in incidents if x['Sensor'] == [0x368A1501, 6, 52] and
        x['subject_kind'] == 1 and x['subject'] == x['character'] == 0x2000000011F35EC8 and x['Team'] == 0]
    started = [x for x in observed if x['event'] == 2120]
    assert len(started) == 1 and started[0]['time'] > B['time']
    assert not [x for x in observed if A['time'] <= x['time'] < B['time']]
    native_reads = {name: json.loads((block/'native'/(name+'.json')).read_text())
                    for name in ('baseline', 'filtered', 'nonmember', 'control', 'bypass', 'bypass-second')}
    assert all(x['status'] == 'qualified-readonly' and not x['offline_memory_fixture'] and x['full_slice'] == 8 for x in native_reads.values())
    held = native_reads['filtered']
    for x in [native_reads[n] for n in ('nonmember', 'control', 'bypass', 'bypass-second')]:
        assert x['source_filter'] == held['source_filter'] and x['living']['identity'] == held['living']['identity']
        assert x['selected'] == held['selected'] and x['owned_F12']['row_words'] == held['owned_F12']['row_words']
    assert [native_reads[n]['predicate_busy'] for n in ('nonmember', 'control', 'bypass', 'bypass-second')] == [False, False, True, True]
    assert held['source_filter']['cache'][0] == 0 and held['owned_F12']['row_words'][1] == held['living']['identity']['owner']
    assert native_reads['baseline']['raw_F6_and_provider_words'][:5] == [0, 0, 0, 0, 0]
    commands = [json.loads(line) for line in (block/'commands.jsonl').read_text().splitlines()]
    images = []
    for row in commands:
        if row['event'] == 'screenshot':
            path = block/'client'/(row['name']+'.png')
            images.append(dict(name=row['name'], time=row['unix'], archive_relative=str(path.relative_to(root)), sha256=sha(path), bytes=path.stat().st_size))
    final = next(i for i in images if i['name'] == 'B-presentation')
    assert started[0]['time'] < final['time']
    measured = [s for s in streams if selected['filter']['time'] <= s['time'] <= final['time']]
    assert not [k for s in measured for k in s['keys'] if k['family'] == 16]
    result = dict(status='all finite original wire/native/image joins passed; root semantic review pending',
        trace_sha256=sha(trace), primary_connection=binding['connection'], S05_stream_count=len(streams),
        full_F6_records=movies, full_F33_records=filters, selected_actions=selected,
        owned_cinematic_incidents=observed, original_started=started[0], images=images,
        native_stages={name:dict(start=x['started'], finish=x['finished'], process=x['process'], Source=x['Source'],
            raw=x['raw_F6_and_provider_words'], busy=x['predicate_busy'], live_identity=x['living']['identity']) for name, x in native_reads.items()},
        held_Source_filter=held['source_filter'], no_measured_F16_publications=True,
        limits=['Conditional Source membership eligibility with intermediate Phase3 and normal activation resampling; no sole-leaf ABA or phase/activation causality.',
            'Explicit empty resident F33 and cold insertion8/intro-objective suppression are diagnostic setup, not retail Ghost selection or earned progress.',
            'Initial absent F6 leaves raw native Phase0; it is not synthesized Go Idle or a new phase enum acceptance.',
            'B restores authored null Source but retains Playing/activation/participant fixture; no A2, full-authority or active-film stop restoration.',
            'Visible endpoint is the original in-world dustoff ship; no full-screen camera, audio, global Team/unit namespace or F33 predicate semantics claim.'])
    args.output.write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(dict(status='pass', streams=len(streams), selected={k:{f:r[f] for f in ('frame','time','sequence','bits')} for k, r in selected.items()}, Started=started[0], image_count=len(images))))


if __name__ == '__main__':
    main()
