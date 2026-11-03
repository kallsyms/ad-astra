#!/usr/bin/env python3
"""Join six actual fixed-control packets/native rows without exporting peer auth."""
import hashlib
import importlib.util
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[5]
OWN = Path(__file__).resolve().parent
sys.path.insert(0, str(REPO / 'tools'))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

source = REPO / 'progress_logs/2026-10-26-visual-semantics/equipment/privacy-review001/decode_retained_privacy.py'
spec = importlib.util.spec_from_file_location('privacy', source)
privacy = importlib.util.module_from_spec(spec)
spec.loader.exec_module(privacy)


def sha(blob):
    return hashlib.sha256(blob).hexdigest()


def metadata(row):
    return {key: row[key] for key in ('conn_index', 'frame_order', 'context', 'frame_ts')}


def main():
    path = REPO / '.d1/runlogs/publicslots001/fields002/trace-closed002.jsonl'
    rows = [json.loads(line) for line in path.read_text().splitlines()]
    image = ElfImageClient(REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf', 0x10000)
    assert sha(image.data) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    decoder = NativeSchemaReader(image)
    cases = []
    all_host_reports = []
    originals = []
    for label, field, values, bits, native_index in (
            ('flags', 'JoinPolicy.BlockingFlags', [0, 1, 0], [29], 3),
            ('friend', 'JoinPolicy.FriendSlots', [5, 0, 5], [19, 21], 1)):
        phases = []
        bodies = []
        native_rows = []
        for phase, value in zip(('A', 'B', 'A2'), values):
            receipt = json.loads((OWN / f'phase-{label}-{phase}002.json').read_text())
            result = receipt['result']
            assert result['status'] == 'written' and result['result']['whole_write_completed']
            payload = bytes.fromhex(result['result']['payload_hex'])
            actual = [row for row in rows if row.get('conn_index') == 1 and row.get('id') == 0x7b and
                      row.get('direction') == 'server_to_client' and row.get('payload_hex') == payload.hex()]
            assert len(actual) == 1
            parents = privacy.parse_bap7b_payload(actual[0], payload)
            assert len(parents) == 1
            parent = parents[0]
            assert parent.parent_type == 2 and parent.parent_key == 0x4000000007bad13f
            children = []
            for index, child in enumerate(parent.children):
                entry = {'index': index, 'token': f'{child.token:08x}', 'key': f'{child.key:016x}',
                         'bytes': len(child.payload), 'sha256': sha(child.payload)}
                if child.token == 0xe274e8af:
                    reader = privacy.Reader(child.payload)
                    decoded = decoder.read(reader, 0x80801810)
                    entry['public'] = privacy.public_state(decoded[4]['value'])
                    if index == len(parent.children) - 1:
                        expected = dict(PublicSlots=5, FriendSlots=5, Privacy=0,
                                        Privacy_wire_code=1, BlockingFlags=0)
                        expected['BlockingFlags' if label == 'flags' else 'FriendSlots'] = value
                        assert entry['public']['policy'] == expected
                        assert len(child.payload) == 9 and reader.nbit == 72
                        entry['body_hex'] = child.payload.hex()
                children.append(entry)
            bodies.append([child.payload for child in parent.children])
            native = json.loads((OWN / f'native-{label}-{phase}002.json').read_text())
            raw = bytes.fromhex(native['native']['row_hex'])
            expected_native = [5, 5, 0, 0]
            expected_native[native_index] = value
            assert native['status'] == 'observed' and list(raw[0x20:0x24]) == expected_native
            assert native['native']['target_key'] == '200000000ef35ec8'
            native_rows.append(raw)
            assert native['finished'] <= receipt['screenshot']['started']
            originals.append({'control': label, 'phase': phase, **receipt['screenshot']})
            reports = [row for row in rows if row.get('conn_index') == 0 and row.get('id') == 0xa and
                       row.get('direction') == 'client_to_server' and row.get('payload_hex', '').startswith('02be') and
                       row['frame_ts'] <= actual[0]['frame_ts']]
            report = reports[-1]
            report_blob = bytes.fromhex(report['payload_hex'])
            all_host_reports.append(report_blob)
            reader = privacy.Reader(report_blob[2:])
            network = decoder.read(reader, 0x8080193c)[1]['value']
            public = privacy.public_state(network[0]['value'])
            assert public['policy'] == dict(PublicSlots=5, FriendSlots=5, Privacy=0,
                                            Privacy_wire_code=1, BlockingFlags=0)
            phases.append({'phase': phase, 'value': value, 'actual_frame': metadata(actual[0]),
                           'payload_sha256': sha(payload), 'payload_bytes': len(payload),
                           'parent_sequence': parent.sequence, 'children': children,
                           'native_receipt': f'native-{label}-{phase}002.json',
                           'native_row': f"{native['native']['row']:08x}",
                           'native_policy_bytes_0x20_23': expected_native,
                           'native_time': [native['started'], native['finished']],
                           'pid': native['pid'], 'process_start_ticks': native['start_ticks'],
                           'screenshot': receipt['screenshot'],
                           'subject_C02be': {'actual_frame': metadata(report),
                                             'full_envelope_sha256': sha(report_blob),
                                             'full_envelope_bytes': len(report_blob), 'public': public,
                                             'raw_peer_credentials_exported': False}})
        assert bodies[0][:-1] == bodies[1][:-1] == bodies[2][:-1]
        assert bodies[0][-1] == bodies[2][-1]
        assert privacy.changed_bits(bodies[0][-1], bodies[1][-1]) == bits
        assert native_rows[0] == native_rows[2]
        changed_native = [i for i, (a, b) in enumerate(zip(native_rows[0], native_rows[1])) if a != b]
        assert changed_native == [0x20 + native_index]
        assert len({(phase['pid'], phase['process_start_ticks'], phase['native_row']) for phase in phases}) == 1
        cases.append({'historical_field': field, 'values': values, 'phases': phases,
                      'only_final_join_child_changes': True,
                      'wire_changed_bits_msb_first': bits,
                      'native_changed_byte_offsets': changed_native,
                      'complete_native_A2_equals_A': True, 'unchanged_sibling_bytes': True})
    restored = json.loads((OWN / 'native-flags-A2002.json').read_text())
    baseline = json.loads((OWN / 'native-friend-baseline002.json').read_text())
    assert restored['native']['row_hex'] == baseline['native']['row_hex']
    assert restored['finished'] <= baseline['started']
    result = {'source_elf_sha256': sha(image.data), 'closed_raw_trace_sha256': sha(path.read_bytes()),
              'observer_main_connection': 1, 'subject_main_connection': 0, 'cases': cases,
              'complete_host_C02be_reports_equal_across_all_six_phases': len(set(all_host_reports)) == 1,
              'Flags_restore_equals_fresh_Friend_baseline': True,
              'all_six_screenshots_follow_matching_native_confirmation': True,
              'source_scope':'Exact two fixed recipient-only JoinPolicy leaves; neither admission policy nor host participation changed.',
              'limits': ['Literal In Orbit label held despite actual guarded Current24 Tower.',
                         'No native contact-pointer/denial-register sample or final authored string getter is claimed.',
                         'No RPCN friendship or actual server matchmaking semantics is inferred.']}
    output = OWN / 'wire-native-proof002.json'
    if output.exists():
        raise ValueError('exclusive proof output required')
    output.write_text(json.dumps(result, indent=2) + '\n')
    (OWN / 'originals002.json').write_text(json.dumps({'originals': originals,
        'timing': 'Each standard full-screen screenshot has recorded start/end, SHA256 and filemtime, after the matching guarded native read.'}, indent=2) + '\n')
    print(json.dumps({'proof': str(output), 'sha256': sha(output.read_bytes()),
                      'host_reports_equal': result['complete_host_C02be_reports_equal_across_all_six_phases']}))


if __name__ == '__main__':
    main()
