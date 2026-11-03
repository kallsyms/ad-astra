#!/usr/bin/env python3
"""Join ordinary Ghost F4 and full owned F12 on their actual wire connection."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

from decode_moon_owned_team001 import field


def matches_capture(authority, binding):
    native = binding['native']
    if field(authority, '0') != 0x80000000 + binding['target']['sensed_generation'] or field(authority, '4') != 1:
        return False
    arguments = field(field(authority, '10'), '10')
    if len(arguments) != 2:
        return False
    first, capture = [field(argument, '40') for argument in arguments]
    if first['handle'] != '80802140' or capture['handle'] != '808029fe':
        return False
    def reference(fields):
        return [field(fields, '0'), field(fields, '4') - 1, field(fields, '6') - 32768]
    expected = [0x25211add, 33, 222]
    fields = capture['fields']
    return (reference(field(first['fields'], '4')) == expected and
            reference(field(fields, '10')) == native['filter'] == expected and
            field(fields, '0') == 0x80000000 + native['revision'] and
            field(fields, '4') == 0x80000000 + native['reset_revision'] and
            field(fields, '8') == native['hold_reset'] == 0)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ('trace', 'binding', 'elf', 'tools', 'output'):
        parser.add_argument('--' + name, type=Path, required=True)
    args = parser.parse_args()
    binding = json.loads(args.binding.read_text())
    assert binding['target']['key'] == '25211add' and binding['target']['index'] == 41
    assert binding['target']['sensed_has_live_entity'] and binding['native']['effective_contact_mask'] == 1
    assert binding['native']['filter'] == [0x25211add, 33, 222] and binding['native']['hold_reset'] == 0
    character = binding['character_key']
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits
    elf_sha = hashlib.sha256(args.elf.read_bytes()).hexdigest()
    assert elf_sha == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    original = args.trace.read_bytes()
    rows, incomplete = [], 0
    for line in original.splitlines(keepends=True):
        if not line.endswith(b'\n'):
            incomplete = len(line)
            continue
        row = json.loads(line)
        if row.get('id') != 9:
            continue
        raw = bytes.fromhex(row['payload_hex'])
        if len(raw) < 17 or int.from_bytes(raw[9:13], 'big') != 5:
            continue
        assert len(raw) == 17 + int.from_bytes(raw[13:17], 'big')
        rows.append((row, sensor_records(raw[17:], True)['records']))
    controls = []
    for row, records in rows:
        for record in records:
            if (record['key'], record['variant'], record['index']) != ('25211add', 4, 41) or record['bits'] <= 3:
                continue
            bits = Bits(bytes.fromhex(record['payload_hex']))
            reset, present = bits.u(1), bits.u(1)
            if not present:
                continue
            authority = native.read(bits, 0x808007d9)
            sense = bits.u(1)
            if sense:
                bits.u(1); bits.u(1)
                if bits.u(1):
                    native.read(bits, 0x80800387)
                bits.u(32)
            assert bits.pos == record['bits']
            if matches_capture(authority, binding):
                controls.append(dict(frame=row['frame_order'], frame_ts=row['frame_ts'],
                    conn_index=row['conn_index'], reset=reset, sense_present=sense,
                    original_record=record, native_authority=authority))
    assert controls and len({row['conn_index'] for row in controls}) == 1
    connection = controls[-1]['conn_index']
    matches = []
    for row, records in rows:
        if row['conn_index'] != connection:
            continue
        for record in records:
            if record['key'] != 'eaaf16e2' or record['variant'] != 12 or record['bits'] <= 2:
                continue
            bits = Bits(bytes.fromhex(record['payload_hex']))
            reset, present = bool(bits.u(1)), bool(bits.u(1))
            if not present:
                continue
            authority = native.read(bits, 0x808022a5)
            sense = bool(bits.u(1))
            if sense:
                bits.u(1); bits.u(1)
                if bits.u(1):
                    native.read(bits, 0x80802c30)
                bits.u(32)
            assert bits.pos == record['bits']
            child = field(authority, '3c')
            if field(child, '0') != character:
                continue
            team = field(child, '9') - 3
            assert 0 <= team < 32
            matches.append(dict(frame=row['frame_order'], frame_ts=row['frame_ts'],
                conn_index=connection, reset=reset, sense_present=sense,
                original_record=record, native_authority=authority,
                consumed_bits=bits.pos, character_key=f'{character:016x}', team=team))
    assert matches and len({record['original_record']['index'] for record in matches}) == 1
    assert len({record['team'] for record in matches}) == 1
    output = dict(qualified=True, actual_team=matches[-1]['team'], character_key=f'{character:016x}',
        source_connection=connection, ordinary_Ghost_F4=controls, F12=matches,
        trace_snapshot_bytes=len(original), ignored_incomplete_tail_bytes=incomplete,
        trace_snapshot_sha256=hashlib.sha256(original).hexdigest(), pristine_elf_sha256=elf_sha,
        scope='Ordinary Ghost F4 full authority matches fresh native generation/revision/reset/released A222; same connection full F12 matches fresh owned character. No private Filter request or assumed Team0.')
    with args.output.open('x') as stream:
        json.dump(output, stream, indent=2)
        stream.write('\n')
    print(json.dumps(dict(qualified=True, actual_team=output['actual_team'], character_key=output['character_key'], matches=len(matches))))


if __name__ == '__main__':
    main()
