#!/usr/bin/env python3
"""Check the retained StartingCursor trial's separate native revision input."""
import hashlib
import json
from pathlib import Path
import struct
import sys

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[2]
BASE = HERE.parent
sys.path.insert(0, str(REPO / 'tools'))
from analyze_story_sensors import sensor_records
from decode_bap_schema_bits import ElfImageClient
from elf_ppc_refs import parse_sections
from offline_actor_record import decode_actor_record
from offline_schema_record import NativeSchemaReader


def sha(data):
    return hashlib.sha256(data).hexdigest()


def pin(path):
    data = path.read_bytes()
    return {'path': str(path.relative_to(REPO)), 'sha256': sha(data), 'bytes': len(data)}


def main():
    directory = BASE / 'actors/starting-cursor001'
    actual_path = directory / 'actual083/result.json'
    actual = json.loads(actual_path.read_text())
    assert sha(actual_path.read_bytes()) == '55aabffa7c15f1ff99b86c417d07c192ce9dc4a188cffb9682c596daeb84dd9d'
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    raw = elf.read_bytes()
    assert sha(raw) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    sections = parse_sections(raw)

    def native_bytes(address, length):
        section, = [section for section in sections if section.addr <= address
                    and address + length <= section.addr + section.size]
        offset = section.offset + address - section.addr
        return raw[offset:offset + length]

    source_plan = json.loads((directory / 'source-plan003.json').read_text())
    correction = json.loads((directory / 'progress-correction078.json').read_text())
    spans = source_plan['source_contract']['spans'] + correction['spans']
    for span in spans:
        current = native_bytes(int(span['start_va'], 16), span['bytes'])
        assert current.hex() == span['hex'] and sha(current) == span['sha256']
    words = list(struct.unpack('>8I', native_bytes(0x2571D0, 32)))
    assert words == [0x807F00B0, 0x809A0118, 0x7C032000, 0x41820080,
                     0x807F00B4, 0x907A0114, 0x807F00B0, 0x907A0118]
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    fields, _ = native.layout(0x80800512)
    revision, = [field for field in fields if field.object_offset == 0]
    assert revision.type_id == 5 and not revision.has_presence and revision.bit_width == 31 and revision.aux0 == 0
    # Independently reread closed original trace/NAS archive on a3950x. Only
    # these safe hashes returned; raw session tokens/whole trace stay private.
    original_frame_hashes = {
        1367: '8e673b27c9352ffcf161160800cde6c3e15529a2130f6c03cfeb24daffd56e94',
        1368: '375fe8e1f440489b18d915370cf314f2613dc9e7fe55cc517d1a244c6e538cf0',
        1370: 'b8f27050958af5fed36293efdbd3952c6be5a588394cf1929258868f8d0b139f',
        1374: '65e23bd39875b6404033ef393f6a5a2af29c73b1f0faf68cfc4f504233122ef8',
    }
    checks = []
    fixed_identity = fixed_controller = fixed_player = None
    for write, expected_revision in zip(actual['writes'], (3, 4, 5, 6), strict=True):
        frame, receipt = write['frame'], write['receipt']
        packet = bytes.fromhex(frame['whole_envelope_hex'])
        assert sha(packet) == original_frame_hashes[frame['frame_order']]
        assert len(packet) == 17 + int.from_bytes(packet[13:17], 'big')
        assert int.from_bytes(packet[9:13], 'big') == 5
        envelope = sensor_records(packet[17:], include_payload=True)
        assert envelope['epoch'] == 0 and envelope['sequence'] == frame['sequence']
        record, = [record for record in envelope['records'] if
                   (record['key'], record['variant'], record['index']) == ('cbf226c5', 2, 10)]
        assert record == frame['record'] and record['bits'] == 97
        decoded = decode_actor_record(record)
        assert not decoded['authority_reset'] and not decoded['sensed_present']
        authority = decoded['authority']
        assert 'generation' not in authority and authority['enabled']
        commands = authority['commands']
        assert commands['revision'] == receipt['result']['committed']['Commands']['Revision'] == expected_revision
        command, = commands['entries']
        assert command['key_schema'] == '8080079f' and command['value_schema'] == '808007b3'
        assert command['fields']['unknown_00'] == 0x1702F77D
        endpoint, = write['native']
        assert endpoint['command']['applied_revision'] == expected_revision
        assert endpoint['controller']['generation'] == 1
        assert not endpoint['controller']['initial_pending'] and not endpoint['controller']['update_pending']
        assert endpoint['player_context']['pid'] == 67 and endpoint['player_context']['start_ticks'] == 509889199
        assert endpoint['player_context']['current'] == 32
        if fixed_identity is None:
            fixed_identity, fixed_controller, fixed_player = endpoint['identity'], endpoint['controller'], endpoint['player_context']
        assert endpoint['identity'] == fixed_identity and endpoint['controller'] == fixed_controller and endpoint['player_context'] == fixed_player
        assert receipt['status'] == 'written'
        assert frame['frame_ts'] <= endpoint['read_start_unix'] < endpoint['read_end_unix'] < receipt['request']['deadline_unix_milli'] / 1000
        checks.append({'label': write['label'], 'frame': frame['frame_order'], 'frame_ts': frame['frame_ts'],
                       'whole_packet_sha256': sha(packet), 'sequence': envelope['sequence'],
                       'decoded_complete97bit_authority': decoded, 'native_applied_revision': expected_revision,
                       'actual_named_input': endpoint['toggle']['named_input_present'],
                       'actual_row41': endpoint['toggle']['interface_row41_selected'],
                       'native_read_start': endpoint['read_start_unix'], 'native_read_end': endpoint['read_end_unix']})
    assert [row['actual_named_input'] for row in checks] == [False, False, True, True]
    assert not actual['uncertain_write'] and actual['restoration_attempted']
    output = {'case_id': 'actors::go.bap.ActorCommandChanges.Revision', 'owner_row': 18,
        'source_id': 'sym_78b9086c81baebd0623c085e', 'proposed_status': 'verified-observational',
        'proposed_scope': 'In one owned Crota fixed-actor generation1/current32, actual committed F2 command revisions3/4/5/6 are received and consumed as the bound runtime appliedRevision at+118 while the corresponding one-Toggle programs skip/apply/restore the native named input. Canonical native equality comparison identifies this field as the program-update discriminator.',
        'source_gate': {'VA': '002571d0..002571ec', 'words': [f'{word:08x}' for word in words],
            'role': 'Compare incoming authority+B0 with runtime+118; equality skips the reload branch. A changed value copies cursor+B4 to+114 and revision+B0 to+118 before native loader00287cb4.'},
        'checks': checks, 'canonical_source_spans_rechecked': len(spans),
        'original_trace_reread_sha256': 'f10d1e090c23d5cb397385ce40ac1a8ed9c0e7dc053a2807938bd3bb71aa8636',
        'original_NAS_archive_reread_sha256': '706b9a4086b5a1f7005b226b86d24d258ca25f40f19fe2fe755f0ddad08ad938',
        'sparse_generation_limit': 'Original97-bit F2 delta omits generation; held generation1 is independently measured in the same native identity/allocation at all four endpoints, not supplied by a decoder default.',
        'limits': ['Observational native update-discriminator/consumed revision role; no independent sole-Revision causal/pixel claim.',
                   'Toggle state and supplied cursor cochange in earlier legs. No equal-revision changed-program control or general numeric order/wrap/replay semantics was tested.',
                   'Existing+114 progress correction078 retained; it is acknowledged end progress, not an immutable loaded starting cursor.',
                   'Existing owned-player100x assistance/restoration and quiet fixture remain disclosed in091; no raid progress/reward inheritance.',
                   'StartingCursor19 acceptance remains separate; Entries20, parent Commands, Enabled and other source IDs receive no new grade.'],
        'new_visual_experiments': 0, 'no_new_runtime_Go_source_inventory_ledger_or_aggregate_changes': True,
        'pins': [pin(actual_path), pin(directory / 'actual-proof091.json'), pin(directory / 'source-plan003.json'),
                 pin(directory / 'progress-correction078.json'), pin(directory / 'archive090.json'),
                 pin(BASE / 'identity/starting-cursor-actual-review096.json'), pin(REPO / 'tools/offline_actor_record.py'),
                 pin(REPO / 'tools/analyze_story_sensors.py'), pin(REPO / 'v2/internal/bap/actor_sensor_state.go'), pin(Path(__file__).resolve())]}
    (HERE / 'actor-command-revision-reuse050.json').write_text(json.dumps(output, indent=2) + '\n')


if __name__ == '__main__':
    main()
