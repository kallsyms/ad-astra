#!/usr/bin/env python3
"""Qualify the retained Crota Knight/Wizard CandidateSet source and whole writer."""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys

ROOT = Path(__file__).resolve().parents[4]
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT / 'tools'))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from package_component_graph import layout
from package_placement import squad_candidates
from package_squad_spatial import placement_sources
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

ELF_SHA = 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'


def sha(data):
    return hashlib.sha256(data).hexdigest()


def pin(path):
    path = path.resolve()
    data = path.read_bytes()
    return {'path': str(path.relative_to(ROOT)), 'bytes': len(data), 'sha256': sha(data)}


def present(fields, offset):
    matches = [field for field in fields if field['offset'] == offset]
    assert len(matches) == 1 and matches[0]['present'], offset
    return matches[0]['value']


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--writer-json', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    graph_path = ROOT / '.d1/static-encounter-semantics-20261008/crota-semantic-graph.json'
    graph = json.loads(graph_path.read_text())
    assert pin(graph_path)['sha256'] == '0a25f46d5f9ed9bfb94412e27c5ad63b1f9932bf227a039afc52e78eeac548d6'
    old_bindings_path = ROOT / 'captures/ps3/analysis/20261007-encounter-workflow/finale-followup-bindings.json'
    old_bindings = json.loads(old_bindings_path.read_text())
    assert old_bindings['tower_followups']['registry'] == 'cbf226c5'
    assert old_bindings['tower_followups']['candidate_sets'] == [
        ['810964df'], ['81096219'], ['81096219']]
    bindings, sources = [], {}
    tag_root = ROOT / '.d1/encounter-research-20261007/tags'
    for index, config, definition in [(31, '8108e426', '8108e366'), (32, '8108e427', '8108e367')]:
        rows = [row for row in graph['controllers'] if
                (row['key'], row['variant'], row['index']) == ('cbf226c5', 1, index)]
        assert len(rows) == 1
        row = rows[0]
        assert (row['config_tag'], row['squad_definition'], row['component_class'],
                row['map_bubble'], row['auth_schema'], row['sense_schema']) == (
                    config, definition, '808007bc', 4, '8080071e', '80800357')
        config_path = next(tag_root.glob(config + '_ref-80800861_*.bin'))
        config_blob = config_path.read_bytes()
        config_layout = layout(config_blob)
        assert config_layout['definition'] == {'offset': 0x3e4, 'schema': '808005a7'}
        definition_path = next(tag_root.glob(definition + '_ref-808012d9_*.bin'))
        blob = definition_path.read_bytes()
        assert sha(blob) == old_bindings['sources'][definition]['sha256']
        members = squad_candidates(blob)
        assert len(members) == 1
        templates = [[candidate['placement']['template'] for candidate in tier]
                     for tier in members[0]['tiers']]
        assert templates == [['810964df'], ['81096219'], ['81096219']]
        assert all(len(tier) == 1 and tier[0]['unknown_08'] == 1
                   for tier in members[0]['tiers'])
        sources[definition] = {
            'source': pin(definition_path), 'members': members,
            'placement_sources': placement_sources(blob),
            'one_category_and_one_weighted_alternative_per_array': True,
        }
        bindings.append({'sensor': f'cbf226c5:1:{index}', 'Current': 32,
                         'catalog_declaration': row, 'config': pin(config_path),
                         'config_layout': config_layout})
    entities = {}
    for tag in ['810964df', '81096219']:
        path = next(tag_root.glob(tag + '_ref-80800734_*.bin'))
        assert pin(path)['sha256'] == old_bindings['sources'][tag]['sha256']
        entities[tag] = {'source': pin(path),
                         'components': graph['definitions'][tag]['components']}
    assert entities['810964df']['components'] != entities['81096219']['components']

    elf_path = ROOT / '.d1/ps3-capture/EBOOT.1.24.elf'
    elf_data = elf_path.read_bytes()
    assert sha(elf_data) == ELF_SHA
    phoff = struct.unpack_from('>Q', elf_data, 32)[0]
    phsize, phcount = struct.unpack_from('>HH', elf_data, 54)
    loads = [struct.unpack_from('>IIQQQQQQ', elf_data, phoff + i * phsize)
             for i in range(phcount)]
    loads = [row for row in loads if row[0] == 1 and row[5]]
    assert all(row[3] - row[2] == 0x10000 for row in loads)
    existing_path = ROOT / 'progress_logs/2026-10-26-visual-semantics/infrastructure/squad-candidate-set001/native-contract001.json'
    existing = json.loads(existing_path.read_text())
    spans = []
    for span in existing['spans']:
        start, end = int(span['start_va'], 16), int(span['end_va_exclusive'], 16)
        load = next(row for row in loads if row[3] <= start < end <= row[3] + row[5])
        assert load[1] & 1, 'source span must be executable PT_LOAD'
        offset = load[2] + start - load[3]
        data = elf_data[offset:offset + end - start]
        assert data.hex() == span['hex'] and sha(data) == span['sha256']
        spans.append({**span, 'PT_LOAD_va': f'{load[3]:08x}', 'file_offset': offset})
    native = NativeSchemaReader(ElfImageClient(elf_path, 0x10000))
    outer, _ = native.layout(0x8080071e)
    inner, _ = native.layout(0x808015e1)
    assert outer[4].object_offset == 0x40 and outer[4].nested_handle == 0x808015e1
    assert [(field.object_offset, field.bit_width, field.aux0) for field in inner] == [
        (0, 2, 1), (1, 2, 1), (2, 2, 1), (3, 3, 1)]
    writer_controls = []
    previous_fields = None
    for row in json.loads(args.writer_json.read_text()):
        frame = sensor_records(bytes.fromhex(row['whole_s05_hex']), include_payload=True)
        assert not frame['stream_start'] and frame['enabled'] is None
        assert len(frame['records']) == 1
        record = frame['records'][0]
        assert (record['key'], record['variant'], record['index']) == ('cbf226c5', 1, 31)
        assert (record['payload_hex'], record['bits']) == (row['record_hex'], row['record_bits'])
        bits = Bits(bytes.fromhex(record['payload_hex']))
        assert bits.u(1) == 0 and bits.u(1) == 1
        fields = native.read(bits, 0x8080071e)
        assert bits.u(1) == 0 and bits.pos == record['bits']
        padding = len(bytes.fromhex(record['payload_hex'])) * 8 - bits.pos
        assert 0 <= padding < 8 and bits.u(padding) == 0
        selected = present(fields, '40')
        assert [present(selected, str(i)) - 1 for i in range(4)] == [row['candidate_set'], 0, 0, 0]
        other_fields = [field for field in fields if field['offset'] != '40']
        if previous_fields is not None:
            assert other_fields == previous_fields, 'unrequested authority cochange'
        previous_fields = other_fields
        writer_controls.append({'candidate_set': row['candidate_set'], 'record_bits': record['bits'],
                                'whole_body_sha256': sha(bytes.fromhex(row['whole_s05_hex'])),
                                'all_authority_fields': fields, 'complete_consumption': True})
    assert [row['candidate_set'] for row in writer_controls] == [0, 1, 2]
    result = {
        'id': 'crota-candidate-set-source001', 'status': 'offline_source_and_whole_writer_only',
        'field': 'SquadMemberSelection.CandidateSet', 'field_index': 62,
        'runtime_per_integer_claims': [], 'canonical_elf_sha256': ELF_SHA,
        'retained_graph': pin(graph_path), 'existing_source_contract': pin(existing_path),
        'existing_authored_binding': pin(old_bindings_path), 'bindings': bindings,
        'definitions': sources, 'entities': entities, 'native_spans': spans,
        'native_field': vars(outer[4]), 'member_selection_fields': [vars(field) for field in inner],
        'whole_writer_input': pin(args.writer_json), 'whole_writer_native_decode': writer_controls,
        'planned_visible_contrast': 'Fresh exact Knight-template member at0 versus exact Wizard-template member at1. Later matched originals must show the attributed model; no rank/color/attack or generic difficulty assertion.',
        'scope_limits': [
            'Source declaration does not prove live residency, authority applicability, placement success or visibility.',
            'Sets1/2 contain the same template and arguments; live plan uses only0→1, not an identical-template sweep.',
            'Minus1 is signed before-array indexing, not a qualified universal disabled/default/random sentinel; no live minus1 request.',
            'Fresh Generation and common count0→1 rearm accompany allocations; no transformation of an existing actor or spawn instant pixel claim.',
            'Whole S05 fixture uses the current typed production writer and exact authored key, not an admitted queued transport or live result.',
            'No MemberSelection parent, unresolved companion bytes, initial74, prior placement/seed or other field grade transfer.',
        ],
    }
    with args.output.open('x') as stream:
        json.dump(result, stream, indent=2)
        stream.write('\n')
    print(json.dumps({'source': str(args.output), 'sha256': sha(args.output.read_bytes()),
                      'native_spans': len(spans), 'whole_bodies': len(writer_controls)}))


if __name__ == '__main__':
    main()
