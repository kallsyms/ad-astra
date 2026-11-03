#!/usr/bin/env python3
"""Decode the closed Crota HUD fixture's actual statistics/Results ordering."""
import hashlib
import json
from pathlib import Path
import struct
import sys

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/crota-model1824')
RAM = Path('/dev/shm/d1-crota-scoreboard1783-234')
sys.path.insert(0, str(RAM/'tools'))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def field(rows, offset):
    row, = [row for row in rows if row['offset'] == offset]
    return row['value'] if row['present'] else None


def main():
    elf = Path('/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf')
    elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert elf_sha == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    pins, frames = [], []
    for path in sorted((ROOT/'evidence/server/traces').glob('connection-*.bap.jsonl')):
        raw = path.read_bytes()
        assert raw.endswith(b'\n')
        pins.append(dict(path=str(path), bytes=len(raw), sha256=hashlib.sha256(raw).hexdigest()))
        frames.extend(row for row in map(json.loads, raw.splitlines()) if row.get('kind') == 'bap_frame')
    assert len({row['frame_order'] for row in frames}) == len(frames)
    selected = []
    for frame in sorted(frames, key=lambda row: row['frame_order']):
        packet = bytes.fromhex(frame['payload_hex'])
        if frame['id'] != 9 or len(packet) < 17 or int.from_bytes(packet[9:13], 'big') != 5:
            continue
        assert len(packet) == 17+int.from_bytes(packet[13:17], 'big')
        stream = sensor_records(packet[17:], True)
        records = []
        for record in stream['records']:
            if record['key'] != '24c67333' or record['variant'] not in (15, 16, 17) or record['bits'] <= 2:
                continue
            result = dict(record=record)
            if record['variant'] in (15, 16):
                bits = Bits(bytes.fromhex(record['payload_hex']))
                result['reset'], present = bits.u(1), bits.u(1)
                assert present
                schema = {15: 0x808008d0, 16: 0x808008a3}[record['variant']]
                fields = native.read(bits, schema)
                assert bits.pos == record['bits']
                padding = len(bytes.fromhex(record['payload_hex']))*8-bits.pos
                assert 0 <= padding <= 7 and bits.u(padding) == 0
                result.update(schema=f'{schema:08x}', fields=fields, consumed=record['bits'], padding=padding)
                if record['variant'] == 15:
                    rows = []
                    players = field(fields, '0')
                    if players is not None:
                        for item in field(players, '10'):
                            player = field(item, '420')
                            statistics = field(player, 'c')
                            values = None if statistics is None else [
                                None if field(value, '4') is None else struct.unpack('>f', struct.pack('>I', field(value, '4')))[0]
                                for value in field(statistics, '4')]
                            rows.append(dict(character=field(player, '0'), statistics=values))
                    result['summary'] = dict(players=rows)
                else:
                    result['summary'] = dict(phase=field(fields, '0')-1)
            records.append(result)
        if records:
            selected.append(dict(frame=frame['frame_order'], time=frame['frame_ts'], connection=frame['conn_index'],
                context=frame['context'], epoch=stream['epoch'], sequence=stream['sequence'],
                envelope_hex=packet.hex(), all_framed_records=stream['records'], targets=records))
    result = dict(id='P05-crota-whole1840', elf_sha256=elf_sha, trace_pins=pins,
                  updates=selected, limits='Wire chronology only; no proof of native model consumption. Family17 body retained without a new decoder.')
    output = ROOT/'evidence/whole1840.json'
    with output.open('x') as stream:
        json.dump(result, stream, indent=2)
        stream.write('\n')
    print(json.dumps([dict(frame=row['frame'], time=row['time'], sequence=row['sequence'],
        targets=[dict(family=t['record']['variant'], index=t['record']['index'], summary=t.get('summary'))
                 for t in row['targets']]) for row in selected if any(t.get('summary', {}).get('players') or t['record']['variant'] == 16 for t in row['targets'])]))


if __name__ == '__main__':
    main()
