"""Reuse closed083 startup originals with the complete045 F12 decoder rules."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import shlex
import subprocess
import sys

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[1]
REPO = BASE.parent.parent
sys.path.insert(0, str(REPO / 'tools'))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

spec = importlib.util.spec_from_file_location('core045', BASE / 'infrastructure/player-core-lifecycle045/decode045.py')
core = importlib.util.module_from_spec(spec)
spec.loader.exec_module(core)
PLAYER = ('24c67333', 12, 4)
LIFETIME = ('24c67333', 16, 3)
ELF_HASH = 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'

EXTRACT = r'''from pathlib import Path
import hashlib,json,sys
p=Path(sys.argv[1]);data=p.read_bytes();assert data.endswith(b'\n');selected=[]
for line in data.splitlines():
 row=json.loads(line)
 if row.get('kind')!='bap_frame' or row.get('conn_index')!=1 or row.get('id') not in (8,9) or row['frame_order']>int(sys.argv[2]):continue
 packet=bytes.fromhex(row['payload_hex']);client=row['id']==8
 if len(packet)<17:continue
 kind=int.from_bytes(packet[9:13],'big')
 if (client and kind not in (6,0x15)) or (not client and kind!=5):continue
 offset=21 if client else 17
 assert len(packet)==offset+int.from_bytes(packet[13:17],'big')
 if client:assert packet[17:21]==bytes(4)
 item={k:row[k] for k in ('frame_order','frame_ts','conn_index','context')}
 item.update(client=client,kind=kind,body_hex=packet[offset:].hex(),packet_sha256=hashlib.sha256(packet).hexdigest())
 selected.append(item)
print(json.dumps({'trace':str(p),'bytes':len(data),'sha256':hashlib.sha256(data).hexdigest(),'cutoff':int(sys.argv[2]),'rows':selected}))
'''


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--trace', required=True)
    parser.add_argument('--cutoff', type=int, required=True)
    parser.add_argument('--elf', type=Path, required=True)
    parser.add_argument('--originals', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    assert hashlib.sha256(args.elf.read_bytes()).hexdigest() == ELF_HASH
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    original = json.loads(args.originals.read_text())
    assert len(original['identity']['rows']) == 1 and original['identity']['rows'][0]['conn'] == 1
    hardware_hash = original['identity']['hardware']['2000000011f35ec8']
    captured = json.loads(subprocess.check_output(['ssh', 'a3950x', shlex.join([
        'python3', '-c', EXTRACT, args.trace, str(args.cutoff)])], text=True))
    selected_keys = set()
    phase_rows, core_rows, owner_rows, current_rows, excluded = [], [], [], [], []
    epoch = None
    for row in captured['rows']:
        meta = {key: row[key] for key in ('frame_order', 'frame_ts', 'conn_index', 'context', 'packet_sha256')}
        body = bytes.fromhex(row['body_hex'])
        if not row['client']:
            stream = sensor_records(body, include_payload=True)
            epoch = stream['epoch']
            for owner in stream['owners']:
                if owner['slot'] != 2:
                    continue
                assert owner['enabled'] and owner['generation'] == 1
                assert hashlib.sha256(owner['owner'].to_bytes(8, 'big')).hexdigest() == hardware_hash
                owner_rows.append(dict(meta, slot=2, generation=1, load_epoch=epoch, hardware_sha256=hardware_hash))
            for record in stream['records']:
                key = (record['key'], record['variant'], record['index'])
                if key not in (PLAYER, LIFETIME):
                    continue
                bits = Bits(bytes.fromhex(record['payload_hex']))
                reset, present = bool(bits.u(1)), bool(bits.u(1))
                if key == LIFETIME:
                    fields = reader.read(bits, 0x808008A3) if present else None
                    assert bits.pos == record['bits']
                    if present:
                        phase_rows.append(dict(meta, reset=reset, sequence=stream['sequence'],
                            sensor=key, bits=record['bits'], payload_hex=record['payload_hex'],
                            Phase=core.active(fields, '0') - 1, native_fields=fields))
                else:
                    fields = reader.read(bits, 0x808022A5) if present else None
                    sensed_present = bits.u(1)
                    if sensed_present:
                        bits.u(1); bits.u(1)
                        if bits.u(1):
                            reader.read(bits, 0x80802C30)
                        bits.u(32)
                    assert bits.pos == record['bits']
                    if fields is not None and core.active(core.active(fields, '3c'), '0') == 0x2000000011F35EC8:
                        selected_keys.add(key)
                        assert key == PLAYER
                core.finish(bits)
        elif row['kind'] == 0x15:
            bits = Bits(body)
            assert bits.u(1)
            fields = reader.read(bits, 0x80800C56)
            padding = core.finish(bits)
            world = next(field for field in fields if field['offset'] == 'b8')
            if world['present']:
                current = next(field for field in world['value'] if field['offset'] == '0')
                if current['present']:
                    current_rows.append(dict(meta, padding=padding,
                        Current_Index=core.active(current['value'], '8') - 0x80000000,
                        Current_Hash=f"{core.active(current['value'], '4'):08x}"))
        else:
            bits = Bits(body)
            prefix = bits.u(10)
            records = []
            while bits.u(1):
                key = (f'{bits.u(32):08x}', bits.u(7) - 1, bits.u(16) - 32768)
                if key != PLAYER:
                    excluded.append(dict(meta, first_unhandled_sensor=key, reason='Not a completely decoded F12 body; no claim.'))
                    break
                assert key in selected_keys and bits.u(1)
                fields = reader.read(bits, 0x80802C30)
                assert all(field['present'] for field in fields)
                assert all(field['present'] for field in core.active(fields, '0'))
                sequence = bits.u(32)
                assert core.active(core.active(fields, '3c'), '0') == 0
                records.append(dict(sensor=key, sequence=sequence, core=core.summarize_core(fields), native_fields=fields))
            else:
                padding = core.finish(bits)
                assert len(records) == 1 and prefix & 1 == 0 and (prefix >> 1) & 255 == epoch == 0
                core_rows.append(dict(meta, prefix=prefix, padding_bits=padding,
                    body_bits=len(body) * 8, body_sha256=hashlib.sha256(body).hexdigest(), record=records[0]))
    assert selected_keys == {PLAYER} and owner_rows and current_rows
    assert any(row['Current_Index'] == 16 for row in current_rows)
    phases = [row['Phase'] for row in phase_rows]
    assert [phase for index, phase in enumerate(phases) if index == 0 or phase != phases[index - 1]] == [0, 1, 3]
    assert len(core_rows) >= 2
    assert all(row['record']['core']['ContentOrdinal'] == 2 and row['record']['core']['Unknown08_Ready'] for row in core_rows)
    assert core_rows[0]['record']['core']['Unknown09_Started'] is False
    assert core_rows[-1]['record']['core']['Unknown09_Started'] is True
    ready = next(row for row in phase_rows if row['Phase'] == 1)
    playing = next(row for row in phase_rows if row['Phase'] == 3)
    assert core_rows[0]['frame_order'] < ready['frame_order'] < core_rows[-1]['frame_order'] < playing['frame_order']
    output = dict(scope='Exact normal startup lifetime0/1/3 and completely present native F12 feedback. No isolated phase effect or independent Core08 readiness meaning.',
        trace={key: captured[key] for key in ('trace', 'bytes', 'sha256', 'cutoff')},
        ELF_sha256=ELF_HASH, C03_hardware_sha256=hardware_hash, owner_publications=owner_rows,
        Current=current_rows, lifetime_originals=phase_rows, complete_F12=core_rows, excluded_C06=excluded,
        ordering='phase0 → full Core08=true/Core09=false → phase1 → full Core09=true → phase3',
        limits=['Phase labels describe the source-managed startup protocol role; no numeric per-value pixel causation.',
                'Unknown08 is explicit and true here; no contrast or universal native readiness claim for that separate field.',
                'Owner generation1, load epoch0, native logical-player generation and mission scene epoch remain distinct.'])
    args.output.write_text(json.dumps(output, indent=2) + '\n')
    print(json.dumps(dict(path=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(),
        phases=[row['Phase'] for row in phase_rows], core_frames=[row['frame_order'] for row in core_rows])))


if __name__ == '__main__':
    main()
