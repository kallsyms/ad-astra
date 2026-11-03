"""Decode bounded actual target100 admission and ownership, keeping tokens private."""
from pathlib import Path
import hashlib
import json
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / 'tools'))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def active(fields, offset):
    field, = [field for field in fields if field['offset'] == offset]
    assert field['present']
    return field['value']


def finish(bits, data):
    padding = len(data) * 8 - bits.pos
    assert 0 <= padding < 8 and bits.u(padding) == 0
    return padding


def main():
    trace, elf, destination = map(Path, sys.argv[1:])
    digest = lambda data: hashlib.sha256(data).hexdigest()
    assert digest(trace.read_bytes()) == '277e56e0f0749474c571a653009cf06ffbfcf035f8d510cfec377b03c8052384'
    assert digest(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    result = {'trace_sha256': digest(trace.read_bytes()), 'joins': [], 'Current': [],
              'initial_explicit_ownership': [], 'first_two_complete_F12_C06': []}
    hardware = None
    for frame in map(json.loads, trace.read_text().splitlines()):
        if (frame.get('kind') != 'bap_frame' or frame.get('conn_index') != 1 or frame['id'] not in (8, 9)
                or frame['frame_ts'] > 1793665194.28):
            continue
        packet = bytes.fromhex(frame['payload_hex'])
        request = frame['id'] == 8
        offset = 21 if request else 17
        kind = int.from_bytes(packet[9:13], 'big')
        assert len(packet) == offset + int.from_bytes(packet[13:17], 'big')
        body = packet[offset:]
        meta = {'frame': frame['frame_order'], 'unix': frame['frame_ts'], 'body_sha256': digest(body)}
        if request and kind == 3:
            bits = Bits(body)
            fields = native.read(bits, 0x80800e98)
            padding = finish(bits, body)
            identity = active(fields, '10')
            assert active(identity, '10') == 0x400000000abad13f
            assert active(identity, '18') == 0x2000000011f35ec8
            assert packet[:8] == body[4:12]
            hardware = body[12:20]
            result['joins'].append({**meta, 'schema': '80800e98', 'padding_bits': padding,
                                   'account_key': '400000000abad13f', 'character_key': '2000000011f35ec8',
                                   'hardware_sha256': digest(hardware), 'outer_inner_service_token_equal': True})
        elif request and kind == 0x15:
            bits = Bits(body)
            assert bits.u(1) == 1
            fields = native.read(bits, 0x80800c56)
            padding = finish(bits, body)
            world, = [field for field in fields if field['offset'] == 'b8']
            if world['present']:
                current, = [field for field in world['value'] if field['offset'] == '0']
                if current['present']:
                    ref = current['value']
                    ordinal, index = active(ref, '0') - 1, active(ref, '8') - 0x80000000
                    assert ordinal == index == 152
                    result['Current'].append({**meta, 'schema': '80800c56', 'padding_bits': padding,
                                              'ordinal': ordinal, 'index': index})
        elif not request and kind == 5 and not result['initial_explicit_ownership']:
            stream = sensor_records(body)
            owners = [owner for owner in stream['owners'] if owner['owner'] is not None]
            if owners:
                assert hardware is not None
                assert all(owner['generation'] == 1 and owner['owner'] == int.from_bytes(hardware, 'big') for owner in owners)
                current, = [owner for owner in owners if owner['slot'] == 19]
                assert current['enabled']
                result['initial_explicit_ownership'].append({**meta, 'epoch': stream['epoch'], 'slot': 19,
                                                           'generation': 1, 'enabled': True,
                                                           'all_explicit_owner_words_equal_C03_hardware': True})
        elif request and kind == 6 and len(result['first_two_complete_F12_C06']) < 2:
            bits = Bits(body)
            prefix = bits.u(10)
            assert bits.u(1) == 1
            key = (f'{bits.u(32):08x}', bits.u(7) - 1, bits.u(16) - 32768)
            if key != ('4786c0e0', 12, 5):
                continue
            assert bits.u(1) == 1
            fields = native.read(bits, 0x80802c30)
            sequence = bits.u(32)
            assert bits.u(1) == 0
            padding = finish(bits, body)
            core = active(fields, '0')
            ordinal = active(core, '0') - 0x80000000
            assert ordinal == 19
            result['first_two_complete_F12_C06'].append({**meta, 'schema': '80802c30', 'key': key,
                                                        'prefix': prefix, 'sequence': sequence,
                                                        'padding_bits': padding, 'ContentOrdinal': ordinal,
                                                        'Ready': bool(active(core, '8')),
                                                        'Started': bool(active(core, '9'))})
    assert len(result['joins']) == 1 and len(result['Current']) == 1
    assert result['initial_explicit_ownership'] and [(row['Ready'], row['Started']) for row in result['first_two_complete_F12_C06']] == [(True, False), (True, True)]
    result['measurement_end_unix'] = 1793665194.28
    result['limits'] = ['Later ordinary return-to-Orbit Current changes are outside the fixed recording/admission proof window.','Only initial explicit ownership is joined; later sparse omissions are not new bindings.',
                        'Current152, content19, mission observation epoch2 and ownership generation1 are distinct domains.']
    destination.write_text(json.dumps(result, indent=2) + '\n')
    print(digest(destination.read_bytes()))


if __name__ == '__main__':
    main()
