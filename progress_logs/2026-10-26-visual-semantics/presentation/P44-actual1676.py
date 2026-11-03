#!/usr/bin/env python3
"""Decode only the two closed policy windows from their original whole S05s."""
import hashlib
import json
from pathlib import Path
import sqlite3
import sys

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/policy-scope1628')
RAM = Path('/dev/shm/d1-presentation-policy1628-234')
sys.path[:0] = [str(RAM/'tools')]
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def field(fields, offset):
    row, = [row for row in fields if row['offset'] == offset]
    return row['value'] if row['present'] else None


def decode(reader, record):
    schemas = {5: 0x808029a1, 15: 0x808008d0}
    schema = schemas[record['variant']]
    raw = bytes.fromhex(record['payload_hex'])
    bits = Bits(raw)
    reset, present = bits.u(1), bits.u(1)
    assert present
    fields = reader.read(bits, schema)
    assert bits.pos == record['bits']
    padding = len(raw)*8-bits.pos
    assert 0 <= padding <= 7 and bits.u(padding) == 0
    result = dict(schema=f'{schema:08x}', reset=reset, fields=fields,
                  consumed_bits=record['bits'], zero_padding_bits=padding)
    if record['variant'] == 5:
        args = field(fields, '8')
        source = field(fields, '18')
        result['summary'] = dict(StartTick=field(fields, '0')-0x80000000,
            Marker=field(fields, '4'), argument_count=field(args, '0'),
            Arguments=field(args, '4'),
            Source=[field(source, word) for word in ('0', '4', '6')])
    return result


def leg(reader, name, window, closure):
    ram = RAM if name == 'A' else Path(str(RAM)+'-B')
    directory = ram/'evidence'/window
    run = json.loads((directory/'window-result.json').read_text())
    assert run['status'] == 'captured' and run['setup_error'] is None
    assert run['startup_caption_sensitive'] and run['expected_native_target_observed']
    pins, frames = [], []
    for path in sorted((ROOT/f'evidence/server-{name}/traces').glob('connection-*.bap.jsonl')):
        raw = path.read_bytes()
        assert raw.endswith(b'\n')
        pins.append(dict(path=str(path), bytes=len(raw), sha256=sha(raw)))
        frames += [row for row in map(json.loads, raw.splitlines()) if row.get('kind') == 'bap_frame']
    assert len({row['frame_order'] for row in frames}) == len(frames)
    selected, history, seen_positive = [], [], set()
    for frame in sorted(frames, key=lambda row: row['frame_order']):
        if frame['id'] != 9:
            continue
        packet = bytes.fromhex(frame['payload_hex'])
        if len(packet) < 17 or int.from_bytes(packet[9:13], 'big') != 5:
            continue
        assert len(packet) == 17+int.from_bytes(packet[13:17], 'big')
        stream = sensor_records(packet[17:], True)
        targets = [record for record in stream['records']
                   if (record['key'], record['variant']) == ('8bd80dbe', 5)
                   and record['index'] in (0, 9, 14)]
        if not targets:
            continue
        metadata = dict(frame=frame['frame_order'], time=frame['frame_ts'],
                        connection=frame['conn_index'], context=frame['context'],
                        epoch=stream['epoch'], sequence=stream['sequence'])
        for record in targets:
            decoded = decode(reader, record)
            history.append(dict(metadata, index=record['index'], **decoded['summary']))
        new_positive = {record['index'] for record in targets if record['index'] in (0, 9)
                        and decode(reader, record)['summary']['Marker'] == 0} - seen_positive
        if not new_positive:
            continue
        seen_positive.update(new_positive)
        parts = []
        for record in stream['records']:
            assert (record['key'], record['variant']) in [('8bd80dbe', 5), ('4786c0e0', 15)], (name, metadata, [(r['key'], r['variant'], r['index'], r['bits']) for r in stream['records']])
            parts.append(dict(record=record, native=decode(reader, record)))
        selected.append(dict(metadata, envelope_hex=packet.hex(), envelope_sha256=sha(packet),
                             stream=stream, decoded_all_records=parts))
    startups = [row for row in history if row['index'] == 0 and row['Marker'] == 0]
    treatments = [row for row in history if row['index'] == 9 and row['Marker'] == 0]
    startup = startups[0]
    assert len({row['StartTick'] for row in startups}) == 1
    assert startup['StartTick'] == run['startup_native_start']
    assert bool(treatments) == (name == 'B')
    assert len({row['StartTick'] for row in treatments}) == (0 if name == 'A' else 1)
    for row in startups+treatments:
        assert row['Arguments'] == [] and row['argument_count'] == 0
        assert row['Source'] == [0x811c9dc5, 0, 32767]
    native = []
    for path in sorted(directory.glob('[0-9]*.json')):
        row = json.loads(path.read_text())
        if row.get('qualified'):
            native.append(dict(path=str(path), sha256=sha(path.read_bytes()),
                start=row['observed_unix'], end=row.get('finished_unix'),
                context=row['context'], controllers=row['controllers']))
    post = [row for row in native if row['context']['Current'] == 48]
    assert post
    for row in post:
        target = row['controllers']['9']
        if name == 'A':
            assert target['Marker'] == 255 and target['StartTick'] == -1
        else:
            assert (target['Marker'], target['StartTick']) in [(255, -1), (0, treatments[0]['StartTick'])]
    with sqlite3.connect('file:'+str(ROOT/f'server/closed-{name}{closure}.sqlite')+'?mode=ro', uri=True) as database:
        instances = [(key, json.loads(raw)) for key, raw in database.execute(
            'select id,state_json from game_instances where id like ?', ('dark-within-%',))]
        (instance, state), = [(key, value) for key, value in instances
                              if value.get('state', {}).get('scopeDiagnostic1623')]
        events = [dict(revision=revision, event=json.loads(raw)) for revision, raw in database.execute(
            'select revision,event_json from game_events where instance_id=? order by revision', (instance,))]
    state = state['state']
    assert state['scene'] == 'route-6-0'
    assert state['scopeDiagnostic1623'] == dict(first=True, duplicate=False)
    expected_owner = 'scene' if name == 'A' else 'activity'
    cue = state['presentationCues']['presentation/scope-proof']
    assert cue['owner'] == expected_owner
    assert cue == (dict(owner='scene', scene='route-7-0', epoch=1) if name == 'A' else dict(owner='activity'))
    armed, = [row['event']['data'] for row in events if row['event']['type'] == 'mission.startup.presentation.armed']
    elapsed, = [row['event']['data'] for row in events if row['event']['type'] == 'mission.startup.presentation.elapsed']
    assert armed['targetTick'] == startup['StartTick'] and not elapsed['cancelled']
    assert armed['sceneIndex'] == 56 and state['startupPresentation']['status'] == 'issued'
    music = [row for row in history if row['index'] == 14 and row['Marker'] == 0 and row['StartTick'] >= 0]
    chosen_images = (['startup-sensitive-160.png', 'drain-166.png', 'post-276.png', 'post-293.png'] if name == 'A'
                     else ['startup-sensitive-162.png', 'drain-168.png', 'post-278.png', 'post-297.png'])
    bracket_paths = set()
    for step in run['steps']:
        if step['kind'] == 'original' and Path(step['path']).name in chosen_images:
            assert step['both_qualified']
            bracket_paths.update([Path(step['before']).name, Path(step['after']).name])
    chosen_native = [row for row in native if Path(row['path']).name in bracket_paths]
    assert len(chosen_native) == len(bracket_paths) == 8
    timeline = [dict(path=row['path'], sha256=row['sha256'], start=row['start'], end=row['end'],
                     Current=row['context']['Current'],
                     zero=[row['controllers']['0'][key] for key in ('StartTick', 'Marker')],
                     nine=[row['controllers']['9'][key] for key in ('StartTick', 'Marker')]) for row in native]
    return dict(leg=name, mode=expected_owner, trace_pins=pins, target_history=history,
        actual_whole_publications=selected, qualified_native_brackets=chosen_native, native_timeline=timeline,
        run=run, instance=instance, persisted_scope=cue, persisted_startup=state['startupPresentation'],
        armed=armed, elapsed=elapsed, events=events,
        startup_write_after_deadline_ms=1000*startup['time']-elapsed['deadline'],
        background_music_starts=music,
        startup_minus_first_music_ticks=startup['StartTick']-music[0]['StartTick'] if music else None)


def main():
    elf = Path('/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf')
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    reader = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    a = leg(reader, 'A', 'window-A1658', 1659)
    b = leg(reader, 'B', 'window-B1674', 1675)
    result = dict(id='P44-actual1676', canonical_ELF_sha256=sha(elf.read_bytes()), A=a, B=b,
        limits=[
            'A/B alter ownership and startup interval together; the ownership contrast is a later drained independent command.',
            'Shared private source mapping is diagnostic and identical; normal helper/projector/writer are unchanged.',
            'The helper returns first=true/duplicate=false in both runs; native delivery is separately source-gated.',
            'Ordinary Mothyards dialogue is visible in both recordings; no isolated diagnostic-target caption claim.',
            'No audio output or silence claim; inherited Cubeb output device is unavailable.',
            'No isolated startup interval visual-onset measurement, source cancellation or reconnect result.',
            'Native samples bracket original capture calls; they do not establish continuous values between reads.',
            'No mission completion, reward, hostile or earned-progression claim from the diagnostic floor hop.'
        ])
    output = ROOT/'evidence/actual1676.json'
    output.write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(dict(status='pass', path=str(output), bytes=output.stat().st_size,
        sha256=sha(output.read_bytes()), native_counts=[len(a['qualified_native_brackets']),len(b['qualified_native_brackets'])],
        startup_intervals=[a['startup_minus_first_music_ticks'], b['startup_minus_first_music_ticks']],
        selected_frames=[[r['frame'] for r in a['actual_whole_publications']], [r['frame'] for r in b['actual_whole_publications']]])))


if __name__ == '__main__':
    main()
