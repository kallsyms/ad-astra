#!/usr/bin/env python3
"""Reproduce safe, complete F12 observations from closed Crota025/026 traces."""
import argparse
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

CHARACTER = 0x2000000011F35EC8
PLAYER = ('24c67333', 12, 4)
TRACES = {
    'A025': '595ff7ce460985682d1dc0f54fb8d8074e07ffc850fb94cee841eebd7d18be17',
    'B026': '9bae4db9225bb456e12d7b74dc907134fb588a9a93c3d3a7308e80543df48360',
}


def digest(data):
    return hashlib.sha256(data).hexdigest()


def active(fields, offset):
    field, = [field for field in fields if field['offset'] == offset]
    assert field['present'], offset
    return field['value']


def finish(bits):
    padding = len(bits.data) * 8 - bits.pos
    assert 0 <= padding < 8 and bits.u(padding) == 0
    return padding


def meta(row):
    return {key: row[key] for key in ('frame_order', 'frame_ts', 'conn_index', 'context')}


def incident(body):
    # The pristine 8080097d children specify 5/12-bit event count/elements,
    # optional argument vector, then a 9/8-bit byte count/vector. The generic
    # helper does not implement its zero-count non-array argument wrapper.
    bits = Bits(body)
    count = bits.u(5)
    assert count <= 25
    events = [bits.u(12) for _ in range(count)]
    arguments = None
    if bits.u(1):
        count = bits.u(5)
        assert count <= 25
        arguments = [bits.u(32) for _ in range(count)]
    count = bits.u(9)
    assert count <= 500
    payload = bytes(bits.u(8) for _ in range(count))
    return events, arguments, payload, finish(bits)


def summarize_core(fields):
    core = active(fields, '0')
    return {
        'ContentOrdinal': active(core, '0') - 0x80000000,
        'DefinitionHash': f"{active(core, '4'):08x}",
        'Unknown08_Ready': bool(active(core, '8')),
        'Unknown09_Started': bool(active(core, '9')),
        'Unknown0A': bool(active(core, 'a')),
        'Unknown0B': active(core, 'b') - 1,
        'Unknown0C': active(core, 'c') - 1,
    }


def native_lifetime(label, join_hardware_hash):
    number = label[1:]
    path = HERE.parents[1] / 'environment/phase-index021' / ('actual' + number) / ('native-join' + number + '.json')
    raw = path.read_bytes()
    document = json.loads(raw)
    samples = []

    def visit(value):
        if isinstance(value, dict):
            if 'logical_player' in value:
                samples.append(value)
            for child in value.values():
                visit(child)
        elif isinstance(value, list):
            for child in value:
                visit(child)

    visit(document)
    expected_process = [50, 510299428] if label == 'A025' else [57, 510535920]
    assert samples
    binding = samples[0]['logical_player']
    for sample in samples:
        assert sample['process'] == expected_process
        assert sample['logical_player'] == binding
        assert binding['character'] == CHARACTER and binding['current'] == 16
    owned = document['before']['owned_before'] if label == 'A025' else document['before_owned_body']['rows'][0]
    assert owned['hardware_sha256'] == join_hardware_hash
    if label == 'A025':
        assert samples[0]['avatar_word'] == '4dfac067'
        assert all(sample['avatar_word'] == 'ffffffff' for sample in samples[1:-1])
        assert samples[-1]['avatar_word'] == '77fac726'
    return {'source': str(path.relative_to(REPO)), 'sha256': digest(raw),
            'process': expected_process, 'same_logical_player_binding_all_samples': True,
            'logical_player_generation': binding['generation'],
            'native_hardware_hash_matches_C03': True,
            'samples': [{'started_unix': row['started_unix'], 'completed_unix': row['completed_unix'],
                         'avatar_word': row['avatar_word']} for row in samples],
            'generation_limit': 'Native local-datum generation60528, S05 owner generation1, manager load epoch0 and sceneEpoch1 are separate domains.'}


def decode_trace(label, path, native):
    raw = path.read_bytes()
    assert digest(raw) == TRACES[label]
    rows = [json.loads(line) for line in raw.splitlines()]
    result = {'trace_sha256': digest(raw), 'trace_bytes': len(raw),
              'joins': [], 'currents': [], 'F12_authority': [], 'F12_sense': [],
              'incidents': [], 'other_C06': [], 'owner_publications': []}
    hardware = None
    service_token = None
    load_epoch = None
    selected_keys = set()
    for row in rows:
        if row.get('kind') != 'bap_frame' or row.get('conn_index') != 1:
            continue
        packet = bytes.fromhex(row['payload_hex'])
        if row['id'] == 7:
            assert len(packet) == 139 and packet[:2] == bytes.fromhex('00c8')
            service_token = packet[3:11]
            continue
        if row['id'] not in (8, 9):
            continue
        request = row['id'] == 8
        offset = 21 if request else 17
        kind = int.from_bytes(packet[9:13], 'big')
        assert len(packet) == offset + int.from_bytes(packet[13:17], 'big')
        body = packet[offset:]
        if request and kind == 3:
            bits = Bits(body)
            fields = native.read(bits, 0x80800E98)
            padding = finish(bits)
            identity = active(fields, '10')
            assert active(identity, '18') == CHARACTER
            assert packet[:8] == body[4:12] == service_token
            hardware = body[12:20]
            result['joins'].append({**meta(row), 'complete_schema': '80800e98',
                                    'body_sha256': digest(body), 'padding_bits': padding,
                                    'account_key': f"{active(identity, '10'):016x}",
                                    'character_key': f'{CHARACTER:016x}',
                                    'hardware_sha256': digest(hardware),
                                    'outer_inner_latest_S07_tokens_equal': True})
        elif not request and kind == 5:
            envelope = sensor_records(body, include_payload=True)
            load_epoch = envelope['epoch']
            assert hardware is not None
            if envelope['owners']:
                assert all(owner['generation'] == 1 and owner['owner'] == int.from_bytes(hardware, 'big')
                           for owner in envelope['owners'])
                current_owner, = [owner for owner in envelope['owners'] if owner['slot'] == 16 >> 3]
                assert current_owner['enabled']
                result['owner_publications'].append({**meta(row), 'load_epoch': load_epoch,
                    'owner_generations': [1], 'owner_slots': [owner['slot'] for owner in envelope['owners']],
                    'Current16_ownership_slot': 2, 'Current16_ownership_generation': current_owner['generation'],
                    'all_owner_tokens_equal_C03_hardware': True})
            for record in envelope['records']:
                if record['variant'] != 12:
                    continue
                bits = Bits(bytes.fromhex(record['payload_hex']))
                reset, authority_present = bits.u(1), bits.u(1)
                authority = native.read(bits, 0x808022A5) if authority_present else None
                sensed_present = bits.u(1)
                if sensed_present:
                    bits.u(1)
                    bits.u(1)
                    if bits.u(1):
                        native.read(bits, 0x80802C30)
                    bits.u(32)
                assert bits.pos == record['bits']
                finish(bits)
                character = active(active(authority, '3c'), '0') if authority else 0
                if character:
                    assert character == CHARACTER
                    selected_keys.add((record['key'], record['variant'], record['index']))
                    result['F12_authority'].append({**meta(row), 'sensor': PLAYER,
                        'character_key': f'{character:016x}', 'reset': reset,
                        'complete_record_bits': record['bits'], 'core': summarize_core(authority),
                        'record_sha256': record['payload_sha256'], 'load_epoch': load_epoch})
        elif request and kind == 0x15:
            bits = Bits(body)
            assert bits.u(1) == 1
            fields = native.read(bits, 0x80800C56)
            padding = finish(bits)
            world_field, = [field for field in fields if field['offset'] == 'b8']
            if world_field['present']:
                current_field, = [field for field in world_field['value'] if field['offset'] == '0']
                if current_field['present']:
                    ref = current_field['value']
                    result['currents'].append({**meta(row), 'complete_schema': '80800c56',
                        'body_sha256': digest(body), 'padding_bits': padding,
                        'Current_Ordinal': active(ref, '0') - 1,
                        'Current_Index': active(ref, '8') - 0x80000000,
                        'Current_Hash': f"{active(ref, '4'):08x}"})
        elif request and kind == 6:
            bits = Bits(body)
            prefix = bits.u(10)
            decoded = []
            while bits.u(1):
                sensor = (f'{bits.u(32):08x}', bits.u(7) - 1, bits.u(16) - 32768)
                if sensor[1] != 12:
                    result['other_C06'].append({**meta(row), 'first_sensor': sensor,
                        'body_sha256': digest(body), 'limit': 'Outside F12 reuse; not decoded here.'})
                    break
                assert sensor == PLAYER and sensor in selected_keys and bits.u(1) == 1
                fields = native.read(bits, 0x80802C30)
                assert all(field['present'] for field in fields)
                assert all(field['present'] for field in active(fields, '0'))
                sequence = bits.u(32)
                assert active(active(fields, '3c'), '0') == 0
                assert prefix & 1 == 0 and (prefix >> 1) & 255 == load_epoch == 0
                decoded.append({'sensor': sensor, 'sequence': sequence, 'native_fields': fields,
                                'core': summarize_core(fields), 'sensed_CharacterKey': 0})
            else:
                padding = finish(bits)
                assert len(decoded) == 1 and padding == 3
                result['F12_sense'].append({**meta(row), 'body_hex': body.hex(),
                    'body_sha256': digest(body), 'complete_body_bits': len(body) * 8,
                    'prefix': prefix, 'load_epoch': (prefix >> 1) & 255,
                    'padding_bits': padding, 'record': decoded[0]})
        elif request and kind == 0x12:
            events, arguments, payload, padding = incident(body)
            assert not arguments
            item = {**meta(row), 'events': events, 'body_sha256': digest(body),
                    'complete_envelope': True, 'envelope_padding_bits': padding,
                    'payload_sha256': digest(payload), 'payload_bytes': len(payload)}
            if 606 in events:
                bits = Bits(payload)
                fields = native.read(bits, 0x80803021)
                item['payload_padding_bits'] = finish(bits)
                header = active(active(active(fields, '0'), '0'), '0')
                subject = active(header, '8')
                assert active(subject, '0') - 1 == 1 and active(subject, '8') == CHARACTER
                assert active(active(fields, '90'), '14') == CHARACTER
                item.update(payload_schema='80803021', serial=f"{active(header, '0'):08x}",
                            subject_kind=1, subject_key=f'{CHARACTER:016x}', victim_key=f'{CHARACTER:016x}')
            elif 469 in events:
                bits = Bits(payload)
                fields = native.read(bits, 0x80802DDB)
                item['payload_padding_bits'] = finish(bits)
                assert active(active(active(fields, '0'), '8'), '8') == CHARACTER
                assert active(active(fields, '20'), '0') == CHARACTER
                item.update(payload_schema='80802ddb', serial=f"{active(active(fields, '0'), '0'):08x}",
                            raw_enum18=active(fields, '18'), character_key=f'{CHARACTER:016x}')
            result['incidents'].append(item)
    assert len(result['joins']) == len(result['currents']) == len(result['owner_publications']) == 1
    assert selected_keys == {PLAYER}
    assert result['currents'][0]['Current_Index'] == 16
    expected_sequences = list(range(1, 6 if label == 'A025' else 5))
    assert [row['record']['sequence'] for row in result['F12_sense']] == expected_sequences
    assert all(row['record']['core']['ContentOrdinal'] == 16 >> 3 for row in result['F12_sense'])
    expected_dead = [False, False, True, True, False] if label == 'A025' else [False, False, True, False]
    assert [row['record']['core']['Unknown0A'] for row in result['F12_sense']] == expected_dead
    assert all(row['record']['core']['Unknown08_Ready'] for row in result['F12_sense'])
    assert [row['record']['core']['Unknown09_Started'] for row in result['F12_sense']] == [False] + [True] * (len(expected_sequences) - 1)
    baseline = result['F12_sense'][1]['record']['native_fields']
    first = copy.deepcopy(result['F12_sense'][0]['record']['native_fields'])
    next(field for field in active(first, '0') if field['offset'] == '9')['value'] = 1
    assert first == baseline
    death_fields = copy.deepcopy(result['F12_sense'][2]['record']['native_fields'])
    next(field for field in active(death_fields, '0') if field['offset'] == 'a')['value'] = 0
    assert death_fields == baseline
    assert result['F12_sense'][-1]['record']['native_fields'] == baseline
    if label == 'A025':
        intermediate = copy.deepcopy(result['F12_sense'][3]['record']['native_fields'])
        assert active(active(intermediate, '10'), '28') == 1
        next(field for field in active(intermediate, '0') if field['offset'] == 'a')['value'] = 0
        next(field for field in active(intermediate, '10') if field['offset'] == '28')['value'] = 0
        assert intermediate == baseline
    result['full_state_companion_checks'] = {
        'initial_to_started_only_native_Core09_changed': True,
        'started_to_death_only_native_Core0A_changed': True,
        'full_started_state_equals_final_recreated_state': True,
        'A025_intermediate_disclosure': 'Frame332 additionally sets player+10/+28 (current Unknown38); frame337 clears it. No causal isolation is claimed.' if label == 'A025' else None,
    }
    result['native_lifetime'] = native_lifetime(label, result['joins'][0]['hardware_sha256'])
    journal_path = HERE.parents[1] / 'environment/phase-index021' / ('actual' + label[1:]) / ('journal' + label[1:] + '.json')
    journal = json.loads(journal_path.read_text())
    if label == 'B026':
        journal = journal['events']
    death, = [row for row in result['incidents'] if 606 in row['events']]
    death_event, = [row for row in journal if row['event']['type'] == 'combat.report'
                   and row['event']['data'].get('kind') == 'death']
    assert death_event['event']['event_id'].endswith('/death/' + death['serial'])
    respawns = [row for row in journal if row['event']['type'] == 'player.respawned']
    if label == 'A025':
        respawn, = [row for row in result['incidents'] if set(row['events']) == {469, 2952, 174}]
        assert len(respawns) == 1 and respawns[0]['event']['event_id'].endswith('/respawn/' + respawn['serial'])
    else:
        assert not respawns
    result['journal_binding'] = {'source': str(journal_path.relative_to(REPO)),
        'sha256': digest(journal_path.read_bytes()), 'death_event': death_event,
        'ordinary_respawn_events': respawns,
        'B026_limit': 'Native recreated body follows synthetic PhaseIndex0→1, not an ordinary Square/player.respawned event.'}
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--a025', required=True, type=Path)
    parser.add_argument('--b026', required=True, type=Path)
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    elf_hash = digest(elf.read_bytes())
    assert elf_hash == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    core_fields, _ = native.layout(0x80800540)
    assert all(not field.has_presence for field in core_fields)
    assert [(field.object_offset, field.type_id, field.bit_width, field.aux0) for field in core_fields] == [
        (0, 5, 32, 0x80000000), (4, 9, 32, 0), (8, 2, 0, 0),
        (9, 2, 0, 0), (10, 2, 0, 0), (11, 3, 3, 1), (12, 3, 2, 1)]
    result = {'ELF_sha256': elf_hash, 'scope': 'Complete retained F12 C06 observations, not a field intervention.',
              'A025': decode_trace('A025', args.a025, native),
              'B026': decode_trace('B026', args.b026, native)}
    args.output.write_text(json.dumps(result, indent=2) + '\n')


if __name__ == '__main__':
    main()
