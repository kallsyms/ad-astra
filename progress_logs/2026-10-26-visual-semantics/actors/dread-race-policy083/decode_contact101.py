"""Read the actual target100 contact through pristine complete native schema."""
from pathlib import Path
import hashlib
import json
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / 'tools'))
from analyze_collection_trial import incident
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def main():
    trace, elf, output = map(Path, sys.argv[1:])
    sha = lambda b: hashlib.sha256(b).hexdigest()
    assert sha(trace.read_bytes()) == '277e56e0f0749474c571a653009cf06ffbfcf035f8d510cfec377b03c8052384'
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    rows = []
    for f in map(json.loads, trace.read_text().splitlines()):
        if (f.get('conn_index') != 1 or f.get('id') != 8 or f.get('direction') != 'client_to_server'
                or not 1793665139 <= f.get('frame_ts', 0) <= 1793665141):
            continue
        packet = bytes.fromhex(f['payload_hex'])
        if packet[9:13] != bytes.fromhex('00000012'):
            continue
        assert len(packet) == 21 + int.from_bytes(packet[13:17], 'big')
        envelope = incident(packet[21:])
        if envelope['events'] != [2665]:
            continue
        assert not envelope['arguments']
        body = bytes.fromhex(envelope['payload_hex'])
        bits = Bits(body)
        fields = native.read(bits, 0x808008b6)
        consumed = bits.pos
        padding = len(body) * 8 - consumed
        assert 0 <= padding < 8 and bits.u(padding) == 0
        reference = Bits(body)
        reference.pos = 303
        key = f'{reference.u(32):08x}:{reference.u(7)-1}:{reference.u(16)-32768}'
        assert key == '2fe3797f:29:57'
        def occurrences(value):
            if isinstance(value, dict):
                return sum(occurrences(v) for v in value.values())
            if isinstance(value, list):
                return sum(occurrences(v) for v in value)
            return int(value == 0x2000000011f35ec8)
        assert occurrences(fields) == 2
        rows.append({'frame': f['frame_order'], 'unix': f['frame_ts'], 'connection': 1,
                     'schema': '808008b6', 'event': 2665, 'sensor': key,
                     'subject_and_player_character_key': '2000000011f35ec8',
                     'native_fields': fields, 'body_hex': body.hex(), 'body_sha256': sha(body),
                     'native_bits_consumed': consumed, 'padding_bits': padding,
                     'whole_envelope': envelope})
    assert len(rows) == 1
    output.write_text(json.dumps({'trace_sha256': sha(trace.read_bytes()), 'rows': rows,
                                  'limits': ['Trailing native+48 and other unknown context members remain unnamed.']}, indent=2) + '\n')
    print(sha(output.read_bytes()))


if __name__ == '__main__':
    main()
