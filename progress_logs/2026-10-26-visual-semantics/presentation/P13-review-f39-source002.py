#!/usr/bin/env python3
"""Retain the exact F39 Entries command consumer and authored tutorial words.

Offline only. Inputs are the immutable 1.24 ELF and manifest-selected extracts.
This source receipt does not establish a native visual result or name enums.
"""
from dataclasses import asdict
import hashlib
import json
from pathlib import Path
import struct
import sys

sys.path.insert(0, 'tools')
from client_error_catalog import decode_bank
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from package_native_types import load
from package_sensor_catalog import array

BASE = Path('.d1/runlogs/P13-f39-source002/targets')
OUTPUT = Path('progress_logs/2026-10-26-visual-semantics/presentation/P13-f39-source002')
ELF = Path('.d1/ps3-capture/EBOOT.1.24.ca.elf')


def sha(data):
    return hashlib.sha256(data).hexdigest()


def main():
    OUTPUT.mkdir(exist_ok=False)
    elf = ELF.read_bytes()
    assert sha(elf) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'

    def span(address, size):
        offset = address - 0x10000
        raw = elf[offset:offset + size]
        assert len(raw) == size
        return dict(address=f'{address:08x}', bytes=size, raw_hex=raw.hex(), sha256=sha(raw))

    def word(address):
        return struct.unpack_from('>I', elf, address - 0x10000)[0]

    def branch(address):
        instruction = word(address)
        assert instruction >> 26 == 18
        displacement = instruction & 0x03fffffc
        if displacement & 0x02000000:
            displacement -= 0x04000000
        return displacement if instruction & 2 else address + displacement

    native_types = load(ELF)
    authority = native_types['80802aef']
    assert authority['guid'] == '0e24a214' and authority['size'] == 712
    descriptor = word(0x018f1edc)
    assert descriptor == 0x01bd46b8
    assert [word(0x0137a2e8), word(0x0137a2ec)] == [descriptor, 0x0e24a214]
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    layouts = {}
    for handle in [0x80802aef, 0x80804b5c, 0x80804e78, 0x80802762]:
        fields, wrapper = native.layout(handle)
        layouts[f'{handle:08x}'] = dict(fields=[asdict(field) for field in fields],
                                       array=asdict(wrapper) if wrapper else None)
    assert layouts['80804e78']['array']['capacity'] == 32
    assert layouts['80804e78']['array']['child_stride'] == 20
    assert word(0x003a63d8) == 0x307f010c  # destination instance+10c
    assert word(0x003a63dc) == 0x38a002c8  # exact 712-byte authority copy
    table = [word(0x012fe57c + index * 4) for index in range(8)]
    assert table == [0, 0x3a6128, 0x3a616c, 0x3a6260, 0x3a62f0,
                     0x3a62fc, 0x3a6340, 0x3a6374]
    assert branch(0x003a6378) == 0x002be4e4
    assert [word(0x002be4e4), word(0x002be4e8), word(0x002be4ec)] == [
        0x38800000, 0x90830038, 0x4e800020]
    assert branch(0x003a6148) == branch(0x003a6270) == 0x002be1cc
    assert branch(0x003a615c) == 0x002beae8
    assert branch(0x003a62e8) == 0x002bd094
    windows = []
    for address, size, purpose in [
        (0x003a6098, 0x320, 'Exact Entries count/cursor/20-byte dispatch and command branches'),
        (0x003a639c, 0x50, 'Typed authority descriptor and full 712-byte copy to instance+10c'),
        (0x018f1edc, 4, 'Authority metadata pointer01bd46b8'),
        (0x0137a2e8, 8, 'Runtime metadata pointer to GUID0e24a214'),
        (0x012fe57c, 32, 'Exact first-byte command dispatch table, values1..7'),
        (0x002be4e4, 12, 'Command7 target: queue-count+38 cleared'),
        (0x002be1cc, 0x13c, 'DefinitionHash resolver compares sequence resource+4 public ID'),
        (0x002beae8, 0x124, 'Start request: checks type/current sequence and first authored row gate'),
        (0x002bd094, 0xc0, 'Stop current sequence and record observed sequence'),
        (0x002bd9f4, 0x12c, 'Advance sequence: authored flag lookup and true-valued flag setter'),
        (0x0046dca4, 0x194, 'Generic authored persistent flag reader; not a bit0x10 join'),
        (0x0046de3c, 0x1bc, 'Generic authored persistent flag setter; not a bit0x10 join'),
    ]:
        windows.append(dict(purpose=purpose, **span(address, size)))
    proof = dict(id='P13.f39.native-command-consumer002', elf_sha256=sha(elf),
                 authority_type=authority, layouts=layouts, windows=windows,
                 descriptor_bridge='018f1edc→01bd46b8; native GUID map0137a2e8→0e24a214; type index→80802aef/712 bytes;003a639c copies to instance+10c.',
                 entries_consumer='003a6098 reads count+10c, entries+110 with20-byte stride, consumed cursor+108. Cursor resets only when greater than the current count.',
                 source_commands={'1': 'Resolve DefinitionHash; request sequence start if no current sequence. Authored first-row gates can refuse.',
                                  '3': 'Resolve DefinitionHash; stop only when it equals the current sequence.',
                                  '7': 'Clear queued-entry count+38 only. This does not stop the current sequence.'},
                 claim='Source correction only: default Tower command7 cannot directly select Your Subclass. No Entries visual pass, child-field/enum naming or untested code meaning follows.',
                 preference_bit='The prior sole settings delta0x10 remains unjoined to its exact native reader/writer.')
    (OUTPUT / 'native-command-proof002.json').write_text(json.dumps(proof, indent=2) + '\n')

    path = BASE / '80aa3eb3_ref-80802aa4_type-10_subtype-00.bin'
    data = path.read_bytes()
    assert sha(data) == '29f00a522674c20fa0ebd597c2b7d5d368187a89147fd449e37ed9d125c217ea'
    assert int.from_bytes(data[:4], 'big') == len(data)
    assert int.from_bytes(data[4:8], 'big') == 0xcea2a020
    rows = array(data, 8, 0x80802980, 128)
    assert rows == [48, 176, 304, 432]
    bank_root = Path('.d1/runlogs/client-error-catalog-20260914/string-banks')
    container = (bank_root / '80aa3eb6_container.bin').read_bytes()
    english = (bank_root / '80aadc90_english.bin').read_bytes()
    words = decode_bank(container, english)
    authored = []
    for index, row in enumerate(rows):
        bank, title, body = struct.unpack_from('>III', data, row + 20)
        authored.append(dict(index=index, offset=row, raw_hex=data[row:row + 128].hex(),
                             bank=f'{bank:08x}', title_hash=f'{title:08x}', body_hash=f'{body:08x}',
                             title=words.get(title), body=words.get(body)))
    assert authored[1]['title'] == 'Your Subclass'
    assert authored[1]['body'] == 'Your Abilities come from your Subclass.\nChoose the available Subclass and press  \x03 to Upgrade.'
    package_provenance = json.loads((BASE / 'selected-package-provenance.json').read_text())
    assert package_provenance['manifest_sha256'] == 'f320b666edab90c257c37461c1fca974907532866a7663e089fcb65dd6c4da42'
    source = dict(id='P13.f39.authored-sequence002', tag='80aa3eb3', schema='80802aa4',
                  sequence_id='cea2a020', bytes=len(data), sha256=sha(data), raw_hex=data.hex(),
                  rows=authored, string_banks=dict(container='80aa3eb6', container_sha256=sha(container),
                  english='80aadc90', english_sha256=sha(english)),
                  package_provenance=package_provenance,
                  limits=['Authored content only; not proof that an explicit F39 command was delivered or applied.',
                          'Your Subclass is row1 of a four-row sequence; start command1 begins at row0 and applies native eligibility gates.',
                          'Individual sequence, bank, title and body IDs remain content IDs, separate from field or enum acceptance.'])
    (OUTPUT / 'authored-sequence002.json').write_text(json.dumps(source, indent=2) + '\n')
    print(json.dumps({p.name: dict(bytes=p.stat().st_size, sha256=sha(p.read_bytes()))
                      for p in OUTPUT.glob('*.json')}))


if __name__ == '__main__':
    main()
