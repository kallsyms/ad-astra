"""Offline full-snapshot controls; no RPCS3 connection or guest operations."""
import hashlib
import json
from pathlib import Path
import sys
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / 'tools'))
import read_eligibility023 as reader

SOURCE = Path(__file__).with_name('eligibility-source021.json')
CODE = reader.source_words(SOURCE)
BEFORE = dict(process=[99, 123], owner=0x12FB8001, actor={'address': 0x60040000},
              native_player_roots=[0x60000100, 0x60010000, 0x1B0],
              native_player_index=0, native_player_row=0x60010000,
              native_player_datum=0xEC700000, character_key_hex='2000000011f35ec8',
              hardware_sha256=hashlib.sha256((0x1234567890ABCDEF).to_bytes(8, 'big')).hexdigest(),
              local_mapping=0x60000300, data_header=0x60000200, data_base=0x60020000,
              current_manager=0x60070000, current_slice_raw=16)


class Fake:
    def __init__(self):
        self.memory = {('read32', a): value for a, value in CODE.items()}
        self.map = 0x60050000
        self.entries = [0x11111111, reader.BOOLEAN, 0, 0, 0, 0,
                        reader.KEY, reader.BOOLEAN, 0, 0, 0, 0,
                        reader.KEY, reader.BOOLEAN, 0x01000000, 0, 0, 0]
        values = {0x01A1D714: 0x60000100, 0x01A1D728: 0x60010000, 0x01A1D72C: 0x1B0,
                  0x60010048: 0x7DFF2000, 0x6001004C: 0xEC700000,
                  0x01B294F0: 0x60000300, 0x600003CC: 0xEC700000,
                  0x01B29450: 0x60000200, 0x60000204: 0x60020000,
                  0x60000208: 0x2930, 0x6000020C: 16,
                  0x01897C80: 0x01ACC268, 0x01ACC25C: 0x013E9248,
                  0x01ACC268: 0x013ECA48, 0x013ECA64: 0x0185D558,
                  0x0185D558: 0x0057C174, 0x01AA94F0: reader.KEY,
                  0x01ACC260: self.map, self.map: 3,
                  0x018F0B70: 0x01BC0004, 0x01BC0004: reader.BOOLEAN,
                  0x01B28860: 0, 0x60020644: 0x12FB8001, 0x600205B0: 0,
                  0x01A1DC80: 0x60070000, 0x6007110C: 16}
        self.memory.update({('read32', a): v for a, v in values.items()})
        self.memory.update({('read64', 0x60010008): 0x1234567890ABCDEF,
                            ('read64', 0x60010018): 0x2000000011F35EC8,
                            ('read8', 0x600003D4): 1, ('read16', 0x60020000): 0xEC70,
                            ('read8', 0x6002000C): 0})
        self.uuid = reader.UUID
        self.rebuild = False
        self.map_reads = 0

    def read(self, operation, address):
        if operation == 'read32' and self.map + 4 <= address < self.map + 4 + len(self.entries) * 4:
            return self.entries[(address - self.map - 4) // 4]
        return self.memory[(operation, address)]

    def read_many(self, requests):
        if requests and requests[0] == ('read32', self.map + 4):
            self.map_reads += 1
            if self.rebuild and self.map_reads == 2:
                self.entries[2] = 7
        return [self.read(*item) for item in requests]

    def query_string(self, name):
        return {'uuid': self.uuid, 'id': 'NPUB31202', 'game-version': '01.24'}[name]

    def status(self):
        return {'status': 'running'}


def run(client, logical=None):
    with patch.object(reader, 'process_identity', return_value=(99, 123)), \
            patch.object(reader, 'verify_peer'), patch.object(reader, 'initial_body') as body:
        result = reader.snapshot(client, BEFORE, CODE, logical)
        assert body.call_count == (2 if logical is None else 0)
        return result


passed = []
first = run(Fake())
assert first['effective_key']['last_index'] == 2 and first['effective_key']['true']
assert not first['eligible'] and first['avatar_word'] == '12fb8001'
passed.append('alive subject; last matching Boolean true; avatar still present')
client = Fake()
client.memory['read32', 0x60020644] = 0xFFFFFFFF
post = run(client, first['logical_player'])
assert post['eligible']
passed.append('same logical full-generation player after death; no retired body requirement')
for mode in ['wrong-generation', 'wrong-character', 'wrong-hardware', 'changed-datum',
             'changed-handle', 'wrong-source', 'wrong-process', 'wrong-peer',
             'wrong-uuid', 'rebuilding-map', 'wrong-pool-stride', 'wrong-current']:
    client = Fake()
    changes = {'wrong-generation': ('read16', 0x60020000, 0xEC71),
               'wrong-character': ('read64', 0x60010018, 0x200000000EF35EC8),
               'wrong-hardware': ('read64', 0x60010008, 1),
               'changed-datum': ('read32', 0x6001004C, 0xEC710000),
               'changed-handle': ('read32', 0x60010048, 0x6FFF2000),
               'wrong-source': ('read32', next(iter(CODE)), 0),
               'wrong-pool-stride': ('read32', 0x60000208, 0x2800),
               'wrong-current': ('read32', 0x6007110C, 0)}
    if mode in changes:
        operation, address, value = changes[mode]
        client.memory[operation, address] = value
    if mode == 'wrong-uuid':
        client.uuid = 'other'
    if mode == 'rebuilding-map':
        client.rebuild = True
    try:
        if mode == 'wrong-process':
            with patch.object(reader, 'process_identity', return_value=(99, 124)):
                reader.snapshot(client, BEFORE, CODE)
        elif mode == 'wrong-peer':
            with patch.object(reader, 'process_identity', return_value=(99, 123)), \
                    patch.object(reader, 'verify_peer', side_effect=RuntimeError('wrong peer')):
                reader.snapshot(client, BEFORE, CODE)
        else:
            run(client, first['logical_player'] if mode == 'changed-handle' else None)
    except RuntimeError:
        passed.append('refuses ' + mode)
    else:
        raise AssertionError(mode + ' unexpectedly passed')
for mode in ['absent', 'last-false', 'wrong-type', 'blocked']:
    client = Fake()
    client.memory['read32', 0x60020644] = 0xFFFFFFFF
    if mode == 'absent':
        client.entries[6] = client.entries[12] = 2
    elif mode == 'last-false':
        client.entries[14] = 0
    elif mode == 'wrong-type':
        client.entries[13] = 0x8080000F
    else:
        client.memory.update({('read32', 0x01B28860): 0x60060001,
                              ('read8', 0x60060001): 0, ('read8', 0x60060002): 1,
                              ('read32', 0x01B28864): 0x60060008,
                              ('read32', 0x60060008): 1})
    assert not run(client, first['logical_player'])['eligible']
    passed.append('legitimate skip: ' + mode)
client = Fake()
client.memory['read32', 0x01BC0004] = 0
recorded = reader.RecordedReads(client)
try:
    run(recorded)
except RuntimeError:
    assert recorded.stage == 'effective-map'
    assert any(row['address'] == '01bc0004' and row['value'] == 0 for row in recorded.reads)
    assert not hasattr(recorded, 'write') and not hasattr(recorded, 'write_many')
    passed.append('refusal retains exact failing schema word/stage; read-only facade')
else:
    raise AssertionError('uninitialized Boolean schema unexpectedly accepted')
print(json.dumps({'status': 'PASS', 'count': len(passed), 'controls': passed,
                  'guest_connections_calls_writes': 0}, indent=2))
