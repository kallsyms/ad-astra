#!/usr/bin/env python3
"""Decode closed1602 terminal feedback, retirement and exact Moon reward."""
import base64
import hashlib
import json
from pathlib import Path
import sqlite3
import sys

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/warsat-success1587')
sys.path.insert(0, '/home/nickgregory/d1-visual-semantics-20261026/shared/tools')
from analyze_bap7b_capture import parse_bap7b_payload
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def field(fields, offset):
    row, = [x for x in fields if x['offset'] == offset]
    return row['value'] if row['present'] else None


def selected(value, handle):
    found = []
    if isinstance(value, dict):
        if value.get('handle') == handle:
            found.append(value['fields'])
        for child in value.values():
            found.extend(selected(child, handle))
    elif isinstance(value, list):
        for child in value:
            found.extend(selected(child, handle))
    return found


def pad(bits, body):
    remaining = len(body) * 8 - bits.pos
    assert 0 <= remaining <= 7 and bits.u(remaining) == 0
    return remaining


def main():
    trace = ROOT / 'evidence/server1602/traces/decrypted_bap.jsonl'
    raw_trace = trace.read_bytes()
    assert raw_trace.endswith(b'\n')
    frames = [x for x in map(json.loads, raw_trace.splitlines()) if x.get('kind') == 'bap_frame']
    elf = Path('/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf')
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    reader = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    binding = json.loads((ROOT / 'evidence/window1602/terminal1602/fresh-owned-F12.json').read_text())
    connection, actual_team = binding['source_connection'], binding['actual_team']
    assert binding['character_key'] == '200000000ef35ec8' and actual_team == 0
    terminal = json.loads((ROOT / 'evidence/window1602/terminal1602/completed.json').read_text())['terminal']
    completion = terminal['event']['completed_at'] / 1000
    senses, authorities, resource_proof, private_bodies = [], [], [], []
    schemas = {39: 0x80802b18, 12: 0x80802c30, 4: 0x80800387, 1: 0x80800357,
               3: 0x80800830, 28: 0x808005c3, 2: 0x808005d9, 24: 0x8080048a, 37: 0x8080228d}
    for row in frames:
        packet = bytes.fromhex(row['payload_hex'])
        metadata = dict(frame=row['frame_order'], time=row['frame_ts'], connection=row['conn_index'],
                        context=row['context'], whole_packet_sha256=sha(packet))
        if row['id'] in (8, 9) and len(packet) >= 17:
            client = row['id'] == 8
            start = 21 if client else 17
            assert len(packet) == start + int.from_bytes(packet[13:17], 'big')
            kind = int.from_bytes(packet[9:13], 'big')
            body = packet[start:]
            if client and kind == 6 and row['conn_index'] == connection:
                assert packet[17:21] == bytes(4)
                bits = Bits(body)
                prefix = bits.u(10)
                assert prefix & 1 == 0
                records = []
                while bits.u(1):
                    key, family, index = bits.u(32), bits.u(7) - 1, bits.u(16) - 32768
                    assert bits.u(1) and family in schemas
                    fields = reader.read(bits, schemas[family])
                    sequence = bits.u(32)
                    record = dict(key=f'{key:08x}', family=family, index=index, sequence=sequence,
                                  schema=f'{schemas[family]:08x}', fields=fields)
                    capture = selected(fields, '8080244d')
                    if capture:
                        value, = capture
                        record['capture'] = dict(owner_team=field(value, '0') - 3,
                            hold_reset=field(value, '1'), reset_revision=field(value, '4') - 0x80000000,
                            owner_reset_revision=field(value, '8') - 0x80000000,
                            fraction_code=field(value, 'c'))
                    records.append(record)
                consumed = bits.pos
                padding = pad(bits, body)
                targets = [x for x in records if (x['key'], x['family'], x['index']) == ('25211add', 4, 41)]
                if targets:
                    target, = targets
                    senses.append(dict(metadata, body_hex=body.hex(), consumed_bits=consumed,
                                       zero_padding_bits=padding, prefix=prefix, records=records, target=target))
            if not client and kind == 5 and row['conn_index'] == connection:
                stream = sensor_records(body, True)
                for record in stream['records']:
                    if record['key'] != '25211add' or (record['variant'], record['index']) not in ((4, 41), (32, 0)):
                        continue
                    bits = Bits(bytes.fromhex(record['payload_hex']))
                    reset, present = bits.u(1), bits.u(1)
                    if not present:
                        continue
                    schema = 0x808007d9 if record['variant'] == 4 else 0x80802a1b
                    fields = reader.read(bits, schema)
                    if record['variant'] == 4:
                        assert bits.u(1) == 0
                        values = dict(generation=field(fields, '0') - 0x80000000, enabled=bool(field(fields, '4')))
                    else:
                        values = dict(phase=field(fields, '0') - 1, show_timer=bool(field(fields, '2c')),
                                      completed=field(fields, '30') - 0x80000000,
                                      player_mask=field(fields, '2c0') - 0x80000000)
                    assert bits.pos == record['bits']
                    authorities.append(dict(metadata, epoch=stream['epoch'], sequence=stream['sequence'],
                                            record=record, schema=f'{schema:08x}', consumed_bits=bits.pos, values=values))
        if row['id'] != 0x7b:
            continue
        for parent in parse_bap7b_payload(row, packet):
            for child in parent.children:
                history = child.token == 0xeb4b8439 and child.key == 0x200000000ef35ec8
                item = child.token == 0x0eb6ac38 and child.key == 0x60000019fa0091f7
                if not history and not item:
                    continue
                bits = Bits(child.payload)
                schema = 0x80801714 if history else 0x80801732
                fields = reader.read(bits, schema)
                consumed = bits.pos
                padding = pad(bits, child.payload)
                proof = dict(metadata, parent_type=parent.parent_type, parent_key=f'{parent.parent_key:016x}',
                             token=f'{child.token:08x}', key=f'{child.key:016x}', schema=f'{schema:08x}',
                             body_sha256=sha(child.payload), consumed_bits=consumed, zero_padding_bits=padding)
                if history:
                    if not fields[11]['present']:
                        continue
                    values = fields[11]['value']
                    assert len(values) == 2048
                    entry, = values[1229]
                    if not entry['present']:
                        continue
                    proof['history1229'] = entry['value']
                else:
                    proof['native_fields'] = fields
                resource_proof.append(proof)
                private_bodies.append(dict(metadata, token=proof['token'], key=proof['key'], body_hex=child.payload.hex()))
    captures = [x for x in senses if x['target'].get('capture')]
    nonlocal_rows = [x for x in captures if x['target']['capture']['owner_team'] == -2]
    owned_rows = [x for x in captures if x['target']['capture']['owner_team'] == actual_team]
    assert nonlocal_rows and owned_rows
    owned = owned_rows[0]
    assert owned['target']['capture']['reset_revision'] == 3 and owned['target']['capture']['hold_reset'] == 0
    assert abs(owned['time'] - completion) < .1
    inactive = [x for x in authorities if x['time'] >= completion and x['record']['variant'] == 4 and not x['values']['enabled']]
    assert inactive
    terminal_frame = inactive[0]['frame']
    selected_authorities = [x for x in authorities if x['frame'] == terminal_frame]
    assert {x['record']['variant'] for x in selected_authorities} == {4, 32}
    objective, = [x for x in selected_authorities if x['record']['variant'] == 32]
    assert objective['values']['phase'] == 0 and not objective['values']['show_timer'] and objective['values']['player_mask'] == 0
    histories = [x for x in resource_proof if 'history1229' in x]
    assert histories[0]['history1229'] == 1
    assert any(x['history1229'] == 3 and x['time'] >= completion for x in histories)
    items = [x for x in resource_proof if 'native_fields' in x]
    assert len(items) == 1 and items[0]['time'] >= completion
    before, after = [], []
    for filename, destination in [('fixture1592.sqlite', before), ('final1602.sqlite', after)]:
        with sqlite3.connect('file:' + str(ROOT / 'server' / filename) + '?mode=ro', uri=True) as database:
            progression = json.loads(database.execute("select progression_json from characters where id='titan-light8'").fetchone()[0])
            destination.extend(base64.b64decode(progression['native_history']))
    assert len(before) == len(after) == 2048 and before[1229] == 1 and after[1229] == 3
    assert [i for i in range(2048) if before[i] != after[i]] == [1229]
    proof = dict(status='pass', trace=dict(path=str(trace), bytes=len(raw_trace), sha256=sha(raw_trace)),
                 canonical_ELF_sha256=sha(elf.read_bytes()), binding=binding,
                 selected_complete_C06=[nonlocal_rows[0], nonlocal_rows[-1], owned],
                 terminal_authorities=selected_authorities, history_and_item=resource_proof,
                 history_transition=dict(slot=1229, before=1, after=3, only_changed_history_slot=True), terminal=terminal,
                 limits=['Disclosed unearned original37366 precondition and player100x assistance; ordinary event earned37370.',
                         'Whole target C06 batches and selected S05/resource child bodies consumed; unrelated S07 children held.',
                         'No isolated phase-string, OwnerTeam setter, continuous-contact, fixed-pose, Gold/audio or unassisted claim.'])
    out = ROOT / 'evidence/whole-success1605.json'
    assert not out.exists()
    out.write_text(json.dumps(proof, indent=2) + '\n')
    (ROOT / 'evidence/reward-selected1605.private.json').write_text(json.dumps(private_bodies, indent=2))
    print(json.dumps(dict(path=str(out), sha256=sha(out.read_bytes()), bytes=out.stat().st_size,
                          owned_C06_frame=owned['frame'], terminal_S05_frame=terminal_frame,
                          reward_frames=[x['frame'] for x in items], history_1_to_3=True)))


if __name__ == '__main__':
    main()
