#!/usr/bin/env python3
"""Reproduce the exact Capture context getter -> S01 effective-map bridge."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[2]
sys.path.insert(0, str(BASE / 'environment/lifetime-source106'))
from seal_source106 import image


def digest(blob):
    return hashlib.sha256(blob).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path)
    parser.add_argument('--compare', type=Path)
    args = parser.parse_args()
    elf = Path('.d1/ps3-capture/EBOOT.1.24.ca.elf')
    assert digest(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    read = image(elf)
    def word(address):
        return int.from_bytes(read(address, address + 4)[0], 'big')
    def effective(high_address, low_address):
        high, low = word(high_address), word(low_address)
        assert high >> 26 == 15 and (high >> 16) & 31 == 0
        assert low >> 26 in (12, 14, 32)
        assert (high >> 21) & 31 == (low >> 16) & 31
        signed = (low & 0xFFFF) - (0x10000 if low & 0x8000 else 0)
        return (((high & 0xFFFF) << 16) + signed) & 0xFFFFFFFF
    assert effective(0x57C174, 0x57C178) == 0x01ACC25C
    assert word(0x57C17C) == 0x80630004
    assert effective(0x57C194, 0x57C198) == 0x01ACC25C
    assert word(0x57C19C) == 0x4BE31569  # direct call3ad704 on this exact global object
    assert effective(0x3ADE10, 0x3ADE1C) == 0x013E9248
    assert effective(0x3ADE28, 0x3ADE2C) == 0x013ECA48
    assert word(0x13ECA64) == 0x185D558 and word(0x185D558) == 0x57C174
    assert word(0x13E9248) == 0x1856B68 and word(0x1856B68) == 0x3AD424
    assert word(0x156150) == 0x3C800189 and word(0x156154) == 0x90647C80
    assert word(0x3AD438) == 0x307D000C and word(0x3AD43C) == 0x4BDA8D15
    assert word(0x3AD71C) == 0x607E0000 and word(0x3AD72C) == 0x83DE0004
    assert word(0x3AD740) == 0x939E0000 and word(0x3AD744) == 0x4BED8CA1
    assert word(0x3AD840) == 0x807F125C and word(0x3AD84C) == 0x30991260
    assert word(0x3AD854) == 0x4BED8B71
    assert effective(0x394AD8, 0x394ADC) == 0x018F0B84
    assert effective(0x213A40, 0x213A48) == 0x018F0B8C
    assert effective(0x213B44, 0x213B4C) == 0x018F0B84
    spans = []
    for start, end, role in [
        (0x156150, 0x156178, 'install/reset/get current context-service subinterface'),
        (0x57C174, 0x57C1B0, 'same global map getter and direct rebuild call'),
        (0x3AD418, 0x3AD440, 'main service address and subinterface registration'),
        (0x3AD4B8, 0x3AD5A4, 'allocate the context row storage and initialize count/250 rows'),
        (0x3ADBB0, 0x3ADC04, 'live options getter then rebuild through same service this'),
        (0x3ADDF0, 0x3ADE40, 'construct primary and secondary vtables with signed address halves'),
        (0x13E9248, 0x13E926C, 'main service callback OPDs'),
        (0x1856B68, 0x1856B80, 'main init/update callbacks'),
        (0x13ECA48, 0x13ECA78, 'context-service virtual getter/rebuild OPDs'),
        (0x185D558, 0x185D578, 'context getter/direct rebuild OPDs'),
        (0x3AD704, 0x3AD748, 'effective map is service+4, count cleared then installed defaults'),
        (0x3AD840, 0x3AD868, 'cold S01 live options count/24-byte entries inserted into same map'),
        (0x213E58, 0x213E9C, 'current service virtual+1c then keyed last-match lookup'),
        (0x394AAC, 0x394B08, 'Capture exact context key/type/value comparison'),
        (0x213A20, 0x213A60, 'different32-bit initializer uses type cell018f0b8c'),
        (0x213B24, 0x213B64, 'required32-bit initializer uses type cell018f0b84'),
    ]:
        data, offset, flags = read(start, end)
        spans.append(dict(start=f'{start:08x}', end_exclusive=f'{end:08x}', role=role,
                          file_offset=offset, pt_load_flags=flags, sha256=digest(data), raw_hex=data.hex()))
    prerequisites = [BASE / 'infrastructure/boolean-player-interaction036/s01-map-bridge083.json',
                     BASE / 'environment/global-options-bridge060/native-proof060.json',
                     HERE.parent / 'capture-consumer110.json', HERE / 'source121.json',
                     HERE / 'read_type122.py', HERE / 'test_type122.py']
    result = dict(status='source-only conditional context-origin bridge; no mode1/runtime/field grade',
                  case_id='actors::go.bap.ObjectCaptureArgument.Revision',
                  source_id='sym_e39c86878cbbfcd856414883',
                  canonical_elf_sha256=digest(elf.read_bytes()),
                  patch_manifest='progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json',
                  exact_findings=[
                      'Context virtual+1c resolves through service01897c80 to57c174, which loads the map pointer at global01acc260. It does not dereference01acc25c and then add4.',
                      '57c188 explicitly calls3ad704 with the exact global01acc25c service object. Rebuild clears the count in service+4 and inserts installed defaults followed by cold S01 entries; later precedence layers remain as qualified in083.',
                      'The Capture keyb3c1251b lookup therefore reaches that same effective map; an arbitrary S01/F16 namespace analogy is no longer needed.',
                      'The mode1 branch requires its exact initialized type from018f0b84 before reading the32-bit value. Another32-bit initializer uses018f0b8c, so Integer/Enum substitution is not established.'],
                  remaining=[
                      'Resolve initialized018f0b84 and018f0b8c typeobject first words through one bounded owner read or exact registration proof.',
                      'Only then consider a typed legal diagnostic keyb3c1251b=valuebeae5e70, with actual effective last-match and all higher layers qualified. No value is emitted by this proof.',
                      'A loaded mode1 capture and actual corrected bitmap widget still require qualification; no isolated pixels or Revision naming acceptance.'],
                  optional_probe=dict(path='read_type122.py', cells=['018f0b84', '018f0b8c'],
                                      budget='two cells and each firstword, double read;2s; no avatar/input/pause/poll',
                                      controls='7CPU controls, including independent canonical instruction equality; no target-image/live result yet'),
                  pins=[dict(path=str(path.relative_to(BASE)), sha256=digest(path.read_bytes())) for path in prerequisites],
                  spans=spans)
    rendered = json.dumps(result, indent=2, sort_keys=True) + '\n'
    if args.compare:
        assert args.compare.read_text() == rendered
    if args.output:
        with args.output.open('x') as output:
            output.write(rendered)
    print(json.dumps(dict(sha256=digest(rendered.encode()), spans=len(spans))))
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
