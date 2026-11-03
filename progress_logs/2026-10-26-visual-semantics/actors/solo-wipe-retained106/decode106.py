#!/usr/bin/env python3
"""Bound the original F37 trial's F34 publications, without a wipe acceptance."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / 'tools'))
from analyze_collection_trial import incident
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

TRACE_SHA = '7dcdcbd81e8c3fe63053ac527a91747af390f0ac5dedd3f61878a77212157b11'
ELF_SHA = 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def value(fields, offset):
    row, = [row for row in fields if row['offset'] == offset]
    if not row['present']:
        raise ValueError('required field omitted')
    return row['value']


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--trace', type=Path, required=True)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    if digest(args.trace) != TRACE_SHA or digest(args.elf) != ELF_SHA:
        raise ValueError('original trace/ELF differs')
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    hard_wipes, late_events = [], []
    for line in args.trace.read_text().splitlines():
        frame = json.loads(line)
        if frame.get('id') not in (8, 9):
            continue
        raw = bytes.fromhex(frame['payload_hex'])
        if len(raw) < 17:
            raise ValueError('selected envelope truncated')
        kind = int.from_bytes(raw[9:13], 'big')
        if frame['id'] == 8 and frame['direction'] == 'client_to_server' and kind == 18:
            if len(raw) != 21 + int.from_bytes(raw[13:17], 'big'):
                raise ValueError('incident envelope extent differs')
            report = incident(raw[21:])
            if frame['frame_ts'] >= 1793640580:
                late_events.append({'frame': frame['frame_order'], 'unix': frame['frame_ts'],
                                    'connection': frame['conn_index'], 'events': report['events'],
                                    'payload_bytes': len(report['payload_hex']) // 2,
                                    'payload_sha256': hashlib.sha256(bytes.fromhex(report['payload_hex'])).hexdigest()})
        if frame['id'] != 9 or frame['direction'] != 'server_to_client' or kind != 5:
            continue
        if len(raw) != 17 + int.from_bytes(raw[13:17], 'big'):
            raise ValueError('whole S05 extent differs')
        stream = sensor_records(raw[17:], True)
        for record in stream['records']:
            if record['variant'] != 34:
                continue
            if (record['key'], record['index']) != ('4786c0e0', 1):
                raise ValueError('unexpected F34 target')
            bits = Bits(bytes.fromhex(record['payload_hex']))
            reset, present = bool(bits.u(1)), bool(bits.u(1))
            if not present:
                raise ValueError('F34 authority missing')
            fields = native.read(bits, 0x808004a4)
            if bits.pos != record['bits']:
                raise ValueError('whole F34 body boundary differs')
            padding = len(bytes.fromhex(record['payload_hex'])) * 8 - bits.pos
            if not 0 <= padding < 8 or bits.u(padding):
                raise ValueError('F34 padding differs')
            timer = value(fields, '4')
            hard_wipes.append({'frame': frame['frame_order'], 'unix': frame['frame_ts'],
                               'connection': frame['conn_index'], 'reset': reset,
                               'sensor_epoch': stream['epoch'], 'sensor_sequence': stream['sequence'],
                               'record': record, 'native_fields': fields,
                               'restricted': bool(value(fields, '0')),
                               'timer_running': bool(value(timer, '0')),
                               'remaining_ticks': value(timer, '10') - 0x80000000,
                               'whole_S05_sha256': hashlib.sha256(raw).hexdigest()})
    if len(hard_wipes) != 4 or any(r['restricted'] or r['timer_running'] for r in hard_wipes):
        raise ValueError('retained idle F34 result differs')
    args.output.write_text(json.dumps({'trace_sha256': TRACE_SHA, 'elf_sha256': ELF_SHA,
                                      'whole_F34_records': hard_wipes, 'late_incidents': late_events,
                                      'conclusion': 'No running restricted checkpoint timer was published in this retained trace. Late visible death is not a solo-wipe policy witness.'}, indent=2) + '\n')
    print(digest(args.output))


if __name__ == '__main__':
    main()
