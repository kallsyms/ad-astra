#!/usr/bin/env python3
"""Read complete owned F16/F34 authorities; no process, input or memory writes."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

REPO = Path('/run') if Path('/run/tools').is_dir() else Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / 'tools'))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

ELF_SHA = 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
SCHEMAS = {16: 0x808008A3, 34: 0x808004A4}
INDICES = {16: 3, 34: 1}


def value(fields, offset):
    found = [row for row in fields if row['offset'] == offset]
    if len(found) != 1 or not found[0]['present']:
        raise ValueError('required full-authority field omitted: ' + offset)
    return found[0]['value']


def decode(native, family, payload, bit_count):
    if family not in SCHEMAS:
        raise ValueError('unqualified authority family')
    raw = bytes.fromhex(payload)
    bits = Bits(raw)
    reset, present = bool(bits.u(1)), bool(bits.u(1))
    if not present:
        raise ValueError('authority body absent')
    fields = native.read(bits, SCHEMAS[family])
    if bits.pos != bit_count:
        raise ValueError('complete authority boundary differs')
    padding = len(raw) * 8 - bits.pos
    if not 0 <= padding < 8 or bits.u(padding):
        raise ValueError('authority padding differs')
    if any(not row['present'] for row in fields):
        raise ValueError('sparse authority requires independent context; refused')
    if family == 16:
        result = {'phase': value(fields, '0') - 1,
                  'phase_index': value(fields, '4') - 0x80000000,
                  'phase_hash': value(fields, '8'),
                  'map_bubble': value(fields, 'c') - 0x80000000}
    else:
        timer = value(fields, '4')
        if any(not row['present'] for row in timer):
            raise ValueError('sparse timer refused')
        result = {'restricted': bool(value(fields, '0')),
                  'separate_boolean1': bool(value(fields, '1')),
                  'timer_running': bool(value(timer, '0')),
                  'remaining_ticks': value(timer, '10') - 0x80000000}
    return dict(family=family, reset=reset, bits=bit_count,
                payload_sha256=hashlib.sha256(raw).hexdigest(),
                native_fields=fields, **result)


def scan(native, trace, connection):
    latest, rows = {}, []
    # The caller supplies its independently qualified primary connection. This
    # reader never selects another connection after a load or a refusal.
    for line in trace.read_text().splitlines():
        frame = json.loads(line)
        if (frame.get('id') != 9 or frame.get('direction') != 'server_to_client'
                or frame.get('conn_index') != connection):
            continue
        raw = bytes.fromhex(frame['payload_hex'])
        if len(raw) < 17:
            raise ValueError('selected envelope truncated')
        if int.from_bytes(raw[9:13], 'big') != 5:
            continue
        if len(raw) != 17 + int.from_bytes(raw[13:17], 'big'):
            raise ValueError('whole S05 extent differs')
        stream = sensor_records(raw[17:], True)
        for record in stream['records']:
            family = record['variant']
            if record['key'] != '4786c0e0' or family not in SCHEMAS:
                continue
            if record['index'] != INDICES[family]:
                raise ValueError('unexpected common authority index')
            decoded = decode(native, family, record['payload_hex'], record['bits'])
            decoded.update(frame=frame['frame_order'], unix=frame['frame_ts'],
                           connection=connection, epoch=stream['epoch'],
                           sequence=stream['sequence'],
                           whole_S05_sha256=hashlib.sha256(raw).hexdigest())
            latest[family] = decoded
            rows.append(decoded)
    if set(latest) != set(SCHEMAS):
        raise ValueError('both complete owned authorities required')
    return {'latest': latest, 'whole_authorities': rows}


def ready(result):
    life, wipe = result['latest'][16], result['latest'][34]
    return (life['phase'] == 3 and life['phase_index'] == 4
            and life['phase_hash'] == 0x45BC13AA and life['map_bubble'] == 2
            and life['epoch'] == wipe['epoch'] and wipe['restricted']
            and not wipe['timer_running'])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--trace', type=Path, required=True)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--connection', type=int, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    if hashlib.sha256(args.elf.read_bytes()).hexdigest() != ELF_SHA:
        raise ValueError('qualified schema ELF differs')
    if args.connection < 0:
        raise ValueError('explicit primary connection required')
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    result = scan(native, args.trace, args.connection)
    result.update(qualified_Blast_predeath_wire=ready(result),
                  elf_sha256=ELF_SHA, native_process_reads=0, writes=0)
    with args.output.open('x') as stream:
        stream.write(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'qualified_Blast_predeath_wire': ready(result),
                      'authorities': len(result['whole_authorities'])}))


if __name__ == '__main__':
    main()
