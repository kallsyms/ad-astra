#!/usr/bin/env python3
"""Decode all four actual F24 writer outputs with pristine native descriptors."""
import hashlib
import json
from pathlib import Path
import sys

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/evidence/holder-targets-source001')
ELF = Path('/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf')
sys.path.insert(0, '/home/nickgregory/d1-visual-semantics-20261026/shared/tools')
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits
from analyze_story_sensors import sensor_records


def field(rows, offset):
    row, = [value for value in rows if value['offset'] == offset]
    assert row['present']
    return row['value']


assert hashlib.sha256(ELF.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
log = ROOT / 'focused-tests003.log'
assert '\nPASS\n' in log.read_text() and '--- FAIL:' not in log.read_text()
rows = [json.loads(line.split('HOLDER_TARGETS_ACTUAL_JSON ', 1)[1])
        for line in log.read_text().splitlines() if 'HOLDER_TARGETS_ACTUAL_JSON ' in line]
assert len(rows) == 4
reader = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
decoded = []
payloads = []
held = None
for row, active in zip(rows, [True, False, True, False]):
    stream = sensor_records(bytes.fromhex(row['body_hex']), True)
    target, = [value for value in stream['records']
               if (value['key'], value['variant'], value['index']) == ('f72adf7f', 24, 54)]
    assert all(value['variant'] in (24, 15) for value in stream['records'])
    raw = bytes.fromhex(target['payload_hex'])
    bits = Bits(raw)
    assert (bits.u(1), bits.u(1)) == (0, 1)
    authority = reader.read(bits, 0x8080065c)
    assert bits.u(1) == 0 and bits.pos == target['bits'] == (157 if active else 92)
    assert all(not ((raw[index // 8] >> (7 - index % 8)) & 1)
               for index in range(bits.pos, len(raw) * 8))
    prefix = authority[:3]
    if held is None:
        held = prefix
    assert prefix == held
    assert field(authority, '0') == 0 and field(authority, '4') == 0x80000000
    reference = field(authority, '8')
    assert [field(reference, '0'), field(reference, '4') - 1,
            field(reference, '6') - 32768] == [0x811c9dc5, -1, -1]
    wanted = dict(selector_present=False, handle='ffffffff')
    if active:
        wanted = dict(selector_present=True, handle='80800c8f', fields=[
            dict(offset='0', present=True, value=dict(selector_present=True, handle='80800e32', fields=[]))])
    assert field(authority, '10') == wanted
    assert row['result']['retained_record_hex'] == target['payload_hex']
    decoded.append(dict(case_id=row['case_id'], stream=stream, authority=authority, bits=bits.pos))
    payloads.append(raw)
assert payloads[0] == payloads[2] and payloads[1] == payloads[3]
result = dict(status='passed', records=decoded, sole_native_field='8080065c.field3 / Targets',
              all_players_schema='80800c8f', empty_player_selector='80800e32',
              complete_A2_restore=True, final_null_filter_absent_targets_restore=True,
              log_sha256=hashlib.sha256(log.read_bytes()).hexdigest(),
              decoder_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
              limit='Offline actual ordinary writer only. No native application or visible claim.')
with (ROOT / 'native-actual-writer001.json').open('x') as output:
    json.dump(result, output, indent=2)
    output.write('\n')
print(json.dumps(dict(status='passed', records=4, bits=[157, 92, 157, 92], restored=True)))
