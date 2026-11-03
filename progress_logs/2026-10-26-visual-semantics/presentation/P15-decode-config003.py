#!/usr/bin/env python3
"""Decode and join every owned original S01 around the bounded setup probe."""
import copy
import hashlib
import json
from pathlib import Path
import sys

sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/source/tools')
from analyze_story_sensors import frames
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

BASE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/results-team001/runtime002')
ELF = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')


def main():
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    admission = json.loads((BASE / 'probe/admission001.json').read_text())
    trace = BASE / 'server/config-closed-prefix003.jsonl'
    records = []
    for connection, frame in frames(trace):
        packet = bytes.fromhex(frame['payload_hex'])
        if connection != admission['activity_connection'] or frame['id'] != 9 or len(packet) < 17 or int.from_bytes(packet[9:13], 'big') != 1:
            continue
        body = packet[17:]
        bits = Bits(body)
        fields = native.read(bits, 0x80800B8F)
        consumed = bits.pos
        padding = len(body) * 8 - consumed
        assert 0 <= padding < 8 and (not padding or bits.u(padding) == 0)
        tail = fields[-1]['value']
        raw = [tail[7]['value'] ^ 0x8000, tail[8]['value'] ^ 0x8000, tail[9]['value'] ^ 0x80000000]
        indices = [x if x < 1 << (width-1) else x - (1 << width) for x, width in zip(raw, (16,16,32))]
        records.append({'connection': connection, 'frame': frame['frame_order'], 'time_unix': frame['frame_ts'],
                        'context': frame['context'], 'body_hex': body.hex(), 'body_sha256': hashlib.sha256(body).hexdigest(),
                        'consumed_bits': consumed, 'padding_bits': padding, 'indices': indices, 'native_tree': fields})
    receipts = [json.loads(line) for line in (BASE / 'probe/receipts.jsonl').read_text().splitlines()]
    joins = []
    for receipt in receipts:
        if receipt['status'] != 'written':
            continue
        result = receipt['result']
        matches = [row for row in records if row['context'] == result['response_context'] and row['body_hex'] == result['requested_body_hex']]
        assert len(matches) == 1 and result['actual_whole_write_acknowledged'] and result['cached_S01_unchanged']
        joins.append({'case_id': receipt['case_id'], 'frame': matches[0]['frame'], 'context': matches[0]['context'],
                      'indices': matches[0]['indices'], 'body_sha256': matches[0]['body_sha256'],
                      'actual_whole_write_acknowledged': True})
    assert len(joins) == 2 and [row['indices'] for row in joins] == [[163,95,0],[163,-1,-1]]
    original = next(row for row in records if row['body_sha256'] == receipts[-1]['result']['cached_S01_sha256'])
    setup = next(row for row in records if row['frame'] == joins[0]['frame'])
    left, right = copy.deepcopy(original['native_tree']), copy.deepcopy(setup['native_tree'])
    for tree in (left, right):
        tree[-1]['value'][8]['value'] = 'setup-selector'
        tree[-1]['value'][9]['value'] = 'setup-variant'
    assert left == right, 'S01 changed outside the two fixed setup selectors'
    assert joins[1]['body_sha256'] == original['body_sha256']
    result = {'trace': str(trace), 'trace_sha256': hashlib.sha256(trace.read_bytes()).hexdigest(),
              'connection': admission['activity_connection'], 'records': records, 'written_receipt_joins': joins,
              'only_fixed_secondary_selectors_changed': True, 'restore_body_equals_actual_original': True,
              'limit': 'Whole original wire/source proof only; the native selected configuration remained Story.'}
    with (BASE / 'server/full-S01-wire-proof003.json').open('x') as stream:
        stream.write(json.dumps(result, indent=2) + '\n')
    print(json.dumps({key: result[key] for key in ('written_receipt_joins','only_fixed_secondary_selectors_changed','restore_body_equals_actual_original')}))


if __name__ == '__main__':
    main()
