#!/usr/bin/env python3
"""Join complete retained Results snapshots to the actual admitted item body."""
import hashlib
import json
from pathlib import Path
import sys

sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/source/tools')
from analyze_bap7b_capture import parse_bap7b_payload
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

BASE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/trial-018/results-quantity001')
ELF = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
OUTPUT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/entry-team001/preflight/P21-retained-State-proof001.json')
assert not OUTPUT.exists()


class Reader(NativeSchemaReader):
    def read(self, reader, handle, count=None, depth=0):
        start = reader.pos
        result = super().read(reader, handle, count, depth)
        if handle == 0x80801732:
            self.states.append((start, reader.pos, result))
        return result


def value(fields, offset):
    field, = [row for row in fields if row['offset'] == offset]
    assert field['present']
    return field['value']


assert hashlib.sha256(ELF.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
client = Reader(ElfImageClient(ELF, 0x10000))
client.states = []
held = (BASE / 'held-runtime-item155.bin').read_bytes()
assert hashlib.sha256(held).hexdigest() == '9b0463be927a3c25b6ad8078eaa39d7bb099cb33bc234db8694128e7f2a53bab'
reader = Bits(held)
held_tree = client.read(reader, 0x80801732)
assert reader.pos == 1238
assert value(held_tree, '0') == 0x60000019D457B32F
records, admissions = [], []
trace = BASE / 'decrypted_bap.jsonl'
assert hashlib.sha256(trace.read_bytes()).hexdigest() == 'b95bcfb2e8bd18ea6aec895f349ff0686b197b5ed07ae1e1bbdc0699846a5e80'
for connection, frame in frames(trace):
    packet = bytes.fromhex(frame['payload_hex'])
    if connection == 0 and frame['frame_order'] == 30 and frame['id'] == 0x7B:
        for parent in parse_bap7b_payload(frame, packet):
            if parent.parent_type == 4:
                for child in parent.children:
                    if child.key == 0x60000019D457B32F:
                        assert child.payload == held
                        admissions.append({'connection': connection, 'frame': frame['frame_order'],
                                           'time_unix': frame['frame_ts'], 'parent_type': 4,
                                           'parent_key': f'{parent.parent_key:016x}',
                                           'child_key': f'{child.key:016x}', 'body_bytes': len(child.payload),
                                           'payload_sha256': hashlib.sha256(child.payload).hexdigest()})
    if connection != 1 or frame['frame_order'] not in (467, 862, 922):
        continue
    assert frame['id'] == 9 and int.from_bytes(packet[9:13], 'big') == 5
    envelope = sensor_records(packet[17:], include_payload=True)
    for record in envelope['records']:
        if record['variant'] != 15:
            continue
        payload = bytes.fromhex(record['payload_hex'])
        reader = Bits(payload)
        flags = [reader.u(1), reader.u(1)]
        client.states = []
        decoded = client.read(reader, 0x808008D0)
        assert reader.pos == record['bits'] == 2981
        state, = client.states
        start, stop, tree = state
        assert tree == held_tree and stop - start == 1238
        bits = ''.join(f'{byte:08b}' for byte in payload)[start:stop]
        padded = bits + '0' * ((-len(bits)) % 8)
        packed = int(padded, 2).to_bytes(len(padded) // 8, 'big')
        assert packed == held
        players = value(decoded, '0')
        assert value(players, '0') == 1
        player = value(players, '10')[0][0]['value']
        assert value(player, '0') == 0x200000000EF35EC8
        rewards = value(player, '110')
        assert value(rewards, '0') == 1
        reward = value(rewards, '10')[0][0]['value']
        assert reward['handle'] == '808019a8'
        records.append({'connection': connection, 'frame': frame['frame_order'], 'time_unix': frame['frame_ts'],
                        'flags': flags, 'whole_F15': record, 'consumed_bits': reader.pos,
                        'CharacterKey': f"{value(player, '0'):016x}",
                        'State_bit_span': [start, stop], 'State_bits': stop - start,
                        'State_padded_sha256': hashlib.sha256(packed).hexdigest(),
                        'outer_Quantity': value(reward['fields'], 'a8') - 0x80000000,
                        'outer_Kind_raw': value(reward['fields'], 'ac'),
                        'complete_State_equals_actual_admission': True})
assert len(records) == 3 and len(admissions) == 1
assert [row['outer_Quantity'] for row in records] == [2, 3, 2]
assert all(row['outer_Kind_raw'] == 34372 for row in records)
output = {'id': 'P21-retained-Results-State-proof001', 'trace_sha256': hashlib.sha256(trace.read_bytes()).hexdigest(),
          'pristine_schema_ELF_sha256': hashlib.sha256(ELF.read_bytes()).hexdigest(),
          'admission': admissions, 'selected_records': records,
          'held_RuntimeItemState_wire_hex': held.hex(), 'held_State_native_tree': held_tree,
          'State_scope': 'Exact complete embedded80801732 snapshot, separate from outerQuantity/Kind; no State treatment or sampled getter call',
          'source_artifact': str(BASE)}
OUTPUT.write_text(json.dumps(output, indent=2) + '\n')
print(json.dumps({'selected_records': len(records), 'actual_admissions': len(admissions),
                  'State_bits': 1238, 'State_held_exactly': True,
                  'output_sha256': hashlib.sha256(OUTPUT.read_bytes()).hexdigest()}))
