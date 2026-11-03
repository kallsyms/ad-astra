"""Join complete original Revision048 authority, incident, native and image data."""
import argparse
import hashlib
import json
import math
from pathlib import Path
import struct
import sys


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=Path, required=True)
    parser.add_argument('--tools', type=Path, required=True)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    root = args.root
    block = root / 'evidence/block048-continuation'
    sys.path[:0] = [str(root / 'entry'), str(args.tools)]
    from analyze_story_sensors import frames, sensor_records
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    from verify_bubble_roundtrip import Bits
    assert sha(args.elf) == '81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c'
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    binding = json.loads((root / 'evidence/setup/context-live048.json').read_text())
    trace = root / 'evidence/server/traces-run-001/decrypted_bap.jsonl'
    actions = ('prepare', 'same', 'changed', 'cleanup')
    receipts = {name: json.loads((block / (name + '-receipt.json')).read_text()) for name in actions}
    journal = [json.loads(line) for line in (root / 'evidence/environment-live-v3/server/probe-receipts.jsonl').read_text().splitlines()]
    finals = [row for row in journal if row['status'] != 'planned']
    assert len(finals) == 5 and finals[0]['status'] == 'observed'
    assert finals[0] == json.loads((block / 'inspect-receipt.json').read_text())
    for name, receipt in receipts.items():
        assert receipt['status'] == 'written' and receipt['case_id'] == 'ENV-CINEMATIC-REVISION048-' + name
        assert receipt['source_digest'] == '5b675642a0aff30c57750bb73c3bbc6af066b74f177fc499cfb4672a6b079885'
        assert receipt['binary_sha256'] == '5ea83c79fcef3e152c382de9cea539b8009d4f8c94dc234ea090bff709f15d27'
        request = json.loads((block / 'requests' / (name + '.json')).read_text())
        assert request['expected_session_id'] == binding['session_id']
        assert hashlib.sha256((json.dumps(request, sort_keys=True) + '\n').encode()).hexdigest() == receipt['request_sha256']
        assert receipt in finals
    streams, movies, incidents = [], [], []
    for connection, row in frames(trace):
        if connection != binding['connection']:
            continue
        packet = bytes.fromhex(row['payload_hex'])
        if row.get('id') == 9 and len(packet) >= 17 and int.from_bytes(packet[9:13], 'big') == 5:
            assert len(packet) == 17 + int.from_bytes(packet[13:17], 'big')
            stream = sensor_records(packet[17:], include_payload=True)
            keys = [dict(key=r['key'], family=r['variant'], index=r['index'], bits=r['bits']) for r in stream['records']]
            streams.append(dict(frame=row['frame_order'], time=row['frame_ts'], sequence=stream['sequence'], keys=keys))
            for record in stream['records']:
                if (record['key'], record['variant'], record['index']) != ('368a1501', 6, 52):
                    continue
                data = bytes.fromhex(record['payload_hex'])
                bits = Bits(data)
                reset, present = bits.u(1), bits.u(1)
                fields = native.read(bits, 0x8080254D) if present else None
                assert bits.pos == record['bits']
                padding = len(data) * 8 - bits.pos
                assert 0 <= padding <= 7 and bits.u(padding) == 0
                value = dict(frame=row['frame_order'], time=row['frame_ts'], sequence=stream['sequence'],
                             bits=record['bits'], reset=reset, present=present, zero_padding_bits=padding,
                             payload_hex=record['payload_hex'], native_fields=fields)
                if present:
                    bits = Bits(data)
                    bits.u(2)
                    value.update(activation=bits.u(32) ^ 0x80000000, word=bits.u(32), flag0=bits.u(1), flag1=bits.u(1))
                    value['Source'] = [bits.u(32), bits.u(7) - 1, bits.u(16) ^ 0x8000]
                    value['Team'] = bits.u(6) - 3
                    value['participants'] = [bits.u(64) for _ in range(bits.u(5))]
                    value['secondary'] = [bits.u(64) for _ in range(bits.u(3))]
                    value['tail'] = bits.u(32)
                    assert bits.pos == record['bits']
                movies.append(value)
        if row.get('id') != 8 or len(packet) < 21 or int.from_bytes(packet[9:13], 'big') != 0x12:
            continue
        assert len(packet) == 21 + int.from_bytes(packet[13:17], 'big')
        bits = Bits(packet[21:])
        events = [bits.u(12) for _ in range(bits.u(5))]
        arguments = [bits.u(32) for _ in range(bits.u(5))] if bits.u(1) else []
        payload = bytes(bits.u(8) for _ in range(bits.u(9)))
        padding = len(bits.data) * 8 - bits.pos
        assert 0 <= padding <= 7 and bits.u(padding) == 0
        if events not in ([2120], [1393], [734]):
            continue
        assert not arguments
        bits = Bits(payload)
        serial, kind, subject = bits.u(32), bits.u(3) - 1, bits.u(64)
        character, team = bits.u(64), bits.u(6) - 3
        unknown10, unknown18 = bits.u(64), bits.u(64)
        flags = [bits.u(1), bits.u(3) - 1, bits.u(2) - 1]
        sensor = [bits.u(32), bits.u(7) - 1, bits.u(16) ^ 0x8000]
        unknown48 = bits.u(32) ^ 0x80000000
        scalar = struct.unpack('>f', bits.u(32).to_bytes(4, 'big'))[0]
        assert bits.pos == 422 and math.isfinite(scalar)
        padding = len(payload) * 8 - bits.pos
        assert 0 <= padding <= 7 and bits.u(padding) == 0
        incidents.append(dict(frame=row['frame_order'], time=row['frame_ts'], event=events[0], serial=serial,
            subject_kind=kind, subject=subject, character=character, Team=team, Sensor=sensor,
            payload_bits=422, zero_padding_bits=padding, flags=flags, Unknown10=unknown10,
            Unknown18=unknown18, Unknown48_signed=unknown48, Unknown4C=scalar))
    selected = {}
    for name in actions:
        sequence = receipts[name]['result']['sensor_sequence_after']
        selected[name], = [row for row in movies if row['sequence'] == sequence]
        stream, = [row for row in streams if row['sequence'] == sequence]
        assert len(stream['keys']) == 2
        assert any(key['key'] == '4786c0e0' and key['family'] == 15 and key['bits'] == 41 for key in stream['keys'])
        assert selected[name]['bits'] == 233 and selected[name]['present'] == 1
    prepared, same, changed, cleanup = [selected[name] for name in actions]
    assert [row['word'] for row in (prepared, same, changed, cleanup)] == [2, 2, 3, 4]
    assert [row['flag0'] for row in (prepared, same, changed, cleanup)] == [0, 1, 1, 0]
    assert prepared['activation'] == same['activation'] == changed['activation'] and cleanup['activation'] == 0
    siblings = ('activation', 'flag0', 'flag1', 'Source', 'Team', 'participants', 'secondary', 'tail')
    assert {key: same[key] for key in siblings} == {key: changed[key] for key in siblings}
    assert all(row['Source'] == [0x811C9DC5, -1, 65535] and row['Team'] == -1
               and row['participants'] == [0x2000000011F35EC8] and row['flag1'] == 0
               and row['secondary'] == [] and row['tail'] == 0 for row in (prepared, same, changed, cleanup))
    owned = [row for row in incidents if row['Sensor'] == [0x368A1501, 6, 52] and row['subject_kind'] == 1
             and row['subject'] == row['character'] == 0x2000000011F35EC8 and row['Team'] == 0]
    started = [row for row in owned if row['event'] == 2120]
    assert len(started) == 1 and changed['time'] < started[0]['time'] < cleanup['time']
    assert not [row for row in owned if prepared['time'] <= row['time'] < changed['time']]
    stages = ('baseline', 'prepared', 'same', 'changed', 'changed-second', 'cleanup')
    reads = {name: json.loads((block / 'native' / (name + '.json')).read_text()) for name in stages}
    held = reads['prepared']
    for name, value in reads.items():
        assert value['status'] == 'qualified-readonly' and not value['offline_memory_fixture'] and value['full_slice'] == 8
        assert value['process'] == binding['process']
        assert value['source_filter'] == held['source_filter'] and value['living']['identity'] == held['living']['identity']
        assert value['selected'] == held['selected'] and value['owned_F12']['row_words'] == held['owned_F12']['row_words']
    assert [reads[name]['predicate_busy'] for name in stages] == [False, False, False, True, True, False]
    assert reads['same']['raw_F6_and_provider_words'][0] == reads['changed']['raw_F6_and_provider_words'][0] == same['activation']
    commands = [json.loads(line) for line in (block / 'commands.jsonl').read_text().splitlines()]
    images = []
    for command in commands:
        if command['event'] == 'screenshot':
            path = block / 'client' / (command['name'] + '.png')
            images.append(dict(name=command['name'], time=command['unix'], archive_relative=str(path.relative_to(root)),
                               bytes=path.stat().st_size, sha256=sha(path)))
    assert len(images) == 7 and len([row for row in commands if row['event'] == 'request_published']) == 4
    assert not (block / 'requests/inspect.json').exists()
    assert not [key for stream in streams if prepared['time'] <= stream['time'] <= cleanup['time']
                for key in stream['keys'] if key['family'] == 16]
    result = dict(status='all finite original wire/native/image joins passed; root semantic review pending',
        trace_sha256=sha(trace), primary_connection=binding['connection'], S05_stream_count=len(streams),
        full_F6_records=movies, selected_actions=selected, owned_cinematic_incidents=owned, original_started=started[0],
        images=images, same_activation_A_B=same['activation'], sole_A_B_wire_difference='32-bit word 2 to 3',
        native_stages={name: dict(start=value['started'], finish=value['finished'], process=value['process'],
                      raw=value['raw_F6_and_provider_words'], busy=value['predicate_busy'],
                      live_identity=value['living']['identity']) for name, value in reads.items()},
        no_measured_F16_publications=True, read_only_inspect_published_once=True,
        exact_incident_limit='Started Unknown48 is %d, versus held activation %d and word 3; no activation/revision echo established.' % (started[0]['Unknown48_signed'], same['activation']),
        limits=['One diagnostic cold Hull8 recipient and prepared eligible participants/Source/Team.',
                'No numeric playback enum, monotonic revision, rollover, audio or full-screen-camera claim.',
                'Cleanup changes word, flag and ordinary activation outside A/B; no sole-word stop causality or absent-authority restoration.'])
    with args.output.open('x') as stream:
        json.dump(result, stream, indent=2)
        stream.write('\n')
    print(json.dumps(dict(status='pass', streams=len(streams), selected={name: {key: row[key] for key in ('frame', 'time', 'sequence', 'bits')} for name, row in selected.items()},
                         same_activation_A_B=same['activation'], Started=started[0], image_count=len(images))))


if __name__ == '__main__':
    main()
