#!/usr/bin/env python3
"""Fully decode closed ordinary-reset C15, S0B and owned F12 originals."""
from pathlib import Path
import hashlib
import json
import sys

sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/source/tools')
from analyze_story_sensors import frames, sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

ROOT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/world-reset001/runtime001')
TRACE = ROOT / 'evidence/server/traces/decrypted_bap.jsonl'
ELF = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
assert hashlib.sha256(TRACE.read_bytes()).hexdigest() == '6643f4365bfde57e999df191c95fd7da732e557569d3a43db2e1fbd07305ffa2'
assert hashlib.sha256(ELF.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
NATIVE = NativeSchemaReader(ElfImageClient(ELF, 0x10000))


def field(fields, offset):
    return next((x['value'] for x in fields or [] if x['offset'] == offset and x['present']), None)


def decode(body, schema):
    bits = Bits(body)
    present = bool(bits.u(1))
    fields = NATIVE.read(bits, schema) if present else None
    consumed = bits.pos
    padding = 8 * len(body) - consumed
    assert 0 <= padding <= 7 and bits.u(padding) == 0
    return dict(present=present, fields=fields, consumed_bits=consumed, zero_padding_bits=padding)


def main():
    reports, memberships, players = [], [], []
    for connection, frame in frames(TRACE):
        packet = bytes.fromhex(frame.get('payload_hex', ''))
        # Server generated records carry a leading stream byte before the
        # eight-byte token; client generated requests begin with that token.
        token = packet[1:9] if frame['direction'] == 'server_to_client' else packet[:8]
        common = dict(connection=connection, frame=frame['frame_order'], time=frame['frame_ts'],
                      packet_sha256=hashlib.sha256(packet).hexdigest(), service_token=token.hex(),
                      packet_prefix_hex=packet[:17].hex())
        if len(packet) >= 17 and frame['id'] == 8 and int.from_bytes(packet[9:13], 'big') == 21:
            assert len(packet) == 21 + int.from_bytes(packet[13:17], 'big') and packet[17:21] == bytes(4)
            row = dict(common, **decode(packet[21:], 0x80800C56))
            reset = field(row['fields'], '200')
            row.update(reset_present=reset is not None,
                       reset_phase=field(reset, '0') - 1 if reset is not None else None,
                       reset_unknown01=field(reset, '1'), reset_start_tick=field(reset, '4'))
            reports.append(row)
        elif len(packet) >= 17 and frame['direction'] == 'server_to_client' and int.from_bytes(packet[9:13], 'big') == 11:
            assert len(packet) == 17 + int.from_bytes(packet[13:17], 'big')
            memberships.append(dict(common, **decode(packet[17:], 0x808009ED)))
        elif len(packet) >= 17 and frame['id'] == 9 and int.from_bytes(packet[9:13], 'big') == 5:
            assert len(packet) == 17 + int.from_bytes(packet[13:17], 'big')
            stream = sensor_records(packet[17:], include_payload=True)
            for record in stream['records']:
                if record['variant'] != 12:
                    continue
                body = bytes.fromhex(record['payload_hex'])
                bits = Bits(body)
                reset, present = bool(bits.u(1)), bool(bits.u(1))
                value = NATIVE.read(bits, 0x808022A5) if present else None
                sense = None
                if present:
                    sense = dict(present=bool(bits.u(1)))
                    if sense['present']:
                        sense['wrapper_bits'] = [bits.u(1), bits.u(1)]
                        sense['value_present'] = bool(bits.u(1))
                        if sense['value_present']:
                            sense['fields'] = NATIVE.read(bits, 0x80802C30)
                        sense['tail_word'] = bits.u(32)
                assert bits.pos == record['bits']
                padding = 8 * len(body) - bits.pos
                assert 0 <= padding <= 7 and bits.u(padding) == 0
                player = field(value, '3c')
                players.append(dict(common, epoch=stream['epoch'], sequence=stream['sequence'],
                                    record=record, reset=reset, present=present, fields=value,
                                    sense=sense,
                                    character_key=field(player, '0'), team_encoded=field(player, '9'),
                                    consumed_bits=record['bits'], zero_padding_bits=padding))
    result = dict(trace=str(TRACE), trace_sha256=hashlib.sha256(TRACE.read_bytes()).hexdigest(),
                  pristine_elf_sha256=hashlib.sha256(ELF.read_bytes()).hexdigest(),
                  C15=reports, S0B=memberships, F12=players)
    output = ROOT / 'derived'
    output.mkdir(exist_ok=True)
    with (output / 'complete-native-decode002.json').open('x') as f:
        json.dump(result, f, indent=2)
        f.write('\n')
    print(json.dumps(dict(C15=len(reports), reset_present=sum(x['reset_present'] for x in reports),
                          reset_rows=[{k:x[k] for k in ('connection', 'frame', 'time', 'reset_phase', 'reset_unknown01', 'reset_start_tick')}
                                      for x in reports if x['reset_present']],
                          S0B=len(memberships), F12=len(players),
                          F12_characters=sorted({x['character_key'] for x in players if x['character_key'] is not None}))))


if __name__ == '__main__':
    main()
