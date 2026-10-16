import hashlib
import struct
from pathlib import Path
import sys
sys.path.insert(0, str(Path('tools').resolve()))
from analyze_story_sensors import frames, sensor_records
from verify_bubble_roundtrip import Bits


def optional(bits, width, convert=lambda value: value):
    return convert(bits.u(width)) if bits.u(1) else None


def sensor_reference(value):
    return {'key': f'{value >> 23:08x}', 'variant': ((value >> 16) & 0x7f) - 1,
            'index': (value & 0xffff) - 0x8000}


def decode_record(record):
    bits = Bits(bytes.fromhex(record['payload_hex']))
    reset, authority = bool(bits.u(1)), bool(bits.u(1))
    if not authority:
        if bits.pos != record['bits']:
            raise RuntimeError('unrecognized omitted-authority tail')
        return {'reset': reset, 'authority_present': False, 'bits': record['bits']}
    phase = optional(bits, 3, lambda value: value - 1)
    optional(bits, 55)
    text_index = optional(bits, 32, lambda value: value - 0x80000000)
    timer = None
    if bits.u(1):
        timer = {'running': bool(bits.u(1))}
        for name in ('minimum_elapsed', 'maximum_elapsed', 'elapsed', 'remaining', 'sample_tick'):
            timer[name] = bits.u(32) - 0x80000000
        timer['rate'] = struct.unpack('>f', bits.u(32).to_bytes(4, 'big'))[0]
    show_timer = optional(bits, 1, bool)
    completed = optional(bits, 32, lambda value: value - 0x80000000)
    required = optional(bits, 32, lambda value: value - 0x80000000)
    progress_source = optional(bits, 55, sensor_reference)
    if bits.u(1):
        bits.u(2460)
    player_mask = optional(bits, 32, lambda value: value ^ 0x80000000)
    field_2c4 = optional(bits, 32, lambda value: value - 0x80000000)
    field_2c8 = optional(bits, 32, lambda value: struct.unpack('>f', value.to_bytes(4, 'big'))[0])
    optional(bits, 64)
    optional(bits, 55)
    optional(bits, 32)
    optional(bits, 32)
    if bits.pos != record['bits']:
        raise RuntimeError(f'objective extent differs: {bits.pos} != {record["bits"]}')
    return {'reset': reset, 'authority_present': True, 'phase': phase, 'text_index': text_index, 'timer': timer,
            'show_timer': show_timer, 'completed': completed, 'required': required,
            'player_mask': player_mask, 'progress_source': progress_source, 'field_2c4': field_2c4, 'field_2c8': field_2c8,
            'bits': record['bits'], 'payload_hex': record['payload_hex'],
            'payload_sha256': hashlib.sha256(bytes.fromhex(record['payload_hex'])).hexdigest()}


def objective_records(trace):
    result = []
    for connection, frame in frames(trace):
        payload = bytes.fromhex(frame['payload_hex'])
        if frame['id'] != 9 or len(payload) < 17 or int.from_bytes(payload[9:13], 'big') != 5:
            continue
        stream = sensor_records(payload[17:], include_payload=True)
        for record in stream['records']:
            if (record['key'], record['variant'], record['index']) != ('38ad3280', 32, 20):
                continue
            decoded = decode_record(record)
            decoded.update(connection=connection, frame=frame['frame_order'], time=frame['frame_ts'],
                           sensor_epoch=stream['epoch'], publication_tick=stream['sequence'])
            result.append(decoded)
    return result
