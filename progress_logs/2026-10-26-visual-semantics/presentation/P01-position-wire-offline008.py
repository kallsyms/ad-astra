"""Check exact field boundaries against a retained original full F32 record.

This is an independent wire/restore check, not an actual new projector receipt.
The live original S05 remains required for typed publisher acceptance.
"""

import copy
import hashlib
import json
from pathlib import Path
import struct
import sys

SOURCE = Path('/tmp/d1-visual-semantics-20261026/presentation-rewards-v3-source')
sys.path.insert(0, str(SOURCE / 'tools'))
from offline_schema_record import NativeSchemaReader
from decode_bap_schema_bits import ElfImageClient
from verify_bubble_roundtrip import Bits

BASE = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/server/visual-probe-position-008')
ELF = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')


class WaypointReader(NativeSchemaReader):
    def __init__(self, client):
        super().__init__(client)
        self.first_waypoint = None

    def read(self, reader, handle, count=None, depth=0):
        if handle == 0x8080293C and self.first_waypoint is None:
            self.first_waypoint = reader.pos
        return super().read(reader, handle, count, depth)


def changes(a, b, path=()):
    if isinstance(a, dict) and isinstance(b, dict):
        assert a.keys() == b.keys()
        return sum((changes(a[key], b[key], path + (key,)) for key in a), [])
    if isinstance(a, list) and isinstance(b, list):
        assert len(a) == len(b)
        return sum((changes(x, y, path + (index,)) for index, (x, y) in enumerate(zip(a, b))), [])
    return [] if a == b else [dict(path=list(path), A=a, B=b)]


def pack(value):
    return int(value + '0' * (-len(value) % 8), 2).to_bytes((len(value) + 7) // 8, 'big')


def main():
    fixture_path = BASE.parent / 'visual-probe-target-001/P01-target-offline-fixture001.json'
    fixture = json.loads(fixture_path.read_text())
    original = fixture['captured_state']
    positive = copy.deepcopy(original)
    positive['Waypoints'][0]['Target'] = dict(Registry=0x1200A031, Family=61, Index=46)
    b = copy.deepcopy(positive)
    b['Waypoints'][0]['Position'][0] += 8
    assert changes(positive, b)[0]['path'] == ['Waypoints', 0, 'Position', 0]
    assert len(changes(positive, b)) == 1
    source = (SOURCE / 'v2/internal/bap/visual_semantics_probe_fixture.go').read_text()
    assert source.split('case "restore":', 1)[1].split('default:', 1)[0].strip() == 'desired = baseline.State'
    raw = bytes.fromhex(fixture['actual_wire_record']['payload_hex'])
    count = fixture['actual_wire_record']['bits']
    reader = WaypointReader(ElfImageClient(ELF, 0x10000))
    bits = Bits(raw)
    assert [bits.u(1), bits.u(1)] == [0, 1]
    original_fields = reader.read(bits, 0x80802A1B)
    assert bits.pos == count
    start = reader.first_waypoint
    position_start = start + 5 + 3 + 55 + 32
    target_start = position_start + 96
    string = ''.join(f'{byte:08b}' for byte in raw)[:count]
    assert string[target_start:target_start + 55] == f'{0x1200A031:032b}{45:07b}{32810:016b}'
    positive_string = string[:target_start] + f'{0x1200A031:032b}{62:07b}{32814:016b}' + string[target_start + 55:]
    x = original['Waypoints'][0]['Position'][0]
    assert string[position_start:position_start + 32] == f'{int.from_bytes(struct.pack(">f", x), "big"):032b}'
    b_string = positive_string[:position_start] + f'{int.from_bytes(struct.pack(">f", x + 8), "big"):032b}' + positive_string[position_start + 32:]
    decoded = []
    for value in (string, positive_string, b_string, positive_string, string):
        bits = Bits(pack(value))
        assert [bits.u(1), bits.u(1)] == [0, 1]
        fields = reader.read(bits, 0x80802A1B)
        assert bits.pos == count
        decoded.append(fields)
    position_delta = changes(decoded[1], decoded[2])
    assert len(position_delta) == 1 and position_delta[0]['path'][:6] == [8, 'value', 0, 0, 'value', 4]
    assert decoded[1] == decoded[3] and decoded[0] == decoded[4] == original_fields
    result = dict(status='passed', source_fixture_sha256=hashlib.sha256(fixture_path.read_bytes()).hexdigest(),
                  native_elf_sha256=hashlib.sha256(ELF.read_bytes()).hexdigest(), record_bits=count,
                  disclosed_target_delta=changes(decoded[0], decoded[1]), position_delta=position_delta,
                  positive_A_A2_exact=True, full_original_cleanup_exact=True,
                  positive_position=positive['Waypoints'][0]['Position'], treatment_position=b['Waypoints'][0]['Position'],
                  limit='Offline bit-boundary/native-schema/JSON/restore check only. Loaded alias empty-list and actual publication/visual frames remain mandatory.')
    with (BASE / 'offline-position-check008.json').open('x') as stream:
        json.dump(result, stream, indent=2)
        stream.write('\n')
    print(json.dumps(result))


if __name__ == '__main__':
    main()
