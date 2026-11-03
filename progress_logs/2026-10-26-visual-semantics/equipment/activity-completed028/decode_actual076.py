#!/usr/bin/env python3
"""Independently consume the actual 028 initial/final resources and movie events."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


BASE = Path(__file__).resolve().parent
REPO = BASE.parents[3]
sys.path.insert(0, str(REPO / 'tools'))
from analyze_bap7b_capture import parse_bap7b_payload
from analyze_bap_activity_launches import parse_proto_fields
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits, authority


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def metadata(row):
    return {key: row[key] for key in ('conn_index', 'frame_order', 'frame_ts', 'context', 'id', 'direction')}


def consume(native, raw, schema):
    bits = Reader(raw)
    tree = native.read(bits, schema)
    used, padding = bits.nbit, bits.remaining()
    assert 0 <= padding < 8 and bits.u(padding) == 0
    return tree, {'schema': f'{schema:08x}', 'consumed_bits': used, 'zero_padding_bits': padding}


def incident(raw):
    bits = Bits(raw)
    events = [bits.u(12) for _ in range(bits.u(5))]
    arguments = [bits.u(32) for _ in range(bits.u(5))] if bits.u(1) else None
    payload = bytes(bits.u(8) for _ in range(bits.u(9)))
    used = bits.pos
    padding = len(raw) * 8 - used
    assert 0 <= padding < 8 and bits.u(padding) == 0
    return events, arguments, payload, {'consumed_bits': used, 'zero_padding_bits': padding}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--records', type=Path, required=True)
    parser.add_argument('--lifecycle', type=Path, required=True)
    parser.add_argument('--db', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    records = [json.loads(line) for line in args.records.read_text().splitlines()]
    lifecycle = [json.loads(line) for line in args.lifecycle.read_text().splitlines()]
    db = json.loads(args.db.read_text())
    initial = json.loads((BASE / 'initial-DB027.json').read_text())
    expected_initial = initial['character']['native_values']
    expected_final = json.loads(db['after']['character']['progression_json'])['native_values']
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    targets = {'60000019d757b340', '60000019d757b343'}
    phases, item_payloads = [], []
    for name, frame, expected in [('before', 31, expected_initial), ('after', 635, expected_final)]:
        row = next(row for row in records if row['frame_order'] == frame)
        phase = {'phase': name, 'message': metadata(row), 'payload_sha256': sha(bytes.fromhex(row['payload_hex'])),
                 'records': [], 'targets': [], 'references': [], 'tombstones': []}
        payloads = {}
        for parent in parse_bap7b_payload(row, bytes.fromhex(row['payload_hex'])):
            assert parent.parent_type == 4 and parent.parent_key == 0x400000000abad13f
            for child in parent.children:
                key = f'{child.key:016x}'
                record = {'parent_type': parent.parent_type, 'parent_key': f'{parent.parent_key:016x}',
                          'token': f'{child.token:08x}', 'key': key, 'bytes': len(child.payload),
                          'sha256': sha(child.payload)}
                phase['records'].append(record)
                if not child.payload:
                    record['tombstone'] = True
                    phase['tombstones'].append(key)
                    continue
                schema = {0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732}.get(child.token)
                if schema is None:
                    schema = native.client.schema_handle_for_token(child.token)[0]
                tree, consumed = consume(native, child.payload, schema)
                record.update(consumed)
                if schema == 0x80801732:
                    payloads[key] = child.payload
                    if key in targets:
                        phase['targets'].append({'key': key, 'raw_kind': tree[3]['value'],
                                                 'root6': [v[0]['value'] - 0x80000000 for v in tree[6]['value']]})
                if schema == 0x80801714:
                    if tree[12]['present']:
                        values = [v[0]['value'] - 0x80000000 for v in tree[12]['value']]
                        assert len(values) == 1024 and values == expected
                        record.update(all1024_equal_snapshot=True, source86=values[86])
                    if tree[3]['present']:
                        for slot, entry in enumerate(tree[3]['value'][1]['value']):
                            value = entry[0]['value']
                            ref_key = f"{value[1]['value']:016x}"
                            if ref_key in targets:
                                phase['references'].append({'slot': slot, 'key': ref_key, 'raw_kind': value[0]['value']})
        assert any(record.get('all1024_equal_snapshot') for record in phase['records'])
        phases.append(phase)
        item_payloads.append(payloads)
    before, after = phases
    assert before['targets'] == [{'key': '60000019d757b340', 'raw_kind': 39137, 'root6': [0] * 8}]
    assert after['targets'] == [{'key': '60000019d757b343', 'raw_kind': 39138, 'root6': [0] * 8}]
    assert '60000019d757b340' in after['tombstones']
    assert any(ref['key'] == '60000019d757b343' and ref['raw_kind'] == 39138 for ref in after['references'])
    common = sorted((set(item_payloads[0]) & set(item_payloads[1])) - targets)
    assert all(item_payloads[0][key] == item_payloads[1][key] for key in common)
    assert set(item_payloads[0]) - set(item_payloads[1]) == {'60000019d757b340'}
    assert set(item_payloads[1]) - set(item_payloads[0]) == {'60000019d757b343'}

    movies, results, currents, launches, authority_refusals = [], [], [], [], []
    result_row = db['after']['native_results'][0]
    request = json.loads(result_row['request_json'])
    for row in lifecycle:
        raw = bytes.fromhex(row['payload_hex'])
        if row['id'] == 42:
            fields = parse_proto_fields(raw)
            body = next(field.body for field in fields if field.number == 11)
            selection = parse_proto_fields(body)
            response = next(candidate for candidate in lifecycle if candidate['id'] == 43 and
                            candidate['conn_index'] == row['conn_index'] and candidate['context'] == row['context'])
            assert bytes.fromhex(response['payload_hex'])[:2] == b'\x00\xc8'
            launches.append({'request': metadata(row), 'response': metadata(response),
                             'selection_hex': body.hex(), 'selection': {field.number: field.value for field in selection}})
        if row['id'] not in (8, 9):
            continue
        kind = int.from_bytes(raw[9:13], 'big')
        body = raw[21:] if row['id'] == 8 else raw[17:]
        assert len(body) == int.from_bytes(raw[13:17], 'big')
        if row['id'] == 8 and kind == 0x15:
            try:
                parsed = authority(body, allow_unparsed_tail=True)
            except ValueError as error:
                authority_refusals.append({'message': metadata(row), 'body_sha256': sha(body),
                                           'diagnostic': str(error)})
                continue
            if 'current' in parsed:
                currents.append({'message': metadata(row), 'current': parsed['current'],
                                 'scope': 'Existing shared authority-prefix decoder; unrelated tail remains unparsed.'})
        if kind != 0x12:
            continue
        events, arguments, payload, framing = incident(body)
        if row['id'] == 8 and events in ([2120], [1393], [734]):
            assert not arguments
            tree, consumed = consume(native, payload, 0x80800792)
            subject, player, sensor = tree[0]['value'][1]['value'], tree[1]['value'], tree[2]['value']
            assert subject[0]['value'] - 1 == 1
            assert subject[1]['value'] == player[0]['value'] == 0x2000000011f35ec8
            assert sensor[1]['value'] - 1 == 6 and sensor[2]['value'] - 0x8000 == 0
            movies.append({'message': metadata(row), 'events': events, 'serial': tree[0]['value'][0]['value'],
                           'character_key': f"{player[0]['value']:016x}",
                           'sensor': {'registry': f"{sensor[0]['value']:08x}", 'family': 6, 'index': 0},
                           'framing': framing, 'payload': consumed, 'payload_sha256': sha(payload)})
        if row['id'] == 9 and events == [789, 2305, 1620, 509]:
            assert not arguments and sha(body) == request['payload_sha256']
            tree, consumed = consume(native, payload, 0x80800595)
            assert tree[1]['value'][0]['value'] == 0x2000000011f35ec8
            assert tree[4]['value'] == request['activity_hash'] == 4239017990
            results.append({'message': metadata(row), 'events': events, 'framing': framing,
                            'payload': consumed, 'character_key': '2000000011f35ec8',
                            'activity_hash': tree[4]['value'], 'whole_incident_sha256': sha(body),
                            'DB_request_payload_hash_equal': True, 'tree': tree})
    assert [entry['events'] for entry in movies] == [[2120], [734]]
    assert len(results) == 1
    assert movies[1]['message']['frame_order'] < results[0]['message']['frame_order'] < after['message']['frame_order']
    assert [launch['selection'][1] for launch in launches] == [0xcaa57e4e, 0xfcaa4806]
    assert any(row['current']['index'] == row['current']['ordinal'] == 104 for row in currents)
    assert any(row['current']['index'] == row['current']['ordinal'] == 1 for row in currents)
    output = {
        'id': 'activity-completed028-actual-native076', 'status': 'complete_actual_initial_and_result_resources_decoded',
        'inputs': [{'path': str(path), 'sha256': sha(path.read_bytes())}
                   for path in (args.records, args.lifecycle, args.db, BASE / 'initial-DB027.json')],
        'ELF_sha256': sha(elf.read_bytes()), 'phases': phases,
        'total_records': sum(len(phase['records']) for phase in phases),
        'complete_bodies': sum(not record.get('tombstone') for phase in phases for record in phase['records']),
        'held_companion_item_payloads': {'count': len(common), 'keys': common, 'byte_equal': True},
        'native_scalar_changes': [{'slot': i, 'before': a, 'after': b}
                                  for i, (a, b) in enumerate(zip(expected_initial, expected_final)) if a != b],
        'launches': launches, 'native_movie_incidents': movies, 'native_result': results,
        'actual_current_prefixes': currents, 'other_authority_prefix_refusals': authority_refusals,
        'limits': [
            'Completed190 status/Results is disclosed earned-snapshot presentation preparation.',
            'Normal192 movie was unskipped; actual native Started and Retired incidents are retained. No separate Ended incident was emitted or claimed.',
            'The typed activity result is not gameplay completion, an activity-award fact, extra XP, or an isolated binding-selector contrast.',
            'Prepared DB predates normal companion reconciliation at source36/48; the actual strict initial publication independently matches initial027 and holds those companions for the measured source86 transition.',
        ],
    }
    assert output['native_scalar_changes'] == [{'slot': 86, 'before': 600, 'after': 700}]
    assert not args.output.exists()
    args.output.write_text(json.dumps(output, indent=2) + '\n')
    print(json.dumps({'path': str(args.output), 'sha256': sha(args.output.read_bytes()),
                      'records': output['total_records'], 'bodies': output['complete_bodies'],
                      'held_items': len(common), 'native_scalar_changes': output['native_scalar_changes']}))


if __name__ == '__main__':
    main()
