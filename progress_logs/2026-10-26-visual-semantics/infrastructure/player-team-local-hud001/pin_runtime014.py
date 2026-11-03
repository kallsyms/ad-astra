#!/usr/bin/env python3
"""Independently decode the four actual whole writes from closed Team010."""

import copy
import hashlib
import json
from pathlib import Path
import sys


HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO / 'tools'))
from analyze_story_sensors import sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def active(fields, offset):
    value, = [field for field in fields if field['offset'] == offset]
    assert value['present']
    return value['value']


def main():
    base = HERE / 'runtime010'
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert sha(elf) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    selected = json.loads((base / 'selected-writes-body011.json').read_text())
    team_fields, _ = native.layout(0x80800646)
    team_field, = [field for field in team_fields if field.object_offset == 9]
    assert team_field.aux0 == 3 and team_field.bit_width == 6
    decoded = []
    controls = []
    for packet in selected['packets']:
        # Parse the complete original S05 envelope independently of Go receipts.
        body = bytes.fromhex(packet['complete_S05_body_hex'])
        envelope = sensor_records(body, include_payload=True)
        assert envelope == packet['whole_envelope']
        receipt = packet['receipt']
        result = receipt['result']
        board = packet['case_id'].endswith('board-setup')
        wanted = ('c2dacaf7', 15 if board else 12, 1 if board else 7)
        record, = [row for row in envelope['records'] if
                   (row['key'], row['variant'], row['index']) == wanted]
        actual_bytes = bytes.fromhex(record['payload_hex'])
        preview_bytes = bytes.fromhex(result['committed_record_hex'])
        if board:
            assert actual_bytes == preview_bytes
        else:
            # The receipt explicitly re-encodes retained state via record(false).
            # Ordinary missionCommandRecord forces complete player authority
            # reset=true. Preserve this framing distinction, not an invented
            # transport-byte equality. All remaining bytes must match exactly.
            assert result['committed_record_evidence'] == 're-encoded retained authority; original S05 trace is independent required evidence'
            assert actual_bytes[0] == (preview_bytes[0] | 0x80)
            assert not preview_bytes[0] & 0x80 and actual_bytes[1:] == preview_bytes[1:]
        assert record['bits'] == result['committed_record_bits']
        assert packet['frame']['context'] == result['response_context_after']
        assert envelope['sequence'] == result['sensor_sequence_after']
        assert envelope['epoch'] == result['epoch'] == 0
        assert receipt['status'] == 'written'
        bits = Bits(bytes.fromhex(record['payload_hex']))
        flags = [bits.u(1), bits.u(1)]
        fields = native.read(bits, 0x808008D0 if board else 0x808022A5)
        sensed_present = None if board else bits.u(1)
        assert sensed_present in (None, 0)
        assert bits.pos == record['bits']
        padding = len(bits.data) * 8 - bits.pos
        assert 0 <= padding < 8 and (not padding or bits.u(padding) == 0)
        semantic = {'held_entry_Team': 16} if board else {
            'local_Team': active(active(fields, '3c'), '9') - team_field.aux0}
        if board:
            wrapper = active(fields, '4438')
            assert active(wrapper, '0') == 1
            rows = active(wrapper, '4')
            entry = rows[0][0]['value']
            assert (active(entry, '0'), active(entry, '4'), active(entry, 'c') - 3) == (0x1333F055, 0, 16)
        else:
            control = copy.deepcopy(fields)
            nested = active(control, '3c')
            next(row for row in nested if row['offset'] == '9')['value'] = 0
            controls.append({'flags': flags, 'sensed_present': sensed_present, 'fields': control})
        decoded.append({'case_id': packet['case_id'], 'frame': packet['frame']['frame_order'],
                        'frame_ts': packet['frame']['frame_ts'], 'context': packet['frame']['context'],
                        'sequence': envelope['sequence'], 'epoch': envelope['epoch'],
                        'bits': record['bits'], 'padding_bits': padding,
                        'flags': flags, 'sensed_present': sensed_present,
                        'fields': fields, **semantic})
    assert len(controls) == 3 and controls[0] == controls[1] == controls[2]
    assert [row['local_Team'] for row in decoded if 'local_Team' in row] == [16, 17, 16]
    records = [next(row['payload_hex'] for row in packet['whole_envelope']['records']
                    if (row['key'], row['variant'], row['index']) == ('c2dacaf7', 12, 7))
               for packet in selected['packets'][1:]]
    assert records[0] == records[2]
    changed_bits = [i for i, (a, b) in enumerate(zip(
        ''.join(f'{byte:08b}' for byte in bytes.fromhex(records[0])),
        ''.join(f'{byte:08b}' for byte in bytes.fromhex(records[1])))) if a != b]
    events = [json.loads(line) for line in (base / 'host-batch010.jsonl').read_text().splitlines()]
    captures = [event for event in events if event['kind'] == 'original_screenshot' and event['label'] in ('A', 'B', 'A2')]
    assert len(captures) == 3
    native_samples = []
    comparisons = []
    first = None
    for index, (label, expected_team) in enumerate([('A', 16), ('B', 17), ('A2', 16)]):
        path = base / (label + '-01.json')
        row = json.loads(path.read_text())
        assert row['actual_local_metadata_Team'] == expected_team
        assert row['entries'] == [{'Unknown00': 0x1333F055, 'Unknown08': 0, 'Team': 16}]
        capture, = [event for event in captures if event['label'] == label]
        assert sha(base / ('LTEAM001-' + label + '.png')) == capture['sha256']
        receipt = selected['packets'][index + 1]['receipt']
        assert receipt['finished_unix_milli'] / 1000 <= row['started_unix'] <= row['finished_unix'] <= capture['capture_started_unix']
        if index < 2:
            following = selected['packets'][index + 2]['receipt']
            assert capture['capture_finished_unix'] <= following['started_unix_milli'] / 1000
        native_samples.append({'leg': label, 'path': str(path.relative_to(HERE)), 'sha256': sha(path),
                               'Team': expected_team, 'entry': row['entries'], 'HUD': row['hud_bonus_rows'],
                               'clock_before_after': [row['native_ticks_before'], row['native_ticks_after']],
                               'native_started_unix': row['started_unix'], 'native_finished_unix': row['finished_unix'],
                               'capture': capture})
        if first is None:
            first = row
        else:
            comparison = {'leg': label}
            for key, allowed in [('F12_native_hex', {0x45}),
                                 ('F15_native_hex', set(range(8 + 0x4460, 8 + 0x4464))),
                                 ('F16_native_hex', set()), ('hud_bonus_model_hex', set(range(12, 20)))]:
                before, after = bytes.fromhex(first[key]), bytes.fromhex(row[key])
                assert len(before) == len(after)
                changed = [i for i, values in enumerate(zip(before, after)) if values[0] != values[1]]
                assert set(changed) <= allowed
                comparison[key] = {'bytes': len(before), 'changed_offsets': changed}
            assert row['player_metadata'] == first['player_metadata']
            assert row['local_player_binding'] == first['local_player_binding']
            comparisons.append(comparison)
    # Replay the already reviewed whole-object comparison projection on all
    # fresh predecessors and all three outcomes, including unknown-key refusal.
    sys.path.insert(0, str(HERE))
    from run_local_team010 import snapshot_control
    base_control = json.loads((base / 'fixed-entry-01.json').read_text())
    for label, expected in [('A-predecessor', 16), ('A', 16), ('B-predecessor', 16),
                            ('B', 17), ('A2-predecessor', 17), ('A2', 16)]:
        assert snapshot_control(base_control, 16) == snapshot_control(json.loads((base / (label + '-01.json')).read_text()), expected)
    closure = json.loads((base / 'closure010.json').read_text())
    assert not closure['delivery_uncertain']
    assert all(not row['Running'] and row['Pid'] == 0 for row in closure['containers'].values())
    status = closure['native_stop_diagnostics'][0]['standard_native_stop']
    assert status['processes'] == [] and status['tracked_pid'] is None
    output = {'id': 'player-team-closed-runtime-wire-native014', 'ELF_sha256': sha(elf),
              'selected_body_input': {'path': 'runtime010/selected-writes-body011.json', 'sha256': sha(base / 'selected-writes-body011.json')},
              'whole_writes': decoded, 'player_companions_equal': True, 'player_A2_record_identical_to_A': True,
              'player_changed_wire_bit_positions_A_to_B': changed_bits,
              'receipt_preview_boundary': {'initial_analysis_refusal': 'Raw preview/transport equality refused on all three F12 authority-reset bits; no runtime action repeated.',
                                           'preview': 'committed.record(false), reset0/authority1/sense absent',
                                           'actual_transport': 'missionCommandRecord(missionPlayerState,false) forces reset1; authority1/sense absent',
                                           'remaining_preview_bytes_identical': True,
                                           'source': ['v2/internal/bap/mission_sensor_state.go', 'v2/internal/bap/story_projection.go', 'tools/visual_semantics_probe.go.tmpl']},
              'native_samples': native_samples, 'native_byte_comparisons': comparisons,
              'all_six_native_predecessor_outcome_controls_equal': True,
              'closure': closure,
              'limits': ['Private cold Restoration entry to authored Anomaly128/Salvage96/0; no production PvP or earned bonus claim.',
                         'Only local PlayerSensorState.Team HUD perspective against fixed Entry.Team16; no global enum/faction/combat/fireteam/nameplate mapping.',
                         'Prior remote Tower0/1/0 inconclusive scope remains; no other producer/source IDs inherit this result.',
                         'Ordinary rendered lighting and derived Alpha/Bravo join messages may change; no full-frame equality claim.',
                         'C03 and S01 decode completely; admission C15 qualifies only Current tuple and allows an unparsed tail.']}
    path = HERE / 'wire-native-proof014.json'
    path.write_text(json.dumps(output, indent=2) + '\n')
    print(json.dumps({'whole_writes': len(decoded), 'player_bits': decoded[1]['bits'],
                      'A_B_A2': [row['Team'] for row in native_samples], 'proof_sha256': sha(path)}))


if __name__ == '__main__':
    main()
