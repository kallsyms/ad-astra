#!/usr/bin/env python3
"""Minimize actual capacity packets/native reads; never export peer credentials."""
import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
OWN = Path(__file__).resolve().parent
sys.path.insert(0, str(REPO / 'tools'))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

prior = REPO / 'progress_logs/2026-10-26-visual-semantics/equipment/privacy-review001/decode_retained_privacy.py'
spec = importlib.util.spec_from_file_location('privacy', prior)
privacy = importlib.util.module_from_spec(spec)
spec.loader.exec_module(privacy)


def sha(blob):
    return hashlib.sha256(blob).hexdigest()


def metadata(row):
    return {key: row[key] for key in ('conn_index', 'frame_order', 'context', 'frame_ts')}


def main():
    trace = REPO / '.d1/runlogs/publicslots001/trace-closed001.jsonl'
    rows = [json.loads(line) for line in trace.read_text().splitlines()]
    image = ElfImageClient(REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf', 0x10000)
    assert sha(image.data) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    decoder = NativeSchemaReader(image)
    phases = []
    bodies = []
    for phase, expected in [('A', 5), ('B', 0), ('A2', 5)]:
        receipt = json.loads((OWN / ('phase-' + phase + '001.json')).read_text())
        record = receipt['result']
        assert record['status'] == 'written' and record['result']['whole_write_completed']
        payload = bytes.fromhex(record['result']['payload_hex'])
        actual = [row for row in rows if row.get('conn_index') == 3 and row.get('id') == 0x7b and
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
                fields = decoder.read(reader, 0x80801810)
                entry['public'] = privacy.public_state(fields[4]['value'])
                entry['consumed_bits'] = reader.nbit
                if index == len(parent.children) - 1:
                    assert entry['public']['policy'] == {
                        'PublicSlots': expected, 'FriendSlots': 5, 'Privacy': 0,
                        'Privacy_wire_code': 1, 'BlockingFlags': 0}
                    assert len(child.payload) == 9 and reader.nbit == 72
                    entry['body_hex'] = child.payload.hex()
            children.append(entry)
        bodies.append([child.payload for child in parent.children])
        phases.append({'phase': phase, 'expected_public_slots': expected,
                       'actual_frame': metadata(actual[0]), 'envelope_bytes': len(payload),
                       'envelope_sha256': sha(payload), 'parent_sequence': parent.sequence,
                       'parent_flags': parent.flags, 'children': children,
                       'whole_write_completed': True})
    assert bodies[0][:-1] == bodies[1][:-1] == bodies[2][:-1]
    assert bodies[0][-1] == bodies[2][-1]
    bits = privacy.changed_bits(bodies[0][-1], bodies[1][-1])
    assert bits == [11, 13]
    native = []
    for label, filename, value in [('B', 'B0-compact-read003.json', 0),
                                    ('A2', 'A2-compact-read004.json', 5)]:
        receipt = json.loads((OWN / filename).read_text())
        row = bytes.fromhex(receipt['native']['row_hex'])
        assert receipt['status'] == 'observed' and row[0x20:0x24] == bytes([value, 5, 0, 0])
        native.append({'phase': label, 'receipt': filename, 'row': f"{receipt['native']['row']:08x}",
                       'target_key': receipt['native']['target_key'],
                       'native_policy_bytes_at_0x20': list(row[0x20:0x24]),
                       'activity': receipt['native']['activity_raw'],
                       'level': receipt['native']['level_raw'], 'light': receipt['native']['light_raw'],
                       'started': receipt['started'], 'finished': receipt['finished'],
                       'guest_read_bytes': receipt['guest_read_bytes']})
    reports = []
    report_blobs = []
    for phase in phases:
        candidates = [row for row in rows if row.get('conn_index') == 1 and row.get('id') == 0xa and
                      row.get('direction') == 'client_to_server' and row.get('payload_hex', '').startswith('02be') and
                      row['frame_ts'] <= phase['actual_frame']['frame_ts']]
        row = candidates[-1]
        blob = bytes.fromhex(row['payload_hex'])
        reader = privacy.Reader(blob[2:])
        fields = decoder.read(reader, 0x8080193c)
        network = fields[1]['value']
        members = [element[0]['value'] for element in network[1]['value'][0]['value']]
        occupied = [{'slot': index, 'account_key': f"{member[0]['value']:016x}",
                     'flags_wire_code': member[3]['value']}
                    for index, member in enumerate(members) if member[0]['present'] and member[0]['value']]
        policy = privacy.public_state(network[0]['value'])
        assert policy['policy']['PublicSlots'] == 5 and policy['policy']['FriendSlots'] == 5
        assert policy['policy']['Privacy'] == 0 and policy['policy']['BlockingFlags'] == 0
        assert len(occupied) == 1 and occupied[0]['account_key'] == '4000000007bad13f'
        reports.append({'phase': phase['phase'], 'actual_frame': metadata(row),
                        'full_envelope_bytes': len(blob), 'full_envelope_sha256': sha(blob),
                        'public': policy, 'occupied_fireteam': occupied,
                        'raw_peer_credentials_exported': False})
        report_blobs.append(blob)
    result = {'source_elf_sha256': sha(image.data), 'closed_raw_trace_sha256': sha(trace.read_bytes()),
              'phases': phases, 'only_final_child_changes': True,
              'final_join_changed_bits_msb_first': bits,
              'all_other_child_bytes_equal': True, 'restored_join_bytes_equal_A': True,
              'native_target_observations': native, 'subject_native_participation_reports': reports,
              'full_subject_reports_equal_across_phases': report_blobs[0] == report_blobs[1] == report_blobs[2],
              'limits': ['Parent sequence/context naturally advance; field comparison concerns child bodies.',
                         'The exact selected capacity branch/contact identity was not observed.',
                         'No Join action, friendship change or admission-policy mutation occurred.']}
    output = OWN / 'wire-native-proof001.json'
    if output.exists():
        raise ValueError('exclusive proof output required')
    output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'output': str(output), 'sha256': sha(output.read_bytes()),
                      'only_field_bits': bits, 'subject_reports_equal': result['full_subject_reports_equal_across_phases']}))


if __name__ == '__main__':
    main()
