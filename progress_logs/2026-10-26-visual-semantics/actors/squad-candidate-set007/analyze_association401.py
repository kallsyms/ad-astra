"""Reproduce a bounded CandidateSet0→owned Knight association from closed353."""
import argparse
import hashlib
import json
import math
from pathlib import Path
import struct
import sys


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ('input', 'view', 'image', 'framing', 'source', 'elf', 'tools', 'output'):
        parser.add_argument('--' + name, type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from decode_candidate004 import RecordDecoder
    original = json.loads(args.input.read_text())
    view = json.loads(args.view.read_text())
    source = json.loads(args.source.read_text())
    framing = json.loads(args.framing.read_text())
    elf = args.elf.read_bytes()
    assert hashlib.sha256(elf).hexdigest() == source['canonical_elf_sha256']
    phoff = struct.unpack_from('>Q', elf, 32)[0]
    size, count = struct.unpack_from('>HH', elf, 54)
    segments = [struct.unpack_from('>IIQQQQQQ', elf, phoff + index * size) for index in range(count)]
    spans = []
    for span in source['native_spans']:
        start, end = int(span['start_va'], 16), int(span['end_va_exclusive'], 16)
        matches = [row for row in segments if row[0] == 1 and row[1] & 1
                   and row[3] <= start < end <= row[3] + row[5]]
        assert len(matches) == 1
        segment = matches[0]
        offset = segment[2] + start - segment[3]
        raw = elf[offset:offset + end - start]
        assert raw.hex() == span['hex'] and hashlib.sha256(raw).hexdigest() == span['sha256']
        for label in ('before', 'after'):
            reads = view[label]['raw_installed_reads']
            observed = b''.join(reads[str(address)].to_bytes(4, 'big') for address in range(start, end, 4))
            assert observed == raw
        spans.append(dict(role=span['role'], start_va=span['start_va'], file_offset=offset,
                          bytes=len(raw), sha256=hashlib.sha256(raw).hexdigest(),
                          both_actual_native_brackets_match=True))
    decoder = RecordDecoder(args.elf)
    decoded = []
    authority_absent_records = []
    for item in original['selected_before_A365']:
        row = item['original_line']
        assert row['conn_index'] == original['connection']
        payload = bytes.fromhex(row['payload_hex'])
        assert len(payload) == 17 + int.from_bytes(payload[13:17], 'big')
        assert int.from_bytes(payload[9:13], 'big') == 5
        parsed = sensor_records(payload[17:], include_payload=True)
        records = [record for record in parsed['records']
                   if (record['key'], record['variant'], record['index']) == ('cbf226c5', 1, 31)]
        assert len(records) == 1 and records[0] == item['record']
        record = records[0]
        flags = bytes.fromhex(record['payload_hex'])[0]
        if not flags & 0x40:
            assert record['bits'] == 3 and flags in (0, 0x80)
            authority_absent_records.append(dict(frame=row['frame_order'], record=record,
                reset=bool(flags & 0x80), authority_present=False, sensed_present=False,
                limit='Earlier complete control record; no authority fields are present.'))
            continue
        value = decoder.decode(record)
        assert value['member_selection'] == [0, 0, 0, 0]
        assert value['generation'] == 1 and value['counts'] == [1]
        assert value['seed'] == 2484556027
        assert value['AIObjective'] == dict(Registry=0xCBF226C5, Family=3, Index=4)
        assert value['selector'] == 8 and value['attachment'] == 5
        decoded.append(dict(frame=row['frame_order'], timestamp=row['frame_ts'], epoch=parsed['epoch'],
                            sequence=parsed['sequence'], body_sha256=hashlib.sha256(payload[17:]).hexdigest(),
                            record=record, decoded=value))
    assert len(decoded) == 1
    selected = source['definitions']['8108e366']['members'][0]['tiers'][0]
    assert len(selected) == 1 and selected[0]['placement']['template'] == '810964df'
    assert digest(args.image) == view['image_sha256']
    assert view['visible_member_reviewed'] is True
    assert framing['status'] == 'fresh_native_original_ready_for_actual_model_review'
    image_command = next(row for row in framing['commands'] if row['label'] == 'original')
    assert view['before']['end_unix'] < image_command['finished_unix'] < view['after']['start_unix']
    identities, native = [], []
    for label in ('before', 'after'):
        row = view[label]
        assert row['qualified'] and row['process'] == view['process'] and row['guardian'] == view['guardian']
        authority = row['authority']
        assert authority['MemberSelection'] == [0, 0, 0, 0]
        assert authority['DesiredMemberCounts'] == [1] and authority['Generation'] == 1
        assert authority['SpawnSeed'] == decoded[0]['decoded']['seed']
        assert row['generation_applied'] and row['cached_generation'] == 1
        assert bytes.fromhex(row['authority_raw_hex'])[0x40:0x44] == bytes(4)
        members, content = row['member_positions'], row['selected_member_content']
        assert members['member_count'] == 1 and not members['unresolved']
        assert len(members['targets']) == len(content) == 1
        member, actual = members['targets'][0], content[0]
        target = actual['target']
        assert member['owner'] == actual['owner'] == target['owner']
        assert member['entity_address'] == target['entity']
        assert actual['actual_template'] == '810964df' and target['definition'] == 0x810964DF
        bracket = target['content_bracket']
        assert bracket['header_pair'] == bracket['header_after'] == [0x810964DF, member['owner']]
        assert bracket['entity_before'] == bracket['entity_after']
        assert bracket['resolved_before'] == bracket['resolved_after'] == target['unit']
        identity = {key: member[key] for key in ('member_token', 'actor_handle', 'owner', 'entity_address')}
        identities.append(identity)
        camera = row['living']['actor']['camera']
        delta = [end - start for start, end in zip(camera['position'], member['position'])]
        depth = sum(a * b for a, b in zip(camera['forward'], delta))
        native.append(dict(label=label, start_unix=row['start_unix'], end_unix=row['end_unix'],
                           identity=identity, actual_template=actual['actual_template'],
                           member_position=member['position'], camera=camera,
                           root_distance_metres=math.dist(camera['position'], member['position']),
                           forward_depth_metres=depth))
    assert identities[0] == identities[1]
    result = dict(status='bounded_observational_association_reproduced',
        received_full_authority=decoded, earlier_authority_absent_records=authority_absent_records,
        native_spans=spans, native_original_brackets=native,
        image_sha256=digest(args.image), image_review=view['actual_model_review'],
        static_selection=dict(category=0, candidate_set=0, definition='8108e366', template='810964df'),
        limits=['Association only; B never executed and no causal selector swap was observed.',
                'Camera geometry supports attribution; pixels/HUD were directly reviewed, not inferred from positions.',
                'No Wizard, other candidate value, rank, attack, AI, initial alias or parent-container grade.',
                'Original inconclusive trials and visual swap gap remain historical.'])
    args.output.write_text(json.dumps(result, indent=2) + '\n')


if __name__ == '__main__':
    main()
