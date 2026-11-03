#!/usr/bin/env python3
"""Select the closed363 natural landing publication; never access a live client."""
import hashlib
import json
from pathlib import Path
import sqlite3
import sys

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/sequence-arguments224-363')
OUT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/startup-retained1619')
INSTANCE = 'dark-within-ab50616316c659fc3b24112307a19103'
sys.path[:0] = [str(ROOT / 'tools'), '/home/nickgregory/d1-visual-semantics-20261026/shared/tools']
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def value(fields, offset):
    row, = [field for field in fields if field['offset'] == offset]
    return row['value'] if row['present'] else None


def native(reader, record, schema):
    body = bytes.fromhex(record['payload_hex'])
    bits = Bits(body)
    reset, present = bits.u(1), bits.u(1)
    assert present
    fields = reader.read(bits, schema)
    assert bits.pos == record['bits']
    remaining = len(body) * 8 - bits.pos
    assert 0 <= remaining <= 7 and bits.u(remaining) == 0
    return dict(schema=f'{schema:08x}', reset=reset, fields=fields,
                consumed_bits=record['bits'], zero_padding_bits=remaining)


def main():
    elf = Path('/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf')
    elf_hash = digest(elf.read_bytes())
    assert elf_hash == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    reader = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    files = sorted((ROOT / 'evidence/server/traces').glob('connection-*.bap.jsonl'))
    frames, pins = [], []
    for path in files:
        raw = path.read_bytes()
        assert raw.endswith(b'\n')
        pins.append(dict(path=str(path), bytes=len(raw), sha256=digest(raw)))
        frames.extend(row for row in map(json.loads, raw.splitlines())
                      if row.get('kind') == 'bap_frame')
    assert len({row['frame_order'] for row in frames}) == len(frames)
    targets, publication, playing_music = [], None, None
    for row in sorted(frames, key=lambda frame: frame['frame_order']):
        if row['id'] != 9:
            continue
        packet = bytes.fromhex(row['payload_hex'])
        if len(packet) < 17 or int.from_bytes(packet[9:13], 'big') != 5:
            continue
        assert len(packet) == 17 + int.from_bytes(packet[13:17], 'big')
        stream = sensor_records(packet[17:], True)
        for record in stream['records']:
            key = record['key'], record['variant'], record['index']
            if key not in [('8bd80dbe', 5, 0), ('8bd80dbe', 5, 14)]:
                continue
            decoded = native(reader, record, 0x808029a1)
            start = value(decoded['fields'], '0') - 0x80000000
            marker = value(decoded['fields'], '4')
            metadata = dict(frame=row['frame_order'], time=row['frame_ts'],
                            connection=row['conn_index'], context=row['context'],
                            epoch=stream['epoch'], sequence=stream['sequence'])
            if key[-1] == 0:
                targets.append(dict(metadata, StartTick=start, Marker=marker))
                if publication is None and marker == 0:
                    clock, = [part for part in stream['records']
                              if (part['key'], part['variant'], part['index']) == ('4786c0e0', 15, 0)]
                    publication = dict(metadata, envelope_hex=packet.hex(),
                                       envelope_sha256=digest(packet), stream=stream,
                                       target_native=decoded,
                                       clock_native=native(reader, clock, 0x808008d0))
            elif start >= 0 and playing_music is None:
                playing_music = dict(metadata, StartTick=start, Marker=marker,
                                     target_native=decoded, envelope_sha256=digest(packet))
    assert publication['frame'] == 419 and publication['connection'] == 1
    assert [(part['key'], part['variant'], part['index']) for part in publication['stream']['records']] == [
        ('8bd80dbe', 5, 0), ('4786c0e0', 15, 0)]
    assert value(publication['target_native']['fields'], '0') - 0x80000000 == 327
    assert publication['target_native']['reset'] == 1
    assert value(publication['target_native']['fields'], '4') == 0
    arguments = value(publication['target_native']['fields'], '8')
    assert value(arguments, '0') == 0 and value(arguments, '4') == []
    source = value(publication['target_native']['fields'], '18')
    assert [value(source, offset) for offset in ['0', '4', '6']] == [0x811c9dc5, 0, 32767]
    assert playing_music['frame'] == 380 and playing_music['StartTick'] == 302
    cumulative = value(value(publication['clock_native']['fields'], '4460'), '0') - 0x80000000
    assert cumulative == 26 and publication['sequence'] == 328
    assert 328 - 302 == cumulative
    with sqlite3.connect('file:' + str(ROOT / 'server/server.sqlite') + '?mode=ro', uri=True) as database:
        state = json.loads(database.execute('select state_json from game_instances where id=?', (INSTANCE,)).fetchone()[0])
        events = [dict(revision=revision, event=json.loads(raw)) for revision, raw in database.execute(
            'select revision,event_json from game_events where instance_id=? and revision<=9 order by revision', (INSTANCE,))]
    cues = state['state']['presentationCues']
    assert cues['presentation/startup-landing'] == dict(owner='scene', scene='route-7-0', epoch=1)
    armed, = [entry['event']['data'] for entry in events
              if entry['event']['type'] == 'mission.startup.presentation.armed']
    elapsed, = [entry['event']['data'] for entry in events
                if entry['event']['type'] == 'mission.startup.presentation.elapsed']
    assert armed == dict(deadline=1793559727189, nativeEpoch=0, occurrence=1,
                         sceneIndex=56, seed='0eadd80373f4124e', targetTick=327)
    assert elapsed == dict(atUnixMilli=1793559727189, cancelled=False, deadline=1793559727189)
    assert armed['targetTick'] - playing_music['StartTick'] == 25
    result = dict(id='P44-natural-startup1619', scope='Closed363 actual natural helper-path positive only',
                  canonical_ELF_sha256=elf_hash, trace_pins=pins, events=events,
                  persisted_startup=state['state']['startupPresentation'],
                  persisted_presentation_cues=cues, playing_music=playing_music,
                  actual_first_start=publication, cumulative_gameplay_ticks=cumulative,
                  write_after_deadline_ms=1000 * publication['time'] - elapsed['deadline'],
                  target_history=targets,
                  limits=[
                      'The cumulative F15 clock is not the absolute F5 sequence clock.',
                      'No direct native F5 child or current-scene memory sample was taken at startup.',
                      'The unaltered original video provides the displayed speaker/subtitle observation.',
                      'No changed interval, activity ownership, supersession, primary reconnect or duplicate-playback contrast.',
                      'Recorder started_unix is process launch time; exact video-to-wall onset latency is not calibrated.',
                  ])
    OUT.mkdir(exist_ok=True)
    output = OUT / 'selected1619-final.json'
    output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(status='pass', path=str(output), bytes=output.stat().st_size,
                          sha256=digest(output.read_bytes()))))


if __name__ == '__main__':
    main()
